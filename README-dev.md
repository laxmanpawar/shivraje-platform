# Developer and deployment guide

How to run Shivraje Platform locally and how to put it on a server. Product overview stays in `README.md`.

## What you need

| Tool | Version | Used for |
|---|---|---|
| Go | 1.22+ | API |
| Node.js | 20+ | Admin web |
| PostgreSQL | 16 | Database |
| Docker Desktop | optional | Postgres (and later, containers) |
| Flutter SDK | 3.19+ | Employee Android/iOS app |
| Git | any | Source control |

On Windows, after installing Go, **open a new terminal** so `PATH` includes Go. Check:

```powershell
go version
node -v
```

If `go` is not found, add `C:\Program Files\Go\bin` to your user PATH and restart the terminal.

## Repository layout (run from)

Preferred copy of this repo:

`D:\Laxman\Projects\shakti_scripts\shivraje-platform`

```text
shivraje-platform/
├── docker-compose.yml          # Postgres only (MVP)
├── services/api/               # Go API — port 8080
├── apps/admin-web/             # React admin — port 5173
└── apps/employee-mobile/       # Flutter field app
```

## 1. Start PostgreSQL

From the repo root:

```powershell
docker compose up -d
```

That starts Postgres 16 with:

- database `shivraje`
- user / password `shivraje` / `shivraje`
- port `5432`

Without Docker, create the same database on a local Postgres and set `DATABASE_URL` accordingly.

Confirm:

```powershell
docker compose ps
```

## 2. Start the API

```powershell
cd services\api
copy .env.example .env
go mod tidy
go run ./cmd/api
```

API listens on **http://localhost:8080**.

Health check:

```powershell
curl http://localhost:8080/health
```

Expected: `{"ok":true}`

On first boot with `SEED=true`, the API applies SQL migrations and creates the
configured initial administrator plus the default rate template. After that
account is created, set `SEED=false`.

### API environment (`services/api/.env`)

The API uses **GORM** (Postgres or SQLite). Every table embeds `models.Base`: `id`, `created_at`, `updated_at`, `deleted_at`, `created_by`, `updated_by`. Auth is still JWT + bcrypt; user/session rows go through GORM like everything else. AutoMigrate runs on boot.

If you already applied the old raw SQL schema, use a **fresh database** once so GORM can create the audit columns cleanly.

Without Docker, either install Postgres or switch to SQLite:

```
DB_DRIVER=sqlite
DATABASE_URL=file:shivraje.db?cache=shared&_pragma=foreign_keys(1)
```

| Variable | Local default | Notes |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `DB_DRIVER` | `postgres` | `postgres` or `sqlite` |
| `DATABASE_URL` | `postgres://shivraje:shivraje@localhost:5432/shivraje?sslmode=disable` | DSN for the chosen driver |
| `JWT_SECRET` | change in any shared environment | Signing key for access tokens |
| `CORS_ORIGIN` | `http://localhost:5173` | Admin origin |
| `SEED` | `false` | Set `true` for a one-time initial admin account and rate setup |
| `SEED_ADMIN_CODE` | empty | Employee code for the initial admin; required when seeding |
| `SEED_ADMIN_MOBILE` | empty | Mobile for the initial admin; required when seeding |
| `SEED_ADMIN_NAME` | empty | Full name for the initial admin; required when seeding |
| `SEED_ADMIN_PASSWORD` | empty | Initial password (minimum 12 characters); required when seeding |

Never commit a production `.env`. `.env` is gitignored.

### Initial administrator

The first boot can create an administrator using the four `SEED_ADMIN_*`
settings above. Login identifier can be the configured employee code or mobile
number. Once the account exists, set `SEED=false`; additional employees can be
created from the admin UI.

## 3. Start the admin web app

In a second terminal:

```powershell
cd apps\admin-web
npm install
npm run dev
```

Open **http://localhost:5173**. Vite proxies `/api` to `http://localhost:8080`.

Sign in using the employee code or mobile number and password configured through
`SEED_ADMIN_CODE`, `SEED_ADMIN_MOBILE`, and `SEED_ADMIN_PASSWORD`.

Production build of the admin UI:

```powershell
cd apps\admin-web
npm run build
```

Output is `apps/admin-web/dist`. Serve that folder with nginx, Caddy, or an object-storage static host.

## 4. Start the employee mobile app

```powershell
cd apps\employee-mobile
flutter pub get
```

Android emulator (API on the same machine):

```powershell
flutter run --dart-define=API_URL=http://10.0.2.2:8080/api/v1
```

Windows / Chrome (API on localhost):

```powershell
flutter run -d windows --dart-define=API_URL=http://localhost:8080/api/v1
flutter run -d chrome --dart-define=API_URL=http://localhost:8080/api/v1
```

Physical phone: use your PC's LAN IP (example `http://192.168.1.20:8080/api/v1`) and allow that origin in the API if you add extra CORS rules later.

## Typical local workflow

