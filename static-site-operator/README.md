# static-site-operator

Builds and serves static websites in Kubernetes from a `StaticSite` (`web.acme.io/v1`, short name `site`) custom resource.

## How it works

- Resolves a Git repository ref through a `Resolver` service and polls on `spec.poll` via `RequeueAfter`.
- Applies a `Deployment` (clone and build init containers plus nginx), a `Service`, and an `Ingress`.
- When ref resolution fails, keeps serving the existing owned `Deployment` while marking the resource `NotReady`.

## Resource

```yaml
apiVersion: web.acme.io/v1
kind: StaticSite
metadata:
  name: docs
spec:
  repository: https://github.com/example/docs
  ref: main            # default "main"
  host: docs.example.com
  replicas: 2          # 1 to 10 (default 2)
  poll: 2m             # >= 30s or "" to disable (default "2m")
  build:
    image: node:22-alpine
    commands: ["npm ci", "npm run build"]
    output: dist
```

## Deploy

```sh
docker build -t static-site-operator:dev .
capstan build --out=deploy

kubectl create namespace static-site-operator
kubectl apply --server-side -f deploy/crds -f deploy/rbac
kubectl apply -n static-site-operator -f manifests/operator.yaml
```

## Test

```sh
go test ./...
```
