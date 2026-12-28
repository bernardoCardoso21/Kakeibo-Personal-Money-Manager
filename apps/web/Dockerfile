# Build from the repository root: the web app uses the workspace packages.
FROM node:22-alpine AS build
RUN corepack enable
WORKDIR /src
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/web/package.json apps/web/
COPY packages/api-client/package.json packages/api-client/
COPY packages/shared/package.json packages/shared/
RUN pnpm install --frozen-lockfile --filter "@kakeibo/web..."
COPY packages packages
COPY apps/web apps/web
RUN pnpm --filter @kakeibo/web build

FROM caddy:2-alpine
COPY install/Caddyfile /etc/caddy/Caddyfile
COPY --from=build /src/apps/web/dist /srv
