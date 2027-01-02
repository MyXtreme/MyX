# The core API, its worker and the live races. Build it from this folder:
# docker build -t myx-core . The image starts the API; for the others run it with
# --entrypoint /worker or /realtime. It also holds the migrations and the tool
# that runs them, so a version always comes with its own.
#
# Go compiles for another processor by itself, so an Arm image needs no
# emulation: the build stage runs on the machine that builds.
FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS build
ARG TARGETARCH
ENV CGO_ENABLED=0 GOARCH=$TARGETARCH
WORKDIR /src
# goose, with only the Postgres driver. Keep it at the version used locally.
RUN go install -ldflags="-s -w" \
      -tags="no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb" \
      github.com/pressly/goose/v3/cmd/goose@v3.30.2 \
    && install -D "$(find /go/bin -name goose)" /out/goose
# Dependencies in their own layer, so a code change does not download them again.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/worker ./cmd/realtime

# No shell and no root user: only the binaries, plus the CA certificates it needs
# for TLS to the database and the email provider.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /
COPY migrations /migrations
EXPOSE 8080 8081
ENTRYPOINT ["/api"]
