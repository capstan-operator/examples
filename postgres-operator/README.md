# postgres-operator

Manages PostgreSQL instances in Kubernetes from a `Postgres` (`db.acme.io/v1`, short name `pg`) custom resource.

## How it works

- Applies a `StatefulSet`, a headless `Service`, and a generated password `Secret` (unless `spec.passwordSecret` points to an existing one).
- Patches bound `PersistentVolumeClaim` volumes when `spec.storage` grows. A CEL rule rejects shrinking storage.
- Pauses reconciliation with `NotReady("Paused", ...)` when `spec.paused` is true.
- Runs a mutating webhook to pin the image from `POSTGRES_REGISTRY` and a validating webhook to check that `spec.passwordSecret` exists.

## Run

```sh
go test ./...
capstan build --out=deploy
capstan run
```
