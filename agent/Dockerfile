# ── Build stage ───────────────────────────────────────────────────────────────
FROM golang:1.22-bookworm AS builder

# pcsclite headers + pkg-config are required to compile github.com/ebfe/scard (CGO).
RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc \
    libpcsclite-dev \
    pkg-config \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy all source first so go mod tidy can read imports and resolve real versions.
COPY . .

# GONOSUMDB=* — skip checksum DB so tidy can run without a committed go.sum.
# GOFLAGS=-mod=mod — allow go to write go.mod/go.sum during build.
ENV GONOSUMDB=*
ENV GOFLAGS=-mod=mod

RUN go mod tidy && \
    CGO_ENABLED=1 GOOS=linux go build -o dip-chip-agent .

# ── Runtime stage ─────────────────────────────────────────────────────────────
FROM debian:bookworm-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    libpcsclite1 \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /app/dip-chip-agent .

EXPOSE 3000

CMD ["./dip-chip-agent"]
