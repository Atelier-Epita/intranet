# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

# --- Build: install deps, build client assets and a self-contained SSR bundle.
# The output is plain JavaScript, so it is built once on the native platform for every target.
FROM --platform=$BUILDPLATFORM node:22-alpine@sha256:83d923b3c7447fd998cbada9d918d67f64efc7375a104f4ce681f0e8cd496400 AS build
WORKDIR /src
RUN npm install -g pnpm@11.28.3
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY . .
# Fallback public API URL baked at build time; the runtime VITE_API_URL env var takes precedence.
ARG VITE_API_URL=http://localhost:8080
ENV VITE_API_URL=${VITE_API_URL}
ARG VITE_ADDRESS_COMPLETION_URL=https://data.geopf.fr/geocodage/completion/
ENV VITE_ADDRESS_COMPLETION_URL=${VITE_ADDRESS_COMPLETION_URL}
RUN pnpm build \
  && mkdir -p /out/node_modules \
  && cp -rL node_modules/srvx /out/node_modules/srvx \
  && cp -r dist server.mjs package.json /out/

# --- Runtime: node only, no package manager, non-root.
FROM node:22-alpine@sha256:83d923b3c7447fd998cbada9d918d67f64efc7375a104f4ce681f0e8cd496400 AS runtime
ENV NODE_ENV=production \
    PORT=3000 \
    HOST=0.0.0.0
# Security updates of the base; its package managers are not used here.
RUN apk upgrade --no-cache \
  && rm -rf /usr/local/lib/node_modules /usr/local/bin/npm /usr/local/bin/npx /usr/local/bin/corepack /usr/local/bin/yarn* /opt/yarn-*
WORKDIR /app
COPY --from=build --chown=node:node /out ./
USER node
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- "http://127.0.0.1:${PORT}/favicon.svg" > /dev/null || exit 1
CMD ["node", "server.mjs"]
