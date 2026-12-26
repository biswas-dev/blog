# Build stage — runs on host arch, cross-compiles via GOARCH
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS base

ENV APP_HOME=/go/src/blog
RUN mkdir -p "$APP_HOME"

WORKDIR "$APP_HOME"

COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .

ARG TARGETARCH

# Version information for build-time injection
ARG VERSION=dev
ARG GIT_COMMIT=unknown
ARG BUILD_TIME=unknown
ARG GO_VERSION=unknown

RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build \
    -ldflags="-X 'anshumanbiswas.com/blog/version.Version=${VERSION}' \
              -X 'anshumanbiswas.com/blog/version.GitCommit=${GIT_COMMIT}' \
              -X 'anshumanbiswas.com/blog/version.BuildTime=${BUILD_TIME}' \
              -X 'anshumanbiswas.com/blog/version.GoVersion=${GO_VERSION}'" \
    -o /main .

# Craft app web builds (DeckCraft, PdfCraft) pinned in crafts.lock; rebuilt only when the lock changes
FROM --platform=$BUILDPLATFORM alpine:3.25 AS crafts
RUN apk add --no-cache curl unzip
WORKDIR /src
COPY crafts.lock ./
COPY scripts/crafts.sh ./scripts/
RUN scripts/crafts.sh fetch /vendor

FROM alpine:3.25 AS production

# Install PostgreSQL client for database backup/restore functionality
RUN apk --no-cache upgrade && apk add --no-cache postgresql19-client ca-certificates && pg_dump --version | grep -F ' 19.'

COPY --from=base /main .
COPY --from=base /go/src/blog/static ./static
COPY --from=crafts /vendor ./static/vendor
COPY --from=base /go/src/blog/templates ./templates
COPY --from=base /go/src/blog/themes ./themes
COPY --from=base /go/src/blog/css ./css

RUN mkdir -p /data/draw-data /static/uploads /static/slides && chown -R 1000:1000 /data/draw-data /static/uploads /static/slides
USER 1000:1000

CMD ["./main", "--listen-addr", ":22222"]
