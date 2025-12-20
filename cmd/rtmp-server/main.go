package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"rtmp-server/internal/metrics"
	"rtmp-server/internal/rtmp"
	"rtmp-server/internal/stream"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var streamManager = stream.NewManager()

const (
	defaultRTMPPort    = "1935"
	defaultMetricsPort = "9090"
	rtmpVersion        = 3
)

func main() {
	// Initialize metrics
	metrics.Init()
	log.Println("Metrics system initialized")

	// Get RTMP port from environment or use default
	rtmpPort := os.Getenv("RTMP_PORT")
	if rtmpPort == "" {
		rtmpPort = defaultRTMPPort
	}

	// Get metrics port from environment or use default
	metricsPort := os.Getenv("METRICS_PORT")
	if metricsPort == "" {
		metricsPort = defaultMetricsPort
	}

	// Start HTTP server for metrics and stats
	metricsAddr := fmt.Sprintf(":%s", metricsPort)
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/stats", metrics.HandleStats)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	metricsServer := &http.Server{
		Addr:    metricsAddr,
		Handler: mux,
	}

	go func() {
		log.Printf("Starting metrics server on %s", metricsAddr)
		log.Printf("  - Prometheus metrics: http://localhost%s/metrics", metricsAddr)
		log.Printf("  - Stats dashboard: http://localhost%s/stats", metricsAddr)
		if err := metricsServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start metrics server: %v", err)
		}
	}()

	addr := fmt.Sprintf(":%s", rtmpPort)
	log.Printf("Starting RTMP server on %s", addr)

	// Create listener
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("Failed to listen on %s: %v", addr, err)
	}

	log.Println("RTMP server is running. Press Ctrl+C to stop.")

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Channel to signal when accept loop is done
	acceptDone := make(chan struct{})

	// Accept connections in a goroutine
	go func() {
		defer close(acceptDone)
		for {
			// Check if we should stop
			select {
			case <-ctx.Done():
				return
			default:
			}

			conn, err := listener.Accept()
			if err != nil {
				// Check if error is due to closed listener (expected during shutdown)
				if errors.Is(err, net.ErrClosed) || isClosedNetworkError(err) {
					return
				}
				// Only log unexpected errors
				select {
				case <-ctx.Done():
					return
				default:
					log.Printf("Error accepting connection: %v", err)
					metrics.Error("accept")
					continue
				}
			}
			go handleRTMPConnection(conn)
		}
	}()

	// Wait for interrupt
	<-sigChan
	log.Println("Shutting down server...")

	// Cancel context and close listener
	cancel()
	if err := listener.Close(); err != nil {
		log.Printf("Error closing listener: %v", err)
	}

	// Shutdown metrics server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := metricsServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("Error shutting down metrics server: %v", err)
	}

	// Wait for accept loop to finish
	<-acceptDone
	log.Println("Server stopped")
}

// isClosedNetworkError checks if the error is a "use of closed network connection" error
func isClosedNetworkError(err error) bool {
	if err == nil {
		return false
	}
	errStr := err.Error()
	return errStr == "use of closed network connection" ||
		errStr == "accept tcp [::]:1935: use of closed network connection" ||
		errStr == "accept tcp 0.0.0.0:1935: use of closed network connection"
}

func handleRTMPConnection(conn net.Conn) {
	startTime := time.Now()
	remoteAddr := conn.RemoteAddr().String()
	
	// Track connection opened
	metrics.ConnectionOpened()
	log.Printf("New RTMP connection from %s", remoteAddr)
	
	defer func() {
		duration := time.Since(startTime)
		conn.Close()
		metrics.ConnectionClosed(duration)
		log.Printf("RTMP connection closed from %s (duration: %v)", remoteAddr, duration)
	}()

	// RTMP handshake
	metrics.HandshakeAttempted()
	if err := performRTMPHandshake(conn); err != nil {
		metrics.HandshakeFailed()
		metrics.Error("handshake")
		log.Printf("RTMP handshake failed for %s: %v", remoteAddr, err)
		return
	}

	metrics.HandshakeSuccessful()
	log.Printf("RTMP handshake successful for %s", remoteAddr)

	// Handle RTMP protocol after handshake
	if err := handleRTMPProtocol(conn, remoteAddr); err != nil {
		log.Printf("RTMP protocol error for %s: %v", remoteAddr, err)
		metrics.Error("protocol")
		return
	}
}

