# external-secrets-operator

Syncs secrets from an external Vault-like HTTP API into Kubernetes `Secret` objects using `ExternalSecret` (`es`) and `SecretStore` (`ss`) resources in `secrets.acme.io/v1`.

## How it works

- Reads the `SecretStore` and its auth token `Secret`, fetches remote keys over `httpclient`, and writes the target `Secret`.
- Supports `Owner`, `Orphan` (`ApplyDetached`), `Merge` (`Patch`), and `None` creation policies, plus a finalizer to clean up orphaned secrets when `deletionPolicy` is `Delete`.
- Refreshes on `spec.refreshInterval` using the framework clock (`date.Now`) and counts sync calls with a Prometheus counter.
- Includes a `fake-api` console command for running an in-memory secret server locally.

## Run

```sh
go test ./...
capstan fake-api
capstan run
```
