# API Reference

## Overview

Local base URL: `http://localhost:5003`

## Root Endpoint

### GET /

Returns service information.

```bash
curl -i http://localhost:5003/
```

Expected response body:

```json
{
  "service": "shopivo-cart-service",
  "message": "Welcome to Shopivo Cart API",
  "database": "MongoDB",
  "language": "Go",
  "framework": "Standard Library"
}
```

## Gateway Routing

The NGINX Gateway forwards the `/cart` prefix to `shopivo-cart:5003`, preserving the request URI. This does not confirm any specific cart operation endpoint.

## Cart Operations and Error Handling

The README documents only the root endpoint. Document actual cart routes, request/response schemas, authentication requirements and error formats when the implementation is available. Do not treat the gateway prefix as a confirmed API contract.
