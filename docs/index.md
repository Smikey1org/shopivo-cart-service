# Shopivo Cart Service

## Overview

The Cart Service handles shopping cart operations within the Shopivo microservices ecosystem and communicates with the Auth and Product services.

| Property | Value |
| --- | --- |
| Service Name | `shopivo-cart-service` |
| Language | Go |
| Framework | Standard Library |
| Database | MongoDB |
| Port | `5003` |
| Docker Image | `cart-service:latest` (suggested) |

### Welcome Message

```json
{
  "service": "shopivo-cart-service",
  "message": "Welcome to Shopivo Cart API",
  "database": "MongoDB",
  "language": "Go",
  "framework": "Standard Library"
}
```

## Responsibilities

- Handle shopping cart operations within the Shopivo platform.
- Store cart data in MongoDB.
- Integrate with Auth and Product services over HTTP.
- Expose an independent API on port `5003`.

The README confirms the root endpoint only; detailed cart operations should be documented from their implementation.

## Prerequisites

- Go (version specified in `go.mod`)
- Docker
- MongoDB
- Shopivo Auth Service (port `5001`)
- Shopivo Product Service (port `5002`)
- Docker network `shopivo-network`

## Related Documentation

- [Architecture](architecture.md)
- [Local Development](development.md)
- [API Reference](api-reference.md)
- [Deployment](deployment.md)
- [Troubleshooting](troubleshooting.md)
