# Deployment

## Overview

Run the service on the shared Docker network alongside MongoDB, Auth and Product. See [Local Development](development.md) for database initialization and the Docker environment configuration.

## Docker Deployment

The following commands assume the repository contains a working Dockerfile and the application listens on `0.0.0.0:5003` inside the container.

### 1. Build the Docker Image

```bash
docker build -t cart-service:latest .
```

### 2. Run the Cart Service

Use the Docker environment configuration in `.env`.

```bash
docker run -d \
  --name shopivo-cart \
  --network shopivo-network \
  --restart unless-stopped \
  --env-file .env \
  -p 5003:5003 \
  cart-service:latest
```

Ensure MongoDB, Auth, and Product containers are connected to `shopivo-network` and reachable using their configured hostnames.

### 3. Manage the Container

```bash
docker ps
docker logs -f shopivo-cart
docker stop shopivo-cart
docker start shopivo-cart
```

To remove the stopped Cart container:

```bash
docker rm shopivo-cart
```

## Service Availability

```bash
curl http://localhost:5003/
```

The root endpoint should return the welcome message shown above.

## Kubernetes Deployment

If deployed to Kubernetes, use a Deployment and a Service targeting container port `5003`. Use ConfigMaps for non-sensitive settings and Secrets for sensitive settings. Configure resource requests, limits and probes appropriate to the implementation.

These examples assume namespace `shopivo` and Deployment name `shopivo-cart-service`; substitute the actual names from your manifests.

```bash
kubectl get pods,svc -n shopivo
kubectl logs -f deployment/shopivo-cart-service -n shopivo
```

Use immutable image tags for releases. Manage image/configuration updates in your GitOps repository if Argo CD manages the deployment.

## Security Notes

- Never commit `.env` files or real database credentials.
- Replace example passwords with strong secrets outside local development.
- Use a dedicated MongoDB application user with access limited to `shopivo_cart` in production, rather than the root user.
- Avoid publicly exposing MongoDB ports.
- Use HTTPS and secure service-to-service communication in production.
- Back up MongoDB data regularly. Removing the named volume deletes its stored data.
