# Leviathan in a container, for trying it out locally:  docker compose up
# Real installs use install.sh and systemd instead (see README).

# --- Build ---------------------------------------------------------------
FROM golang:1.27-alpine AS build
WORKDIR /src

# Download modules first, in their own layer, so changing code doesn't
# download them again.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=docker
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/ironsquishy/leviathan/internal/buildinfo.Version=${VERSION}" \
    -o /leviathan ./cmd/leviathan

# --- Run -----------------------------------------------------------------
FROM alpine:3
COPY --from=build /leviathan /usr/local/bin/leviathan

ENV LEVIATHAN_ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["leviathan"]
CMD ["serve"]