# network-block-operator

Blocks egress to cloud provider IP ranges across selected namespaces from a cluster-scoped `NetworkBlock` (`net.acme.io/v1`, short name `nb`) custom resource.

## How it works

- Lists active `Namespace` objects matching `spec.namespaces` and watches namespace changes.
- Fetches AWS, Google, and Cloudflare IP ranges with the framework `httpclient` (with in-memory fallback cache) and refreshes every 6 hours.
- Applies one `NetworkPolicy` per matching namespace and prunes policies when a namespace no longer matches.

## Run

```sh
go test ./...
capstan build --out=deploy
capstan run
```
