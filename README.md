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
2. Copy `services/api/.env.example` to `services/api/.env`.
3. `cd services/api && go run ./cmd/api`
4. `cd apps/admin-web && npm install && npm run dev`
5. Flutter: `cd apps/employee-mobile && flutter pub get && flutter run`

Default owner login (seeded on first boot):

- Mobile or employee code: `9999999999` / `ADMIN`
- Password: `ChangeMe@123`
