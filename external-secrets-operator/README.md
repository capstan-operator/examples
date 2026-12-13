# external-secrets-operator

Syncs secrets from a Vault-like HTTP API into Kubernetes `Secret` objects using `SecretStore` (`ss`) and `ExternalSecret` (`es`) resources in `secrets.acme.io/v1`.

## How it works

- Reads the `SecretStore` and its auth token `Secret`, fetches remote keys over `httpclient`, and writes the target `Secret`.
- Supports `Owner`, `Orphan` (`ApplyDetached`), `Merge` (`Patch`), and `None` creation policies, plus a finalizer to delete orphaned secrets when `deletionPolicy` is `Delete`.
- Refreshes on `spec.refreshInterval` using `date.Now` and counts sync calls with a Prometheus counter.
- Includes a `fake-api` console command to run an in-memory secret server locally.

## Resources

```yaml
apiVersion: secrets.acme.io/v1
kind: SecretStore
metadata:
  name: vault
spec:
  server: http://fake-api:8200
  tokenSecretRef: vault-token
---
apiVersion: secrets.acme.io/v1
kind: ExternalSecret
metadata:
  name: db-credentials
spec:
  secretStoreRef: vault
  refreshInterval: 1h
  target:
    name: db-secret
    creationPolicy: Owner     # Owner, Orphan, Merge, or None
    deletionPolicy: Retain    # Delete, Merge, or Retain
  data:
    - secretKey: password
      remoteRef:
        key: prod/db
        property: password
```

## Deploy

```sh
docker build -t external-secrets-operator:dev .
capstan build --out=deploy

kubectl create namespace external-secrets-operator
kubectl apply --server-side -f deploy/crds -f deploy/rbac
kubectl apply -n external-secrets-operator -f manifests/operator.yaml
```

## Test

```sh
go test ./...
```
