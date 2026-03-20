# Stage 1: Build
FROM golang:1.25-alpine AS builder

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /palisade ./cmd/palisade/

# Stage 2: Runtime
FROM alpine:3.21

LABEL org.opencontainers.image.source="https://github.com/safoinme/palisade"
LABEL org.opencontainers.image.title="palisade"
LABEL org.opencontainers.image.description="Infrastructure change guardian for AI agents — supports Terraform, OpenTofu, and kubectl"
LABEL org.opencontainers.image.licenses="Apache-2.0"

RUN apk add --no-cache terraform kubectl

COPY --from=builder /palisade /palisade
COPY policies/ /policies/

ENTRYPOINT ["/palisade"]
