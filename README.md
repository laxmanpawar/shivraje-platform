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

The production Compose stack pulls versioned API and admin-web images from
Docker Hub, runs PostgreSQL, and uses Caddy to serve the frontend and obtain
HTTPS certificates automatically.

### Continuous integration and image publishing

The **CI** GitHub Actions workflow runs API tests and vet, builds the admin web
app, analyzes the Flutter app, and builds both Docker images. Pull requests
build and validate images without publishing them. Successful runs on `main`
publish `shivraje-api` and `shivraje-admin-web` with their independent versions
from `services/api/VERSION` and `apps/admin-web/VERSION`, a commit-SHA tag, and
`latest`.

Before merging a release, update the relevant `VERSION` file(s). Configure these
repository Actions secrets:

- `DOCKERHUB_USERNAME`: Docker Hub account that owns the image repositories.
- `DOCKERHUB_TOKEN`: Docker Hub access token with permission to push and pull.

### Continuous deployment

The **Deploy** workflow is manually started from GitHub Actions and accepts an
API version and a frontend version, so either application can be deployed
independently. It connects to the Linux host over SSH, updates the Compose
deployment in `/opt/shivraje`, pulls the selected image tags, and waits for the
services to become healthy.

Create a GitHub Actions environment named `production`. Configure these
environment variables:

- `DEPLOY_HOST`: Linux server IP address or hostname.
- `DEPLOY_USER`: SSH user with permission to run Docker Compose.
- `DEPLOY_KNOWN_HOSTS`: pinned SSH host-key entry for the server. Verify the
  fingerprint with the hosting provider before saving it; do not trust an
  unverified `ssh-keyscan` result.
- `PUBLIC_DOMAIN`: DNS name pointed at the server (hostname only, no scheme).

Configure these environment secrets:

- `DEPLOY_SSH_KEY`: private key for the deployment user.
- `BOOTSTRAP_ADMIN_CODE`, `BOOTSTRAP_ADMIN_MOBILE`, `BOOTSTRAP_ADMIN_NAME`,
  and `BOOTSTRAP_ADMIN_PASSWORD`: initial account values, required only for
  the first deployment. The password must be at least 12 characters.

The workflow generates a unique database password and JWT secret on the server
on first deployment and stores them in `/opt/shivraje/.env` with restrictive
permissions. It seeds the initial administrator once, then disables seeding and
removes the bootstrap credentials from that server-side file. Remove the
`BOOTSTRAP_ADMIN_*` GitHub environment secrets after the first successful
deployment.

The server must have Docker Engine and Docker Compose v2 installed, allow inbound
TCP 80/443 and UDP 443, and have DNS pointed at it. The workflow authenticates
to Docker Hub for pulls and removes its temporary registry credentials after
each deployment. PostgreSQL and Caddy data are stored in named Docker volumes;
back up the database regularly and do not remove volumes during upgrades.

The employee Flutter app is not included in this web deployment; configure its
API URL to `https://<PUBLIC_DOMAIN>/api/v1` when building it.

### Manual Docker deployment

The root `docker-compose.yml` references published images. To deploy manually,
create a `.env` beside it with `DOCKERHUB_USERNAME`, `API_VERSION`,
`FRONTEND_VERSION`, `PUBLIC_DOMAIN`, `POSTGRES_USER`, `POSTGRES_DB`,
`POSTGRES_PASSWORD`, and `JWT_SECRET`; set the initial `SEED_ADMIN_*` values
and `SEED=true` only for first boot. Then run `docker compose pull` and
`docker compose up -d`. After the initial admin account is created, set
`SEED=false`, remove the `SEED_ADMIN_*` entries, and run `docker compose up -d`.

### Local/manual Docker Hub publishing

For local publishing, set the independent semantic versions in
`services/api/VERSION` and `apps/admin-web/VERSION`, then run the Bash script
from Git Bash, WSL, or a Linux/macOS shell. The script fingerprints each image's
build inputs and skips images already published unchanged.

```bash
docker login -u YOUR_DOCKERHUB_USERNAME
bash scripts/publish-images.sh YOUR_DOCKERHUB_USERNAME
```

To use another Docker Hub target architecture:

```bash
bash scripts/publish-images.sh YOUR_DOCKERHUB_USERNAME linux/arm64
```

Use `--no-push` to build changed images locally without pushing them. Their
build state is recorded separately in the ignored `.image-publish-state` file.
The script defaults to `linux/amd64`; the GitHub Actions workflow currently
publishes `linux/amd64` images.
