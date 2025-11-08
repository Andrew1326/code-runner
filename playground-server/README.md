# Playground Server

API server that handles user authentication and code execution requests. Built with Go and MongoDB.

## Features

- User authentication (JWT-based)
- Code execution via code-runner integration
- Execution history storage in MongoDB
- RESTful API endpoints
- Docker support

## Setup

### Local Development

1. Install dependencies:
```bash
go mod download
```

2. Configure environment variables in `.env`:
```
MONGODB_URI=mongodb://localhost:27017
DATABASE_NAME=playground
JWT_SECRET=your-secret-key
PORT=8080
CODE_RUNNER_URL=http://localhost:8000
```

3. Run the server:
```bash
go run main.go
```

### Docker Deployment

```bash
docker-compose up -d
```

This will start both the server and MongoDB.

## API Endpoints

### Public Endpoints
- `POST /api/auth/register` - Register a new user
- `POST /api/auth/login` - Login user

### Protected Endpoints (require Bearer token)
- `GET /api/auth/me` - Get current user info
- `POST /api/execute` - Execute code
- `GET /api/executions` - Get execution history

## Project Structure

```
playground-server/
├── database/        # MongoDB connection
├── handlers/        # HTTP handlers
├── middleware/      # Authentication middleware
├── models/          # Data models
├── utils/           # Utility functions (JWT)
├── main.go          # Entry point
├── Dockerfile       # Docker configuration
└── docker-compose.yml
```