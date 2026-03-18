# Stage 1: Build
FROM golang:1.23-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /palisade ./cmd/palisade/

# Stage 2: Runtime
FROM alpine:3.19

LABEL org.opencontainers.image.source="https://github.com/palisade-dev/palisade"
LABEL org.opencontainers.image.title="palisade"
LABEL org.opencontainers.image.description="Policy-aware Terraform gateway for AI agents"
LABEL org.opencontainers.image.licenses="Apache-2.0"

RUN apk add --no-cache terraform

COPY --from=builder /palisade /palisade

ENTRYPOINT ["/palisade"]
