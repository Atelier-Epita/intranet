# Shared image for Go services. Build from the repository root:
#   docker build -f services/Dockerfile --build-arg SERVICE=authz .
# The build stage runs on the native platform and cross-compiles: emulating the Go compiler is several times slower.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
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

# finance prints the quotes with Typst (static binary, checked against the release digests).
ARG TYPST_VERSION=0.15.1
RUN mkdir -p /out/usr/local/bin && if [ "$SERVICE" = finance ]; then \
      case "$TARGETARCH" in \
        amd64) arch=x86_64 sum=a6d077d0a95eed5a2eba715b2dae06be954f624ccbf85758a03f389ded33118c ;; \
        arm64) arch=aarch64 sum=5aa8d74a3d906e60ea12a66ac2f37f8eef1b14cbad7182a745e393a10c23dcee ;; \
        *) echo "no typst for $TARGETARCH" >&2; exit 1 ;; \
      esac && \
      wget -qO /tmp/typst.tar.xz "https://github.com/typst/typst/releases/download/v$TYPST_VERSION/typst-$arch-unknown-linux-musl.tar.xz" && \
      echo "$sum  /tmp/typst.tar.xz" | sha256sum -c - && \
      tar -xJf /tmp/typst.tar.xz -C /out/usr/local/bin --strip-components=1 "typst-$arch-unknown-linux-musl/typst"; \
    fi

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/ /
USER nonroot:nonroot
ENTRYPOINT ["/app"]
