# Troubleshooting

## MongoDB Connection Failure

Check that MongoDB is running and can authenticate. Verify `MONGO_URI`, `MONGO_DATABASE`, hostname, port and the authentication database. The development root account authenticates against `admin`.

```bash
docker logs shopivo-mongo
docker exec -it shopivo-mongo mongosh -u admin -p --authenticationDatabase admin
```

Run `db.runCommand({ ping: 1 })` from the shell. If the volume already existed, changing initialization variables does not change existing credentials.

## Auth or Product Service Unavailable

Check `AUTH_SERVICE_URL` and `PRODUCT_SERVICE_URL`, service status and network connectivity. Use Docker DNS inside containers and localhost when running on the host.

## Cart API Not Responding

```bash
curl -i http://localhost:5003/
```

Verify the application listens on the container interface and the published port is correct.

## Container or Pod Not Running

```bash
docker ps -a
docker logs shopivo-cart
docker network inspect shopivo-network
```

Check the container exit code, environment configuration, dependency availability and published ports. On macOS, use `lsof -i :5003` to check for a host port conflict.

For Kubernetes, substitute your actual namespace and pod name:

```bash
kubectl get pods -n shopivo
kubectl describe pod <pod-name> -n shopivo
kubectl logs <pod-name> -n shopivo
kubectl logs <pod-name> -n shopivo --previous
```

For image pull failures, check image repository, tag, registry access and platform compatibility.

## Getting Support

Include the application version or image tag, environment, relevant sanitized logs, steps to reproduce and Kubernetes events if relevant. Do not share passwords, tokens or environment files.