1. Admin: **Sites** — import `docs/sample-sites.csv` or use seeded sites.
2. Open a site → pick template **Standard 2026** → installer + helpers → **Preview wages** → **Assign**.
3. Field app (installer `INST001`): **Start installation** → set completion date `YYYY-MM-DD` → **Mark completed**. Optional: **Mark blocked** with a reason, then **Resume**.
4. Admin: **Approve & post earnings** (this is the only step that writes the ledger).
5. Admin: **Payments** — amount, method, **required description**.

CSV import columns:

`ProjectNo,BeneficiaryId,BeneficiaryName,ContactNo,City,Tehsil,Address,Date,Aging,PumpLoad`

Re-import upserts on `BeneficiaryId`. `ProjectNo` is not unique. `Aging` is stored as supplied.

## Stop local services

```powershell
# API and Vite: Ctrl+C in those terminals
docker compose down          # stops Postgres (keeps volume)
docker compose down -v       # also deletes database data
```

## Deployment

MVP target: **one Go process + one managed PostgreSQL + static admin files**. No Kubernetes. Redis, FCM, and object storage wait until they are needed.

### 1. Secrets and environments

Use three environments: `dev`, `staging`, `production`.

For each:

- Strong unique `JWT_SECRET`
- Use `SEED=true` only for the initial boot with unique `SEED_ADMIN_*` credentials; set it to `false` after the first admin is created
- `DATABASE_URL` pointing at that environment’s Postgres (`sslmode=require` on managed hosts)
- `CORS_ORIGIN` set to the real admin HTTPS origin
- Remove initial-admin password values from deployment configuration after bootstrap

### 2. Database

Use a managed Postgres (RDS, Cloud SQL, Azure Database, or similar).

- Daily automated backups
- Test a restore before go-live
- Do not expose port 5432 to the public internet
- App user should be able to migrate schema but not drop the instance

The API applies files in `services/api/db/migrations/` on startup. Deploy **one API instance first** when you add a migration, then scale out.

### 3. Build the API binary

Linux server:

```powershell
cd services\api
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -o api ./cmd/api
```

Run behind systemd or a process manager:

```text
EnvironmentFile=/etc/shivraje/api.env
ExecStart=/opt/shivraje/api
```

Put a reverse proxy (Caddy or nginx) in front with HTTPS. Proxy `/api` and `/health` to `127.0.0.1:8080`.

Example nginx location:

```nginx
location /api/ {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_set_header Authorization $http_authorization;
    proxy_set_header Idempotency-Key $http_idempotency_key;
}

location /health {
    proxy_pass http://127.0.0.1:8080/health;
}
```

### 4. Deploy the admin web app

```powershell
cd apps\admin-web
npm ci
npm run build
```

Upload `dist/` to:

- the same host (`root` in nginx), or
- S3 + CloudFront / equivalent

If the admin is on another domain than the API, set:

```text
VITE_API_URL=https://api.example.com/api/v1
```

at build time so the browser calls the public API. Keep `CORS_ORIGIN` in the API env equal to the admin origin (`https://admin.example.com`).

### 5. Employee app stores

- Android: `flutter build appbundle --dart-define=API_URL=https://api.example.com/api/v1`
- iOS: `flutter build ipa` with the same define, after Apple/Firebase setup

Do not ship the local seed password in a production build. Point only at HTTPS.

### 6. Optional Docker packaging (later)

`docker-compose.yml` today is Postgres-only. When you containerize the API:

- one image for `services/api`
- one image or static volume for `apps/admin-web/dist`
- Postgres as a managed service in production, not a container on a single VM if you can avoid it
- pass env vars at runtime; do not bake secrets into the image

### 7. Checks after a release

- `GET /health` returns OK
- Owner can log in
- Import does not duplicate `BeneficiaryId`
- Assign preview: 3HP pool ₹2,300 with two ₹500 helpers → installer ₹1,300
- Approve twice does not double-post earnings
- Template edit does not change already approved rows
- Payment with empty description is rejected
- Worker cannot open another employee’s ledger

### 8. CI (recommended)

GitHub Actions (or equivalent) on each push:

1. `go test ./...` in `services/api`
2. `go build ./cmd/api`
3. `npm ci && npm run build` in `apps/admin-web`
4. Optional: `flutter analyze` in `apps/employee-mobile`

Deploy staging from `main`; promote to production with a tagged release.

## Troubleshooting

| Symptom | What to try |
|---|---|
| `go` is not recognized | Re-open the terminal; add Go `bin` to PATH |
| `database: ... connection refused` | Start `docker compose up -d`; confirm port 5432 |
| Admin login fails with network error | API not running; or CORS / proxy — use Vite `npm run dev` so `/api` is proxied |
| `invalid credentials` | Use the employee code or mobile number and password configured for the initial admin |
| Flutter cannot reach API | Emulator needs `10.0.2.2`, not `localhost` |
| Duplicate earnings | Approvals are idempotent; check you are not using a fresh DB with the same site assigned twice under a new assignment version after cancel |

## Out of scope in this build

Photo upload, push notifications, offline sync, opening-balance Excel import, and forgot-password. Those are later phases.
