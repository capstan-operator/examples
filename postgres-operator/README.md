# postgres-operator

Manages PostgreSQL instances in Kubernetes from a `Postgres` (`db.acme.io/v1`, short name `pg`) custom resource.

## How it works

- Applies a `StatefulSet`, a headless `Service`, and a generated password `Secret` (unless `spec.passwordSecret` is set).
- Patches bound `PersistentVolumeClaim` volumes when `spec.storage` grows. A CEL rule rejects shrinking storage.
- Pauses reconciliation with `NotReadyf("Paused", ...)` when `spec.paused` is true.
- Runs a mutating webhook to pin the image from `POSTGRES_REGISTRY` and a validating webhook to check that `spec.passwordSecret` exists.

## Resource

```yaml
apiVersion: db.acme.io/v1
kind: Postgres
metadata:
  name: orders
spec:
  version: "17"        # "16" or "17", immutable (default "17")
  storage: 10Gi        # cannot shrink (default "10Gi")
  replicas: 1          # 1 to 3 (default 1)
  database: orders     # default "app"
  # image: postgres:17
  # passwordSecret: orders-password
  # paused: false
```

## Deploy

```sh
docker build -t postgres-operator:dev .
capstan build --out=deploy --namespace=postgres-operator --service=postgres-operator

kubectl create namespace postgres-operator
kubectl apply --server-side -f deploy/crds -f deploy/rbac -f deploy/webhooks
kubectl apply -n postgres-operator -f manifests/operator.yaml
```

## Test

```sh
go test ./...
```
