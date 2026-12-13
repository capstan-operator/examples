# virtual-machine-operator

Provisions and deletes external virtual machines through an HTTP provider API using `VirtualMachine` (`vm`) and `ProviderConfig` resources in `compute.acme.io/v1`.

## How it works

- Reads the `ProviderConfig` and auth token `Secret`, creates the VM with an idempotency key over `httpclient`, and polls with `NotReady("Provisioning", ...)` until it is running.
- Applies a `<name>-connection` `Secret` containing the provider machine ID and records provider latency in a Prometheus histogram.
- Uses a finalizer to delete the external VM before releasing the Kubernetes resource, with controller concurrency set to 5.
- Includes a `fake-api` console command for running an in-memory provider locally.

## Run

```sh
go test ./...
capstan fake-api
capstan run
```
