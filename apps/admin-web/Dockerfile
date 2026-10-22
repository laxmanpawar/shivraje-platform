FROM node:22-alpine AS build

WORKDIR /src
COPY apps/admin-web/package.json apps/admin-web/package-lock.json ./
RUN npm ci
COPY apps/admin-web/ ./
RUN npm run build

FROM caddy:2-alpine
COPY --from=build /src/dist /srv
COPY apps/admin-web/Caddyfile /etc/caddy/Caddyfile
EXPOSE 80 443 443/udp
