# Utas

Self-hosted workspace to write, design, schedule, and analyse Threads posts. Anyone can sign in with Google and get an isolated workspace with their own Threads account, OpenAI key, media library, campaigns, and analytics kept separate from every other user.

The repository keeps `backend/` (Laravel for Go) and `frontend/` (Svelte 5) cleanly separated during development, and compiles them into **one self-contained binary** for production using `//go:embed`.

[![Go](https://img.shields.io/badge/Go-1.27+-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Laravel Go](https://img.shields.io/badge/Laravel_Go-v0.4.0-FF2D20?logo=laravel&logoColor=white)](https://github.com/laravel/go)
[![Svelte](https://img.shields.io/badge/Svelte-5-FF3E00?logo=svelte&logoColor=white)](https://svelte.dev)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4-06B6D4?logo=tailwindcss&logoColor=white)](https://tailwindcss.com)
[![SQLite](https://img.shields.io/badge/SQLite-Pure_Go-003B57?logo=sqlite&logoColor=white)](https://sqlite.org)
[![CI](https://github.com/Solusi-Koding/utas/actions/workflows/ci.yml/badge.svg)](https://github.com/Solusi-Koding/utas/actions/workflows/ci.yml)
[![License: AGPL v3](https://img.shields.io/badge/License-AGPL_v3-blue.svg)](./LICENSE)

**Demo:** [https://utas.solusikoding.com](https://utas.solusikoding.com)

| Landing & Interactive Thread Preview | Workspace Dashboard |
|---|---|
| ![Public landing page with interactive Threads editor simulation](./docs/media/landing.png) | ![Workspace dashboard with onboarding progress, queue slots, replies, and ideas](./docs/media/dashboard.png) |

| 1:1 Screenshot Composer | Analytics & Follower Growth |
|---|---|
| ![Image composer turning phone screenshots into 1:1 cards with zoom and markers](./docs/media/composer.png) | ![Analytics dashboard with views, engagement rate, daily chart, and best posting hours](./docs/media/analytics.png) |

Screenshots show the seeded demo dataset.

---

## Features

- **AI Thread Writer & Ideas**: draft and rewrite threads with OpenAI using casual Indonesian rules that avoid robotic AI phrasing, brainstorm ideas, and remix existing posts.
- **Thread Editor & Reply Chains**: build single posts or multi-post reply chains with live preview, duplication, queue ordering, and export.
- **Image Composer & Media Library**: turn phone screenshots into 1:1 cards with markers, zoom callouts, and big text, using optional Real-ESRGAN for sharp zoom (falling back to Lanczos).
- **Scheduler & Resilient Publishing**: publish due threads every minute as reply chains; if a chain fails mid-way, it resumes from the post that failed.
- **Analytics, Replies Inbox & Campaigns**: track per-post metrics, daily views, followers, and best posting hours (synced from the Threads API every 3 hours), manage incoming replies, and group posts into campaigns with shareable reports and A4 PDF exports.
- **Isolated Multi-User Workspaces**: each user connects their own Threads access token and OpenAI API key in Settings; both credentials are stored encrypted per workspace.

## Architecture & Stack

- **Backend (`backend/`)**: [Laravel for Go](https://github.com/laravel/go) (`go.laravel.com v0.4.0`), pure-Go SQLite (`go.laravel.com/db/sqlite`), session cookie authentication, encrypted credential storage, PDF export (`go-pdf/fpdf`), and background schedulers.
- **Frontend (`frontend/`)**: Svelte 5 + Vite + Tailwind CSS v4 + shadcn-svelte + `@lucide/svelte` + `layerchart`.
- **Single-Binary Build**: `pnpm run build` outputs static assets into `backend/webdist/dist/`, which `backend/webdist` embeds into the Go executable via `//go:embed`.
- **API Contract**: documented in [`docs/api.md`](./docs/api.md).

```text
utas/
├── backend/            # Laravel for Go API, migrations, seeders, AI/Threads clients, composer, PDF
├── frontend/           # Svelte 5 + Vite + Tailwind CSS v4 SPA
├── docs/               # API contract (docs/api.md)
├── Dockerfile          # Multi-stage self-hosting build (with Real-ESRGAN CPU support)
├── docker-compose.yml  # One-command self-hosting setup
└── Makefile            # Dev, test, check, and single-binary build commands
```

## Quick Start (Docker)

```bash
git clone https://github.com/Solusi-Koding/utas.git && cd utas
SEED_ADMIN_PASSWORD=your-strong-password docker compose up --build -d
```

Open `http://localhost:8000`. Data and uploaded media are persisted in the `utas_storage` Docker volume. In production, set `APP_URL` to your public HTTPS URL and provide a persistent `APP_KEY`.

## Quick Start (Single Binary)

Requires Go 1.27+, Node.js 24+, and pnpm 10+ to build from source:

```bash
git clone https://github.com/Solusi-Koding/utas.git && cd utas
make build
```

Run the compiled single binary (`backend/utas`) from `backend/`:

```bash
cd backend
cp .env.example .env
go run . key:generate   # or set a 32-byte base64 APP_KEY in .env
./utas migrate --force
./utas db:seed --force
./utas serve --host 0.0.0.0 --port 8000
```

Open `http://localhost:8000`.

## Local Development

Run backend and frontend in separate terminals with hot-module reload:

```bash
cp backend/.env.example backend/.env
cd backend && go run . key:generate && go run . migrate && go run . db:seed && cd ..

# Terminal 1: Laravel Go API server (http://127.0.0.1:8000)
make dev-backend

# Terminal 2: Svelte 5 Vite dev server (http://127.0.0.1:5173, proxies /api and /media to :8000)
make dev-frontend
```

### Seeded Demo Account

Locally, when `SSO_CLIENT_ID` is empty, you can sign in with the seeded account (configurable via `SEED_ADMIN_EMAIL` / `SEED_ADMIN_PASSWORD` in `backend/.env`):

| Role | Email | Password | Access |
|---|---|---|---|
| Admin | `admin@utas.local` | `password` | Full workspace access (posts, composer, schedule, analytics, settings) |

### Checks before a pull request

```bash
make check && make build
```

## Configuration

### Google sign-in (optional)

By default, Utas runs with email/password login using the seeded admin account. For multi-user Google sign-in, Utas supports an external OAuth/OIDC apps router (`SSO_ROUTER_URL`) that handles Google authentication and exposes:

- `GET {SSO_ROUTER_URL}/apps_router/authorize`
- token & userinfo endpoints via `go.laravel.com`'s social login driver

Set `SSO_ROUTER_URL`, `SSO_CLIENT_ID`, and `SSO_CLIENT_SECRET` to turn it on; password login and the seeded admin are then disabled. The callback URL is built from `APP_URL` (`/auth/google/callback`).

A first sign-in creates the account. Later sign-ins match the router's stable `sub`, so a changed email address keeps the same workspace. An existing account with the same verified email is linked instead of duplicated.

### Threads, OpenAI & Real-ESRGAN

- Each user pastes their own long-lived Threads access token (scopes `threads_basic`, `threads_content_publish`, `threads_manage_insights`) and OpenAI API key on the Settings page. A Threads account can be connected to one workspace only. The app validates the token, stores both encrypted, and refreshes the Threads token when it has fewer than 10 days left.
- Threads downloads post images from `APP_URL/media/...`, so `APP_URL` must be a public HTTPS address in production.
- Set `REALESRGAN_BIN` to a `realesrgan-ncnn-vulkan` binary (and `REALESRGAN_MODELS` if needed) to enable sharp zoom in the composer; without it the composer falls back to Lanczos.

## Deploy

Pushing to `main` runs `.github/workflows/deploy.yml`, which builds the frontend, runs backend checks, builds a Linux binary, and deploys to Dokploy using `DOKPLOY_URL`, `DOKPLOY_API_KEY`, and `DOKPLOY_APPLICATION_ID` secrets. The runtime image (`backend/docker/Dockerfile.runtime`) includes Real-ESRGAN running on CPU through Mesa lavapipe. Keep `/app/storage` on a persistent volume.

Required production environment variables: `APP_KEY`, `APP_URL`, and either `SEED_ADMIN_PASSWORD` (at least 8 characters, password login) or `SSO_ROUTER_URL` + `SSO_CLIENT_ID` + `SSO_CLIENT_SECRET` (Google sign-in).

## Security

Please report security issues privately following [SECURITY.md](./SECURITY.md).

## Contributing

Contributions are welcome! See [CONTRIBUTING.md](./CONTRIBUTING.md) for guidelines.

## License

[AGPL-3.0-or-later](./LICENSE). If you run a modified version as a service for others, you must offer them its source code.
