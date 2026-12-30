# Architecture

## Overview

The service uses Go's standard library for HTTP handling and MongoDB for cart persistence. Auth and Product are configured as HTTP dependencies.

## High-Level Architecture

```mermaid
flowchart TD
    Web[Shopivo Web] --> Gateway[NGINX Gateway]
    Gateway --> Cart["Cart Service :5003"]
    Cart --> Auth["Auth Service :5001"]
    Cart --> Product["Product Service :5002"]
    Cart --> Mongo[("MongoDB :27017")]
```

## Application Layers

| Layer | Responsibility |
|---|---|
| HTTP | Receive requests using the Go standard library |
| Application | Handle shopping cart operations |
| Integration | Access Auth and Product services through configured URLs |
| Persistence | Store cart data in MongoDB |

The layer names describe logical responsibilities, not confirmed source-code packages.

## Database Architecture

| Property | Value |
|---|---|
| Database | `shopivo_cart` |
| Container hostname | `shopivo-mongo` |
| Port | 27017 |
| Development image | `mongo:8.0` |
| Persistent volume | `shopivo-mongo-data` |

## Container Networking

All dependencies should share `shopivo-network`. When Go runs on the host, use published localhost ports instead of container DNS names.

Production should use a dedicated database user with permissions limited to the cart database. No collection schema or service-to-service request contracts are specified in the README.
