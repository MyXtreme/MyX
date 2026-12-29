# The core API. Build it from this folder: docker build -t myx-core .
FROM golang:1.27.5-alpine AS build
WORKDIR /src
# Dependencies in their own layer, so a code change does not download them again.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api ./cmd/api

# No shell and no root user: only the binary, plus the CA certificates it needs
# for TLS to the database and the email provider.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /api /api
EXPOSE 8080
ENTRYPOINT ["/api"]
