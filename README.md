# Shopivo Cart Service

Cart microservice for the **Shopivo** platform, built with Go, the Go standard library, and MongoDB.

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

## Prerequisites

- Go (version specified in `go.mod`)
- Docker
- MongoDB
- Shopivo Auth Service (port `5001`)
- Shopivo Product Service (port `5002`)
- Docker network `shopivo-network`

## MongoDB Setup

### 1. Create the Docker Network

Skip this step if the network already exists.

```bash
docker network create shopivo-network
```

### 2. Create a Persistent Volume

```bash
docker volume create shopivo-mongo-data
```

### 3. Run the MongoDB Container

```bash
docker run -d \
  --name shopivo-mongo \
  --network shopivo-network \
  --restart unless-stopped \
  -e MONGO_INITDB_ROOT_USERNAME=admin \
  -e MONGO_INITDB_ROOT_PASSWORD=password \
  -v shopivo-mongo-data:/data/db \
  -p 127.0.0.1:27017:27017 \
  mongo:8.0
```

The port mapping allows local development from the host machine. Omit it if only Docker containers need database access. The credentials above are development examples only. Initialization variables apply when the data directory is first initialized.

### 4. Verify MongoDB

```bash
docker ps
docker logs shopivo-mongo
docker exec -it shopivo-mongo mongosh -u admin -p --authenticationDatabase admin
```

Enter the configured password when prompted. In the MongoDB shell:

```javascript
db.runCommand({ ping: 1 })
use shopivo_cart
```

MongoDB creates the database automatically when data is first written. Exit the shell with `exit`.

## Environment Variables

Create a `.env` file in the project root.

### Docker Environment

```dotenv
PORT=5003
MONGO_URI=mongodb://admin:password@shopivo-mongo:27017/
MONGO_DATABASE=shopivo_cart
AUTH_SERVICE_URL=http://shopivo-auth:5001
PRODUCT_SERVICE_URL=http://shopivo-product:5002
```

| Variable | Description | Example |
| --- | --- | --- |
| `PORT` | Cart API port | `5003` |
| `MONGO_URI` | MongoDB connection URI | `mongodb://admin:password@shopivo-mongo:27017/` |
| `MONGO_DATABASE` | Cart database name | `shopivo_cart` |
| `AUTH_SERVICE_URL` | Authentication service URL | `http://shopivo-auth:5001` |
| `PRODUCT_SERVICE_URL` | Product service URL | `http://shopivo-product:5002` |

The MongoDB root user authenticates against the `admin` database. You can explicitly append `?authSource=admin` to the URI.

### Local Development Environment

When running Go directly on your host machine, use published localhost ports instead of Docker container hostnames.

```dotenv
PORT=5003
MONGO_URI=mongodb://admin:password@localhost:27017/?authSource=admin
MONGO_DATABASE=shopivo_cart
AUTH_SERVICE_URL=http://localhost:5001
PRODUCT_SERVICE_URL=http://localhost:5002
```

Ensure the Auth and Product services are running and accessible at these addresses.

## Installation & Local Development

### 1. Clone the Repository

```bash
git clone <repository-url>
cd shopivo-cart-service
```

### 2. Install Dependencies

```bash
go mod tidy
go mod download
```

### 3. Configure Environment Variables

Create `.env` using the local configuration above. If the application does not automatically load `.env`, export the variables in a Bash-compatible shell:

```bash
set -a
source .env
set +a
```

### 4. Start the Development Server

```bash
go run src/main.go
```

The service should be available at `http://localhost:5003`.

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

## Project Architecture

```text
                  SHOPIVO ECOSYSTEM
                          |
                     Cart Service
                      Port: 5003
                          |
                  Go Standard Library
                          |
           +--------------+--------------+
           |              |              |
      Auth Service   Product Service   MongoDB
       Port: 5001      Port: 5002     Port: 27017
                                      shopivo_cart
```

## Development Commands

| Command | Description |
| --- | --- |
| `go mod tidy` | Synchronize module dependencies |
| `go mod download` | Download dependencies |
| `go run src/main.go` | Start development server |
| `go test ./...` | Run Go tests |
| `docker build -t cart-service:latest .` | Build Docker image |
| `docker logs -f shopivo-cart` | View Cart Service logs |
| `docker logs -f shopivo-mongo` | View MongoDB logs |
| `docker stop shopivo-mongo` | Stop MongoDB |
| `docker start shopivo-mongo` | Restart an existing MongoDB container |

## Security Notes

- Never commit `.env` files or real database credentials.
- Replace example passwords with strong secrets outside local development.
- Use a dedicated MongoDB application user with access limited to `shopivo_cart` in production, rather than the root user.
- Avoid publicly exposing MongoDB ports.
- Use HTTPS and secure service-to-service communication in production.
- Back up MongoDB data regularly. Removing the named volume deletes its stored data.

## License

This project is part of the **Shopivo** platform.
