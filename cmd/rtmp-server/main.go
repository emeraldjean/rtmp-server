package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
	"github.com/yutopp/go-rtmp"
	rtmpmsg "github.com/yutopp/go-rtmp/message"

	"rtmp-server/internal/metrics"
	"rtmp-server/internal/stream"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	defaultRTMPPort    = "1935"
	defaultMetricsPort = "9090"
)

// MediaSenderImpl implements MediaSender for RTMP connections
type MediaSenderImpl struct {
	conn     *rtmp.Conn
	streamID uint32
}

// SendAudio sends audio data to the RTMP client
func (s *MediaSenderImpl) SendAudio(timestamp uint32, payload []byte) error {
	chunkMsg := &rtmp.ChunkMessage{
		StreamID: s.streamID,
		Message: &rtmpmsg.AudioMessage{
			Payload: bytes.NewReader(payload),
		},
	}
	err := s.conn.Write(context.Background(), 4, timestamp, chunkMsg)
	if err != nil {
		log.Printf("Failed to send audio to stream %d: %v", s.streamID, err)
	}
	return err
}

// SendVideo sends video data to the RTMP client
func (s *MediaSenderImpl) SendVideo(timestamp uint32, payload []byte) error {
	chunkMsg := &rtmp.ChunkMessage{
		StreamID: s.streamID,
		Message: &rtmpmsg.VideoMessage{
			Payload: bytes.NewReader(payload),
		},
	}
	err := s.conn.Write(context.Background(), 4, timestamp, chunkMsg)
	if err != nil {
		log.Printf("Failed to send video to stream %d: %v", s.streamID, err)
	}
	return err
}

// RTMPHandler implements the go-rtmp Handler interface
type RTMPHandler struct {
	rtmp.DefaultHandler
	streamManager *stream.Manager
	publishingStream string // Current stream being published (for data forwarding)
	conn            *rtmp.Conn // RTMP connection for this handler
}

func (h *RTMPHandler) OnServe(conn *rtmp.Conn) {
	h.conn = conn
}

func (h *RTMPHandler) OnConnect(timestamp uint32, cmd *rtmpmsg.NetConnectionConnect) error {
	log.Printf("OnConnect: app=%s, flashVer=%s, tcUrl=%s",
		cmd.Command.App, cmd.Command.FlashVer, cmd.Command.TCURL)
	return nil // Let the library send the connect response
}

func (h *RTMPHandler) OnCreateStream(timestamp uint32, cmd *rtmpmsg.NetConnectionCreateStream) error {
	log.Printf("OnCreateStream")
	return nil // Let the library handle the response
}

func (h *RTMPHandler) OnPublish(ctx *rtmp.StreamContext, timestamp uint32, cmd *rtmpmsg.NetStreamPublish) error {
	log.Printf("OnPublish: streamName=%s", cmd.PublishingName)

	// Create publisher in our stream manager
	publisher := &stream.Publisher{
		StreamName: cmd.PublishingName,
	}
	h.streamManager.SetPublisher(cmd.PublishingName, publisher)

	// Track which stream this connection is publishing to
	h.publishingStream = cmd.PublishingName

	log.Printf("Client started publishing stream: %s", cmd.PublishingName)
	return nil
}

func (h *RTMPHandler) OnPlay(ctx *rtmp.StreamContext, timestamp uint32, cmd *rtmpmsg.NetStreamPlay) error {
	log.Printf("OnPlay: streamName=%s", cmd.StreamName)

	// Always create a viewer, even if no publisher exists yet
	mediaSender := &MediaSenderImpl{
		conn:     h.conn,
		streamID: ctx.StreamID,
	}
	viewer := &stream.Viewer{
		StreamName:  cmd.StreamName,
		MediaSender: mediaSender,
		ConnectedAt: time.Now(),
	}
	h.streamManager.AddViewer(cmd.StreamName, viewer)

	if h.streamManager.HasPublisher(cmd.StreamName) {
		log.Printf("Client started playing stream: %s", cmd.StreamName)
	} else {
		log.Printf("Client waiting for stream: %s", cmd.StreamName)
	}

	return nil
}

func (h *RTMPHandler) OnAudio(timestamp uint32, payload io.Reader) error {
	log.Printf("Received audio data at timestamp %d for stream %s", timestamp, h.publishingStream)

	// Read the payload data
	data, err := io.ReadAll(payload)
	if err != nil {
		log.Printf("Failed to read audio payload: %v", err)
		return err
	}

	metrics.BytesReceived(len(data))

	// Forward audio data to all viewers of this stream
	h.streamManager.BroadcastAudio(h.publishingStream, timestamp, data)

	return nil
}

func (h *RTMPHandler) OnVideo(timestamp uint32, payload io.Reader) error {
	log.Printf("Received video data at timestamp %d for stream %s", timestamp, h.publishingStream)

	// Read the payload data
	data, err := io.ReadAll(payload)
	if err != nil {
		log.Printf("Failed to read video payload: %v", err)
		return err
	}

	metrics.BytesReceived(len(data))

	// Forward video data to all viewers of this stream
	h.streamManager.BroadcastVideo(h.publishingStream, timestamp, data)

	return nil
}

func (h *RTMPHandler) OnClose() {
	log.Printf("RTMP connection closed")
}

func main() {
	// Initialize metrics
	metrics.Init()
	log.Println("Metrics system initialized")

	// Initialize stream manager
	streamManager := stream.NewManager()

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

	// Create RTMP server using go-rtmp library
	log.Printf("Creating RTMP server on port %s", rtmpPort)
	tcpAddr, err := net.ResolveTCPAddr("tcp", ":"+rtmpPort)
	if err != nil {
		log.Fatalf("Failed to resolve TCP address: %v", err)
	}

	listener, err := net.ListenTCP("tcp", tcpAddr)
	if err != nil {
		log.Fatalf("Failed to listen on :%s: %v", rtmpPort, err)
	}
	log.Printf("RTMP server listening on :%s", rtmpPort)

	// Handle graceful shutdown
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		log.Println("Shutting down server...")
		metricsServer.Shutdown(context.Background())
		listener.Close()
		os.Exit(0)
	}()

	log.Printf("Starting RTMP server on :%s", rtmpPort)
	log.Printf("RTMP server is running. Press Ctrl+C to stop.")

	srv := rtmp.NewServer(&rtmp.ServerConfig{
		OnConnect: func(conn net.Conn) (io.ReadWriteCloser, *rtmp.ConnConfig) {
			l := logrus.New()
			l.SetLevel(logrus.InfoLevel)

			h := &RTMPHandler{
				streamManager: streamManager,
			}

			return conn, &rtmp.ConnConfig{
				Handler: h,
				ControlState: rtmp.StreamControlStateConfig{
					DefaultBandwidthWindowSize: 6 * 1024 * 1024 / 8, // 6Mbps
				},
				Logger: l,
			}
		},
	})

	if err := srv.Serve(listener); err != nil {
		log.Fatalf("Failed to serve RTMP: %v", err)
	}
}