// handleRTMPProtocol handles RTMP protocol messages after handshake
func handleRTMPProtocol(conn net.Conn, remoteAddr string) error {
	// Create chunk stream
	cs := rtmp.NewChunkStream(conn)
	defer cs.Close()

	// Send initial protocol messages
	chunkSize := uint32(4096)
	if err := rtmp.SendSetChunkSize(cs, chunkSize); err != nil {
		return fmt.Errorf("failed to send chunk size: %v", err)
	}

	windowSize := uint32(2500000)
	if err := rtmp.SendWindowAckSize(cs, windowSize); err != nil {
		return fmt.Errorf("failed to send window ack size: %v", err)
	}

	bandwidth := uint32(2500000)
	if err := rtmp.SendSetPeerBandwidth(cs, bandwidth, 2); err != nil {
		return fmt.Errorf("failed to send peer bandwidth: %v", err)
	}

	log.Printf("Sent initial protocol messages to %s", remoteAddr)

	// Track connection state
	connected := false
	published := false
	playing := false
	var streamName string
	var isPublisher bool
	var publisher *stream.Publisher
	var viewer *stream.Viewer

	// Track stream start
	streamStartTime := time.Now()
	metrics.StreamStarted()
	defer func() {
		streamDuration := time.Since(streamStartTime)
		metrics.StreamEnded(streamDuration)
		// Clean up stream registration
		if streamName != "" {
			if isPublisher {
				streamManager.RemovePublisher(streamName)
				log.Printf("Publisher %s disconnected from stream %s", remoteAddr, streamName)
			} else if viewer != nil {
				streamManager.RemoveViewer(streamName, viewer)
				log.Printf("Viewer %s disconnected from stream %s", remoteAddr, streamName)
			}
		}
	}()

	// Read and process RTMP chunks
	packetCount := 0
	totalBytes := 0

	for {
		// Set read deadline
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))

		// Read chunk
		_, msgHeader, payload, err := cs.ReadChunk()
		if err != nil {
			if err == io.EOF {
				log.Printf("Client %s disconnected gracefully", remoteAddr)
				return nil
			}
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			log.Printf("Error reading chunk from %s: %v", remoteAddr, err)
			metrics.Error("read")
			return err
		}

		// If payload is nil or msgHeader is nil, the message is incomplete and we need to read more chunks
		if payload == nil || msgHeader == nil {
			continue
		}

		// Track bytes received
		metrics.BytesReceived(len(payload))
		totalBytes += len(payload)
		packetCount++

		// Handle different message types
		switch msgHeader.MessageTypeID {
		case 1: // Set Chunk Size
			if len(payload) >= 4 {
				chunkSize := binary.BigEndian.Uint32(payload[:4])
				cs.SetChunkSize(chunkSize)
				log.Printf("Client %s set chunk size to %d", remoteAddr, chunkSize)
			}

		case 3: // Acknowledgement
			// Client acknowledged our window size - no logging needed

		case 5: // Window Acknowledgement Size
			// Client sent its window size
			if len(payload) >= 4 {
				windowSize := binary.BigEndian.Uint32(payload[:4])
				log.Printf("Client %s set window acknowledgement size to %d", remoteAddr, windowSize)
			}

		case 6: // Set Peer Bandwidth
			// Client sent its bandwidth
			if len(payload) >= 5 {
				bandwidth := binary.BigEndian.Uint32(payload[:4])
				log.Printf("Client %s set peer bandwidth to %d", remoteAddr, bandwidth)
			}

		case 4: // User Control Message (StreamBegin, StreamEOF, etc.)
			if len(payload) >= 2 {
				eventType := binary.BigEndian.Uint16(payload[:2])
				log.Printf("Client %s sent user control message type %d", remoteAddr, eventType)
			}

		case 20: // Command message (AMF0)
			if len(payload) == 0 {
				log.Printf("Received empty command message from %s", remoteAddr)
				continue
			}
			log.Printf("Received command message from %s (payload len: %d, expected: %d)", 
				remoteAddr, len(payload), msgHeader.MessageLength)
			cmd, err := rtmp.ParseCommand(payload)
			if err != nil {
				// Log full payload hex dump for debugging
				previewLen := 100
				if len(payload) < previewLen {
					previewLen = len(payload)
				}
				log.Printf("Failed to parse command from %s: %v", remoteAddr, err)
				log.Printf("Payload length: %d, expected: %d", len(payload), msgHeader.MessageLength)
				log.Printf("Payload (first %d bytes): %x", previewLen, payload[:previewLen])
				log.Printf("Payload (first %d bytes as ASCII): %q", previewLen, payload[:previewLen])
				if len(payload) > previewLen {
					log.Printf("Payload (last 20 bytes): %x", payload[len(payload)-20:])
				}
				// Don't return, continue to read next chunk - might be recoverable
				continue
			}

			log.Printf("Received command '%s' from %s (txn: %.0f)", cmd.Name, remoteAddr, cmd.TransactionID)

			switch cmd.Name {
			case "connect":
				if !connected {
					// Send connect response
					if err := rtmp.SendConnectResponse(cs, cmd.TransactionID); err != nil {
						log.Printf("Failed to send connect response: %v", err)
						return err
					}
					// Send StreamBegin message (some clients expect this)
					if err := rtmp.SendStreamBegin(cs, 0); err != nil {
						log.Printf("Failed to send StreamBegin: %v", err)
						// Don't fail the connection for this
					}
					connected = true
					log.Printf("Client %s connected successfully", remoteAddr)
					metrics.BytesSent(100) // Approximate for connect response
				}

			case "releaseStream", "FCPublish":
				// These are Flash-specific commands - send null response
				log.Printf("Received %s command from %s", cmd.Name, remoteAddr)
				var buf bytes.Buffer
				if err := rtmp.WriteCommandResponse(&buf, "_result", cmd.TransactionID, nil); err != nil {
					log.Printf("Failed to write %s response: %v", cmd.Name, err)
					continue
				}
				responseHeader := &rtmp.ChunkMessageHeader{
					Timestamp:       uint32(time.Now().UnixMilli()),
					MessageLength:   uint32(buf.Len()),
					MessageTypeID:   20,
					MessageStreamID: 0,
				}
				if err := cs.WriteChunk(3, responseHeader, buf.Bytes()); err != nil {
					log.Printf("Failed to send %s response: %v", cmd.Name, err)
				} else {
					log.Printf("Sent %s response to %s", cmd.Name, remoteAddr)
				}

			case "createStream":
				// Send createStream response
				var buf bytes.Buffer
				if err := rtmp.WriteCommandResponse(&buf, "_result", cmd.TransactionID, nil, float64(1)); err != nil {
					log.Printf("Failed to write createStream response: %v", err)
					continue
				}
				createStreamHeader := &rtmp.ChunkMessageHeader{
					Timestamp:       uint32(time.Now().UnixMilli()),
					MessageLength:   uint32(buf.Len()),
					MessageTypeID:   20,
					MessageStreamID: 0,
				}
				if err := cs.WriteChunk(3, createStreamHeader, buf.Bytes()); err != nil {
					log.Printf("Failed to send createStream response: %v", err)
				} else {
					metrics.BytesSent(int(buf.Len() + 20)) // Approximate
				}
				log.Printf("Sent createStream response to %s", remoteAddr)

			case "publish":
				if !published && len(cmd.Args) > 0 {
					if name, ok := cmd.Args[0].(string); ok {
						streamName = name
						// Send publish response
						if err := rtmp.SendPublishResponse(cs, cmd.TransactionID, streamName); err != nil {
							log.Printf("Failed to send publish response: %v", err)
							return err
						}
						published = true
						isPublisher = true
						publisher = &stream.Publisher{
							StreamName: streamName,
							ChunkStream: cs,
							LastData: time.Now(),
						}
						streamManager.SetPublisher(streamName, publisher)
						log.Printf("Client %s started publishing stream: %s", remoteAddr, streamName)
						metrics.BytesSent(150) // Approximate for publish response
					}
				}

			case "play":
				if !playing && len(cmd.Args) > 0 {
					if name, ok := cmd.Args[0].(string); ok {
						streamName = name
						playing = true
						isPublisher = false
						viewer = &stream.Viewer{
							StreamName: streamName,
							ChunkStream: cs,
							ConnectedAt: time.Now(),
						}
						streamManager.AddViewer(streamName, viewer)
						
						// Send play response
						infoObj := map[string]interface{}{
							"level":       "status",
							"code":        "NetStream.Play.Start",
							"description": fmt.Sprintf("Started playing %s", streamName),
						}
						var buf bytes.Buffer
						if err := rtmp.WriteCommandResponse(&buf, "onStatus", 0, nil, infoObj); err != nil {
							log.Printf("Failed to write play response: %v", err)
						} else {
							playHeader := &rtmp.ChunkMessageHeader{
								Timestamp:       uint32(time.Now().UnixMilli()),
								MessageLength:   uint32(buf.Len()),
								MessageTypeID:   20,
								MessageStreamID: 1,
							}
							if err := cs.WriteChunk(3, playHeader, buf.Bytes()); err != nil {
								log.Printf("Failed to send play response: %v", err)
							}
						}
						
						// Send StreamBegin
						if err := rtmp.SendStreamBegin(cs, 1); err != nil {
							log.Printf("Failed to send StreamBegin for viewer: %v", err)
						}
						
						log.Printf("Client %s started playing stream: %s", remoteAddr, streamName)
						metrics.BytesSent(100) // Approximate for play response
					}
				}

			default:
				log.Printf("Unknown command '%s' from %s", cmd.Name, remoteAddr)
			}


		case 8: // Audio message
			// Handle audio data
			if packetCount%100 == 0 {
				log.Printf("Received audio data from %s (packet %d)", remoteAddr, packetCount)
			}
			// If this is a publisher, forward to all viewers
			if isPublisher && published && streamName != "" {
				forwardToViewers(streamName, msgHeader, payload)
			}

		case 9: // Video message
			// Handle video data
			if packetCount%100 == 0 {
				log.Printf("Received video data from %s (packet %d)", remoteAddr, packetCount)
			}
			// If this is a publisher, forward to all viewers
			if isPublisher && published && streamName != "" {
				forwardToViewers(streamName, msgHeader, payload)
			}

		case 18: // Data message (AMF0) - metadata
			// Handle metadata
			if packetCount%100 == 0 {
				log.Printf("Received data message from %s", remoteAddr)
			}
			// If this is a publisher, forward to all viewers
			if isPublisher && published && streamName != "" {
				forwardToViewers(streamName, msgHeader, payload)
			}

		default:
			// Other message types
			if packetCount%100 == 0 {
				log.Printf("Received message type %d from %s (packet %d, total: %d bytes)",
					msgHeader.MessageTypeID, remoteAddr, packetCount, totalBytes)
			}
		}
	}
}

