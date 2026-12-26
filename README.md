# UnwindMind

A wellbeing app for tracking your mood, keeping a private journal and talking to an AI assistant.

React frontend, Go API, PostgreSQL, all running in Docker.

![Mood tracker with sample entries](screenshots/moods.png)

![Journal with sample entries](screenshots/journal.png)

## Run it

You need [Git](https://git-scm.com/downloads) and [Docker Desktop](https://docs.docker.com/get-docker/). Start Docker Desktop first.

```bash
git clone https://github.com/leketech/unwindmind.git
cd unwindmind
docker compose up -d --build --wait
```

Open <http://localhost:3000> and create an account. No cloud account or API key is needed.

To stop it, run `docker compose down`. Add `-v` to delete the saved data too.

### Optional settings

Copy `.env.example` to `.env`, change it, then run the command above again.

| Variable | What it does |
|---|---|
| `JWT_SECRET` | Signs login tokens. Without it, a random one is used and everyone has to log in again when the API restarts. |
| `OPENAI_API_KEY` | Turns on the AI chat. Without it, the chat says that it isn't set up. |
| `OPENAI_MODEL` | OpenAI model for the chat. The default is `gpt-4o-mini`. |

## What works

| Feature | Status |
|---|---|
| Accounts, moods, journal, profile, statistics, data export, dark mode | Working |
| AI chat | Working once `OPENAI_API_KEY` is set. It does not remember earlier messages. |
| Therapy booking, billing | Screens only, with sample data |
| "Forgot password" and "Remember me" | Not built yet |

The AI assistant is not a replacement for professional care. In an emergency, contact your local emergency number or a crisis line.

## How it fits together

```mermaid
graph LR
    B[Browser] -->|localhost:3000| F[nginx + React]
    F -->|/api| A[Go API]
    A --> D[(PostgreSQL)]
    A -.->|optional| O[OpenAI]
```

Only the web server is reachable from your computer. The API and the database stay on the Docker network.

| Folder | Contents |
|---|---|
| `frontend/` | React app and nginx configuration |
| `mentalhealthwebapp/` | Go API ([Fiber](https://gofiber.io)) |

## Security

- Passwords are hashed with bcrypt.
- Access tokens last 30 minutes. Refresh tokens last 7 days and work only once.
- Logging out revokes the access token straight away.
- Users can only read and change their own entries.
- All SQL uses parameters.
- Journal entries are stored as plain text in the database.

## Tests

```bash
scripts/smoke-test.sh                       # uses the running app from start to finish (Git Bash on Windows)
(cd mentalhealthwebapp && go test ./...)    # API unit tests
```

GitHub runs both on every pull request.

## Develop without rebuilding

```bash
# Database
docker run -d --name unwindmind-db -p 127.0.0.1:5432:5432 -e POSTGRES_USER=mental_user -e POSTGRES_PASSWORD=mental_pass -e POSTGRES_DB=mental_db postgres:15-alpine

# API, on port 8080 (needs Go)
cd mentalhealthwebapp
cp .env.example .env
go run .

# Frontend with live reload, on port 3000 (needs Node.js; in another terminal, after "docker compose down")
cd frontend
npm install --legacy-peer-deps
npm start
```

## License

MIT
