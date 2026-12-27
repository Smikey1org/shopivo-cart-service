# =========================================
# BUILD STAGE
# =========================================
FROM golang:1.26-alpine AS build

WORKDIR /app

# Update Alpine OS packages
RUN apk update && apk upgrade --no-cache

# Install certificates and git if dependencies require it
RUN apk add --no-cache ca-certificates git

# Download dependencies separately for Docker layer caching
COPY go.mod go.sum ./

RUN go mod download

# Copy application source
COPY . .

# Build static Linux binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath \
    -ldflags="-s -w" \
    -o cart-service ./src

# =========================================
# PRODUCTION STAGE
# =========================================
FROM alpine:3.25

WORKDIR /app

# Update Alpine OS packages
RUN apk update && apk upgrade --no-cache

# Install CA certificates for HTTPS requests
RUN apk add --no-cache ca-certificates \
    && addgroup -S appgroup \
    && adduser -S appuser -G appgroup

# Copy compiled binary
COPY --from=build /app/cart-service .

# Run as non-root user
USER appuser

EXPOSE 5003

CMD ["./cart-service"]