// forwardToViewers forwards media data from a publisher to all viewers
func forwardToViewers(streamName string, msgHeader *rtmp.ChunkMessageHeader, payload []byte) {
	s := streamManager.GetStream(streamName)
	if s == nil {
		return
	}

	s.Mu.RLock()
	viewers := make([]*stream.Viewer, 0, len(s.Viewers))
	for viewer := range s.Viewers {
		viewers = append(viewers, viewer)
	}
	s.Mu.RUnlock()

	// Forward to all viewers
	for _, viewer := range viewers {
		if viewerCS, ok := viewer.ChunkStream.(*rtmp.ChunkStream); ok {
			// Determine chunk stream ID based on message type
			chunkStreamID := uint32(4) // Audio
			if msgHeader.MessageTypeID == 9 {
				chunkStreamID = 6 // Video
			} else if msgHeader.MessageTypeID == 18 {
				chunkStreamID = 5 // Data
			}
			
			// Create a copy of the message header for the viewer
			viewerHeader := &rtmp.ChunkMessageHeader{
				Timestamp:       msgHeader.Timestamp,
				MessageLength:   msgHeader.MessageLength,
				MessageTypeID:   msgHeader.MessageTypeID,
				MessageStreamID: msgHeader.MessageStreamID,
			}
			
			if err := viewerCS.WriteChunk(chunkStreamID, viewerHeader, payload); err != nil {
				// Viewer disconnected or error - will be cleaned up on next read
				// Don't log every error to avoid spam
			} else {
				metrics.BytesSent(len(payload) + 20) // Approximate
			}
		}
	}
}

