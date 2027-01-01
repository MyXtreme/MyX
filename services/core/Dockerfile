# The core API and its worker. Build it from this folder: docker build -t myx-core .
# The image starts the API; for a worker on its own, run it with
# --entrypoint /worker.
FROM golang:1.27.5-alpine AS build
WORKDIR /src
# Dependencies in their own layer, so a code change does not download them again.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/ ./cmd/api ./cmd/worker

# No shell and no root user: only the binaries, plus the CA certificates it needs
# for TLS to the database and the email provider.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ /
EXPOSE 8080
ENTRYPOINT ["/api"]
