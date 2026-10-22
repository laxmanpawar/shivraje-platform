# Shivraje Enterprises Platform

Solar installation workforce, assignment, approval, and employee ledger.

**Stack:** Go API · React admin · Flutter (Android/iOS) · PostgreSQL  
**Money:** integer paise · **Rates:** assignment templates · **Photos:** out of scope for this build

## Folder structure

```text
shivraje-platform/
├── README.md
├── docker-compose.yml
├── api/
│   └── openapi.yaml
├── apps/
│   ├── admin-web/                 # React + TypeScript + Vite + Tailwind
│   └── employee-mobile/           # Flutter field app
├── services/
│   └── api/                       # Go modular monolith
│       ├── cmd/api/main.go
│       ├── db/migrations/
│       └── internal/
│           ├── auth/
│           ├── employees/
│           ├── sites/
│           ├── rates/
│           ├── assignments/
│           ├── ledger/
│           ├── httpx/
│           └── platform/
├── infra/docker/
└── docs/
    ├── architecture.md
    └── product-requirements.md
```

## Site lifecycle

`UNASSIGNED → ASSIGNED → IN_PROGRESS ⇄ BLOCKED → COMPLETED → APPROVED`

Admin approval is the only event that posts earnings. Helper wages use one share per capacity, deducted from the installer pool.

## Run locally

1. Start PostgreSQL (Docker Desktop, or any local Postgres 16).
2. Copy `services/api/.env.example` to `services/api/.env`; configure the
   `SEED_ADMIN_*` values and set `SEED=true` for the first run. Set `SEED=false`
   after the initial admin account is created.
3. `cd services/api && go run ./cmd/api`
4. `cd apps/admin-web && npm install && npm run dev`
5. Flutter: `cd apps/employee-mobile && flutter pub get && flutter run`

## Docker deployment with a public domain

The Compose deployment builds the Go API and admin frontend, runs PostgreSQL on a
private Compose network, and uses Caddy to serve the frontend and obtain HTTPS
certificates automatically for the configured public domain.

1. Point the domain's DNS A/AAAA records at the server and allow inbound TCP
   ports 80 and 443 plus UDP 443 in its firewall/security group.
2. Copy `.env.example` to `.env`; set `PUBLIC_DOMAIN`, unique database
   credentials, and a unique `JWT_SECRET` (at least 32 characters). Use
   URL-safe alphanumeric database passwords, for example `openssl rand -hex 32`.
3. For the first boot only, set `SEED=true` and provide
   `SEED_ADMIN_CODE`, `SEED_ADMIN_MOBILE`, `SEED_ADMIN_NAME`, and a
   `SEED_ADMIN_PASSWORD` of at least 12 characters.
4. Run `docker compose up --build -d`. After the first admin account has been
   created, set `SEED=false`, remove the `SEED_ADMIN_*` values from `.env`, and
   run `docker compose up -d`.
5. Open `https://<PUBLIC_DOMAIN>` and sign in with the configured admin credentials.

PostgreSQL is not published on a host port. Persistent database and Caddy
certificate data are stored in named Docker volumes. Back up the PostgreSQL
volume/database regularly; do not delete volumes when upgrading the deployment.

The employee Flutter app is not included in this web deployment; configure its
API URL to `https://<PUBLIC_DOMAIN>/api/v1` when building it.

### Build and push Docker Hub images

Set the independent semantic versions in `services/api/VERSION` and
`apps/admin-web/VERSION`, then run the Bash script from Git Bash, WSL, or a
Linux/macOS shell. The script fingerprints each image's build inputs and skips
images that have already been published unchanged. It builds and pushes changed
images with their respective version tags and `latest`. The default Docker Hub
username is `laxmanpawar`.

```bash
docker login -u laxmanpawar
bash scripts/publish-images.sh
```

To use another Docker Hub username or target architecture:

```bash
bash scripts/publish-images.sh YOUR_DOCKERHUB_USERNAME linux/arm64
```

Use `--no-push` to build changed images locally without pushing them. Their
build state is recorded separately, so a later normal run can push the local
images without rebuilding. The state is stored in the ignored local
`.image-publish-state` file.

```bash
bash scripts/publish-images.sh --no-push
```

The platform defaults to `linux/amd64`; use `linux/arm64` for ARM-based
instances. Set the Compose `api` and `frontend` image references to the
versioned image names printed by the script, then run `docker compose pull` and
`docker compose up -d` on the deployment host.