func performRTMPHandshake(conn net.Conn) error {
	// C0: Client sends version (1 byte)
	c0 := make([]byte, 1)
	if _, err := io.ReadFull(conn, c0); err != nil {
		return fmt.Errorf("failed to read C0: %v", err)
	}
	if c0[0] != rtmpVersion {
		return fmt.Errorf("unsupported RTMP version: %d", c0[0])
	}

	// C1: Client sends timestamp and random data (1536 bytes)
	c1 := make([]byte, 1536)
	if _, err := io.ReadFull(conn, c1); err != nil {
		return fmt.Errorf("failed to read C1: %v", err)
	}
	metrics.BytesReceived(1537) // C0 + C1

	// S0: Server sends version (1 byte)
	s0 := []byte{rtmpVersion}
	if _, err := conn.Write(s0); err != nil {
		return fmt.Errorf("failed to write S0: %v", err)
	}

	// S1: Server sends timestamp and random data (1536 bytes)
	s1 := make([]byte, 1536)
	// Write timestamp (4 bytes)
	timestamp := uint32(0)
	binary.BigEndian.PutUint32(s1[0:4], timestamp)
	// Fill rest with zeros (in a real implementation, you'd use random data)
	if _, err := conn.Write(s1); err != nil {
		return fmt.Errorf("failed to write S1: %v", err)
	}

	// S2: Server echoes C1 back
	if _, err := conn.Write(c1); err != nil {
		return fmt.Errorf("failed to write S2: %v", err)
	}
	metrics.BytesSent(1 + 1536 + 1536) // S0 + S1 + S2

	// C2: Client echoes S1 back (1536 bytes)
	c2 := make([]byte, 1536)
	if _, err := io.ReadFull(conn, c2); err != nil {
		return fmt.Errorf("failed to read C2: %v", err)
	}
	metrics.BytesReceived(1536) // C2

	// Verify C2 matches S1
	if !bytes.Equal(c2, s1) {
		return fmt.Errorf("C2 does not match S1")
	}

	return nil
}

