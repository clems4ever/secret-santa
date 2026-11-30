# syntax=docker/dockerfile:1

# --- Frontend --------------------------------------------------------------
FROM --platform=$BUILDPLATFORM node:22-alpine AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# --- Backend (production entry point only: real Google sign-in) ------------
FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS api
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY backend/go.mod ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w" -o /out/secret-santa ./cmd/server \
 && mkdir -p /out/data

# --- Runtime ----------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /out/secret-santa /secret-santa
COPY --from=web /web/dist /static
COPY --from=api --chown=nonroot:nonroot /out/data /data
ENV ADDR=:8080 \
    STATIC_DIR=/static \
    DATA_FILE=/data/santa.json \
    DEFAULT_LANGUAGE=en
VOLUME /data
EXPOSE 8080
USER nonroot
ENTRYPOINT ["/secret-santa"]
