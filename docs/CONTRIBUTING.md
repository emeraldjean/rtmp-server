# Contributing to RTMP Server

Thank you for your interest in contributing to RTMP Server! This document provides guidelines and instructions for contributing.

## License and Attribution

**Important:** By contributing to this project, you agree that:

1. Your contributions will be licensed under the same license as the project
2. **Emerald Jean** must be acknowledged as one of the authors in any use or derivative work
3. All documentation and code must maintain proper attribution

See [LICENSE](../LICENSE) for full license terms.

## Code of Conduct

- Be respectful and inclusive
- Welcome newcomers and help them learn
- Focus on constructive feedback
- Respect different viewpoints and experiences

## How to Contribute

### Reporting Issues

When reporting issues, please include:

1. **Description**: Clear description of the issue
2. **Steps to Reproduce**: Detailed steps to reproduce the problem
3. **Expected Behavior**: What you expected to happen
4. **Actual Behavior**: What actually happened
5. **Environment**: 
   - OS and version
   - Go version
   - Deployment method (local, Docker, Kubernetes)
6. **Logs**: Relevant log output
7. **Metrics**: Relevant metrics if applicable

### Suggesting Features

When suggesting features:

1. **Use Case**: Describe the use case and why it's needed
2. **Proposed Solution**: Describe your proposed solution
3. **Alternatives**: Discuss alternative approaches you've considered
4. **Impact**: Describe the impact on existing functionality

### Submitting Code

#### Development Workflow

1. **Fork the repository**
2. **Create a feature branch**:
   ```bash
   git checkout -b feature/my-feature
   ```
3. **Make your changes**:
   - Write clean, well-documented code
   - Follow Go conventions and style
   - Add tests for new functionality
   - Update documentation
4. **Test your changes**:
   ```bash
   make test
   make build
   make run
   ```
5. **Commit your changes**:
   ```bash
   git add .
   git commit -m "Add feature: description"
   ```
   Use clear, descriptive commit messages.
6. **Push to your fork**:
   ```bash
   git push origin feature/my-feature
   ```
7. **Create a Pull Request**

#### Code Style

- Follow [Effective Go](https://golang.org/doc/effective_go) guidelines
- Use `gofmt` for formatting
- Add comments for exported functions and types
- Keep functions focused and small
- Handle errors explicitly

#### Testing

- Add unit tests for new functions
- Add integration tests for new features
- Ensure all tests pass: `make test`
- Test with real RTMP clients when possible

#### Documentation

- Update `README.md` for user-facing changes
- Update relevant docs in `docs/` directory
- Add code comments for complex logic
- Update API documentation if endpoints change

### Pull Request Process

1. **Ensure your code:**
   - Compiles without errors
   - Passes all tests
   - Follows code style guidelines
   - Includes appropriate documentation

2. **Update documentation:**
   - README.md if user-facing
   - API.md if API changes
   - ARCHITECTURE.md if architecture changes
   - Other relevant docs

3. **Write a clear PR description:**
   - What changes were made
   - Why the changes were made
   - How to test the changes
   - Any breaking changes

4. **Respond to feedback:**
   - Address review comments
   - Make requested changes
   - Engage in constructive discussion

## Development Setup

See [DEVELOPMENT.md](DEVELOPMENT.md) for detailed development setup instructions.

Quick setup:

```bash
# Clone your fork
git clone <your-fork-url>
cd rtmp-server

# Install dependencies
make deps

# Build
make build

# Run tests
make test
```

## Areas for Contribution

### High Priority

- RTMP chunk parsing and protocol implementation
- Stream recording functionality
- Authentication and authorization
- Performance optimizations
- Additional metrics

### Medium Priority

- Stream forwarding capabilities
- HLS/DASH output support
- Load balancing support
- Enhanced error handling
- Documentation improvements

### Low Priority

- UI improvements for dashboard
- Additional test coverage
- Code refactoring
- Performance profiling

## Questions?

If you have questions about contributing:

1. Check the [DEVELOPMENT.md](DEVELOPMENT.md) guide
2. Review existing issues and pull requests
3. Open an issue with your question

## Recognition

Contributors will be recognized in:
- CONTRIBUTORS.md (if maintained)
- Release notes
- Project documentation

Thank you for contributing to RTMP Server!





