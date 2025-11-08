# Code Runner Microservice

A Go-based microservice that executes code in isolated Docker containers and returns results via webhooks.

## Features

- **Queue-based execution**: Requests are queued and processed by a worker pool
- **Configurable parallelism**: Set maximum concurrent executions via environment variables
- **Container reuse**: Efficiently reuses Docker containers per language
- **Multiple languages**: Currently supports Node.js, Python, and Go
- **Webhook callbacks**: Results are sent to the provided callback URL
- **Production ready**: Includes Docker deployment configuration

## Architecture

1. HTTP server receives code execution requests
2. Requests are added to a queue
3. Worker pool processes tasks in parallel (configurable)
4. Each worker executes code in a Docker container
5. Results are sent to the callback URL via webhook

## API

### Submit Code for Execution

**Endpoint**: `POST /`

**Request Body**:
```json
{
  "callbackUrl": "https://your-server.com/callback",
  "code": "function sayHi(name) { console.log(name); }",
  "lang": "nodejs",
  "tests": "const assert = require('assert'); sayHi('test');"
}
```

**Response** (202 Accepted):
```json
{
  "message": "Code execution request accepted",
  "status": "queued",
  "taskId": "uuid-here"
}
```

**Webhook Callback** (sent to callbackUrl):
```json
{
  "taskId": "uuid-here",
  "success": true,
  "output": "test\n",
  "error": ""
}
```

## Configuration

Environment variables (set in `.env` or system environment):

- `PORT`: HTTP server port (default: 8080)
- `MAX_WORKERS`: Maximum parallel code executions (default: 3)
- `QUEUE_SIZE`: Maximum queue size (default: 100)

## Local Development

### Prerequisites

- Go 1.23+
- Docker

### Running

1. Install dependencies:
```bash
go mod tidy
```

2. Configure environment (optional):
```bash
cp .env.example .env
# Edit .env with your values
```

3. Run the service:
```bash
go run .
```

## Production Deployment

### Using Docker Compose (Recommended)

```bash
docker-compose up -d
```

### Using Docker

```bash
# Build
docker build -t code-runner .

# Run
docker run -d \
  -p 8080:8080 \
  -v /var/run/docker.sock:/var/run/docker.sock \
  --privileged \
  -e MAX_WORKERS=5 \
  -e QUEUE_SIZE=200 \
  code-runner
```

## Supported Languages

- `nodejs` - Node.js 23 Alpine
- `python` - Python 3.12 Alpine
- `go` - Go 1.23 Alpine

To add more languages, edit `runner/container.go`.

## Example Usage

### Using curl

```bash
curl -X POST http://localhost:8080/ \
  -H "Content-Type: application/json" \
  -d '{
    "callbackUrl": "https://webhook.site/your-unique-url",
    "code": "console.log(\"Hello, World!\")",
    "lang": "nodejs",
    "tests": "console.log(\"Test passed\")"
  }'
```

## License

MIT
