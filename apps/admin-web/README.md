# Admin web

```
npm install
npm run generate:api
npm run dev
```

`generate:api` turns `api/openapi.yaml` into TypeScript types (`src/shared/api/schema.d.ts`). Pages talk to `IShivrajeApi`, not raw `fetch`.

http://localhost:5173 proxies `/api` to `:8080`.

Seed: `ADMIN` / `ChangeMe@123`.
