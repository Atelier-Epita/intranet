# syntax=docker/dockerfile:1
# Build from the repository root (the OpenAPI specs come from services/):
#   docker build -f docs/site/Dockerfile --build-context services=services -t atelier/docs docs/site
ARG NODE_IMAGE=node:22-alpine
ARG NGINX_IMAGE=nginxinc/nginx-unprivileged:1.29-alpine

FROM --platform=$BUILDPLATFORM ${NODE_IMAGE} AS build
RUN corepack enable
WORKDIR /src/docs/site
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --frozen-lockfile
COPY --from=services . /src/services
COPY . .
ARG DOCS_URL=https://docs.atelier-maker.fr
ENV DOCS_URL=${DOCS_URL}
RUN pnpm build

FROM ${NGINX_IMAGE}
COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/docs/site/build /usr/share/nginx/html
# The base image runs as the unprivileged user nginx (uid 101) and listens on 8080.
USER 101
EXPOSE 8080
