# virtual-machine-operator

Provisions and deletes external virtual machines through an HTTP provider API using `ProviderConfig` and `VirtualMachine` (`vm`) resources in `compute.acme.io/v1`.

## How it works

- Reads the `ProviderConfig` and auth token `Secret`, creates the VM with an idempotency key over `httpclient`, and polls with `NotReadyf("Provisioning", ...)` until it is running.
- Applies a `<name>-connection` `Secret` with the provider machine ID and records call latency in a Prometheus histogram.
- Uses a finalizer to delete the external VM before releasing the Kubernetes resource, with controller concurrency set to 5.
- Includes a `fake-api` console command to run an in-memory provider locally.

## Resources

```yaml
apiVersion: compute.acme.io/v1
kind: ProviderConfig
metadata:
  name: cloud
spec:
  endpoint: http://fake-api:8090
  secretRef: cloud-token
---
apiVersion: compute.acme.io/v1
kind: VirtualMachine
metadata:
  name: worker-1
spec:
  image: ubuntu-24.04
  cpu: 2               # >= 1
  memory: 4Gi
  providerRef: cloud   # immutable
```

## Deploy

```sh
docker build -t virtual-machine-operator:dev .
capstan build --out=deploy

kubectl create namespace virtual-machine-operator
kubectl apply --server-side -f deploy/crds -f deploy/rbac
kubectl apply -n virtual-machine-operator -f manifests/operator.yaml
```

## Test

```sh
go test ./...
```
