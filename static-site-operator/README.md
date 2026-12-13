# static-site-operator

Builds and serves static websites in Kubernetes from a `StaticSite` (`web.acme.io/v1`, short name `site`) custom resource.

## How it works

- Resolves a Git repository ref through a `Resolver` service and polls on `spec.poll` via `RequeueAfter`.
- Applies a `Deployment` (clone and build init containers plus nginx), a `Service`, and an `Ingress`.
- When ref resolution fails, keeps serving the existing owned `Deployment` while marking the resource `NotReady`.

## Run

```sh
go test ./...
capstan build --out=deploy
capstan run
```
