# Test Forge

A multi-language auto-grading platform for programming assignments. Teachers create assignments with test files, students submit code, and the system automatically compiles and runs the tests.

Inspired by [Drop Project](https://github.com/drop-project-edu/drop-project), but supporting **Java**, **Go**, and **Python** (instead of Java-only).

## Architecture

- **Backend**: Go (Gin framework), PostgreSQL, GORM, JWT auth
- **Frontend**: React + TypeScript, Vite, Tailwind CSS, TanStack Query
- **Runners**: Plugin-based architecture — each language has a runner implementing a common `Runner` interface
  - **Java**: Maven and Gradle auto-detection, JUnit XML (Surefire) parsing
  - **Go**: `go test -json` with structured output parsing
  - **Python**: pytest with `--junitxml` output parsing

## How It Works

1. **Teacher** creates an assignment, specifying language and uploading a ZIP with test files
2. **Student** submits a ZIP with their source code
3. The build worker merges student code with teacher tests, compiles, and runs the tests
4. Results are parsed from JUnit XML (unified format across all languages) and stored
5. Both teacher and student can view build reports with per-test results

## Prerequisites

- **Go** 1.22+
- **Node.js** 22+
- **PostgreSQL** 16+
- **Java** 17+ / Maven (for Java assignments)
- **Python** 3.x / pytest (for Python assignments)
- **Go** runtime (for Go assignments)

Or use Docker (recommended for production).

## Quick Start

### With Docker Compose (recommended)

```bash
docker compose up --build
```

This starts:
- PostgreSQL on port `5432`
- Backend API on port `8080`
- Frontend on port `5173`

Open http://localhost:5173 in your browser.

### Local Development

#### 1. Start PostgreSQL

```bash
docker compose up postgres
```

Or use a local PostgreSQL instance with database `testforge`.

#### 2. Start the Backend

```bash
cd backend
go run ./cmd/server
```

The backend reads configuration from environment variables (see below). Defaults work with the Docker Compose PostgreSQL.

#### 3. Start the Frontend

```bash
cd frontend
npm install
npm run dev
```

The frontend dev server runs on http://localhost:5173 and proxies API calls to http://localhost:8080.

## Configuration

All backend configuration is via environment variables with sensible defaults:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `FRONTEND_URL` | `http://localhost:5173` | Frontend URL (for CORS) |
| `DB_HOST` | `localhost` | PostgreSQL host |
| `DB_PORT` | `5432` | PostgreSQL port |
| `DB_USER` | `testforge` | PostgreSQL user |
| `DB_PASSWORD` | `testforge` | PostgreSQL password |
| `DB_NAME` | `testforge` | PostgreSQL database |
| `DB_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `JWT_SECRET` | `change-me-in-production` | JWT signing secret |
| `JWT_EXPIRATION` | `24h` | JWT token expiration |
| `UPLOAD_DIR` | `./data/uploads` | Directory for uploaded ZIPs |
| `BUILD_DIR` | `./data/builds` | Directory for build workspaces |
| `TEACHER_DIR` | `./data/teachers` | Directory for teacher test files |
| `DEFAULT_TIMEOUT` | `180s` | Default build timeout |
| `DEFAULT_MAX_MEMORY_MB` | `512` | Default max memory for builds |
| `WORKER_POOL_SIZE` | `4` | Number of concurrent build workers |

## API Endpoints

### Auth
- `POST /api/auth/register` — Register a new user
- `POST /api/auth/login` — Login and get JWT token
- `GET /api/auth/me` — Get current user info

### Assignments
- `GET /api/assignments` — List all assignments
- `POST /api/assignments` — Create assignment (teacher, multipart with test ZIP)
- `GET /api/assignments/:id` — Get assignment details
- `PUT /api/assignments/:id` — Update assignment (teacher)
- `DELETE /api/assignments/:id` — Delete assignment (teacher)

### Submissions
- `POST /api/assignments/:id/submit` — Submit code (student, multipart with code ZIP)
- `GET /api/submissions` — List submissions (filtered by role)
- `GET /api/submissions/:id` — Get submission details

### Reports
- `GET /api/submissions/:id/report` — Full build report (submission, reports, tests, build log)
- `GET /api/assignments/:id/report` — Assignment report (all submissions summary, teacher only)

## Project Structure

```
test-forge/
├── backend/
│   ├── cmd/server/main.go          # Entry point
│   ├── internal/
│   │   ├── api/                     # HTTP handlers
│   │   │   ├── auth.go
│   │   │   ├── assignments.go
│   │   │   ├── submissions.go
│   │   │   └── reports.go
│   │   ├── config/config.go         # Environment-based config
│   │   ├── middleware/auth.go       # JWT middleware + role checks
│   │   ├── models/                  # GORM models + DB setup
│   │   │   ├── models.go
│   │   │   └── database.go
│   │   ├── runner/                  # Language runners
│   │   │   ├── runner.go            # Runner interface + Manager
│   │   │   ├── java.go              # Java (Maven/Gradle)
│   │   │   ├── golang.go            # Go
│   │   │   ├── python.go            # Python (pytest)
│   │   │   └── util.go              # File utilities
│   │   └── services/                # Business logic
│   │       ├── storage.go           # File storage + ZIP handling
│   │       └── build.go             # Async build worker pool
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
├── frontend/
│   ├── src/
│   │   ├── api/client.ts            # Axios API client + TypeScript types
│   │   ├── context/AuthContext.tsx   # Auth state management
│   │   ├── components/              # Reusable components
│   │   └── pages/                   # Route pages
│   ├── Dockerfile
│   ├── package.json
│   └── vite.config.ts
├── docker-compose.yml
└── README.md
```

## License

MIT
