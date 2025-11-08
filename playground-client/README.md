# Playground Client

Frontend web application for the code playground. Built with Next.js and TypeScript.

## Features

- User authentication UI
- Monaco code editor
- Multi-language support
- Real-time code execution
- Execution history viewer
- Responsive design with Tailwind CSS

## Setup

### Local Development

1. Install dependencies:
```bash
npm install
```

2. Configure environment variables in `.env.local`:
```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

3. Run the development server:
```bash
npm run dev
```

The application will be available at http://localhost:3000

### Production Build

```bash
npm run build
npm start
```

### Docker Deployment

```bash
docker-compose up -d
```

## Supported Languages

- JavaScript
- Python
- Go
- Java
- C++
- C
- Rust

## Project Structure

```
playground-client/
├── src/
│   ├── app/              # Next.js app directory
│   │   ├── login/        # Login page
│   │   ├── register/     # Register page
│   │   ├── playground/   # Main playground page
│   │   ├── layout.tsx    # Root layout
│   │   └── page.tsx      # Home page
│   ├── contexts/         # React contexts (Auth)
│   ├── lib/              # API client
│   └── styles/           # Global styles
├── Dockerfile
└── docker-compose.yml
```

## Technologies

- Next.js 14
- TypeScript
- Tailwind CSS
- Monaco Editor
- Axios
- React Hot Toast