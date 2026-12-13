# network-block-operator

Blocks traffic to cloud provider or CIDR IP ranges across selected namespaces from a cluster-scoped `NetworkBlock` (`net.acme.io/v1`, short name `nb`) custom resource.

## How it works

- Lists active `Namespace` objects matching `spec.namespaces` and watches namespace changes.
- Fetches AWS, Google, and Cloudflare IP ranges with the framework `httpclient` (with in-memory fallback cache) and refreshes every 6 hours.
- Applies one `NetworkPolicy` per matching namespace and prunes policies when a namespace no longer matches.

## Resource

```yaml
apiVersion: net.acme.io/v1
kind: NetworkBlock
metadata:
  name: block-cloud-egress
spec:
  direction: egress    # "ingress", "egress", or "both" (default "ingress")
  namespaces:
    tier: restricted
  pods:
    app: worker
  block:
    - provider: aws    # "aws", "google", or "cloudflare"
      regions: ["us-east-1"]
      services: ["S3"]
    - cidr: 203.0.113.0/24
```

## Deploy

```sh
docker build -t network-block-operator:dev .
capstan build --out=deploy

kubectl create namespace network-block-operator
kubectl apply --server-side -f deploy/crds -f deploy/rbac
kubectl apply -n network-block-operator -f manifests/operator.yaml
```

## Test

```sh
go test ./...
```
