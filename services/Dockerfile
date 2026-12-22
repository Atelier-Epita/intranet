# Shared image for Go services. Build from the repository root:
#   docker build -f services/Dockerfile --build-arg SERVICE=authz .
# The build stage runs on the native platform and cross-compiles: emulating the Go compiler is several times slower.
FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG SERVICE
WORKDIR /src
COPY go.work go.work.sum ./
COPY pkg ./pkg
COPY tools/go.mod tools/go.sum ./tools/
COPY services ./services
ARG TARGETOS TARGETARCH
# HEIC/WebP can use purego to link a loader even with CGO disabled. Use bundled codecs.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -tags nodynamic -trimpath -ldflags="-s -w" -o /out/app ./services/${SERVICE}/cmd/${SERVICE}

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/app /app
USER nonroot:nonroot
ENTRYPOINT ["/app"]
