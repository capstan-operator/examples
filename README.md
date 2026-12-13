# Capstan examples

Five example Kubernetes operators built with [Capstan](https://capstan-operator.github.io/) (`github.com/capstan-operator/capstan`).

| Example | CRDs | Key features shown |
|---|---|---|
| [postgres-operator](postgres-operator/) | `Postgres` (`db.acme.io/v1`) | StatefulSet, PVC resize patching, mutating and validating webhooks, CEL rules, env config |
| [static-site-operator](static-site-operator/) | `StaticSite` (`web.acme.io/v1`) | Deployment + Service + Ingress, periodic polling, `NotReady` override, service injection |
| [network-block-operator](network-block-operator/) | `NetworkBlock` (`net.acme.io/v1`) | Cluster-scoped resource, cross-namespace `NetworkPolicy`, `httpclient` with fakes, `schema.Each` |
| [external-secrets-operator](external-secrets-operator/) | `ExternalSecret`, `SecretStore` (`secrets.acme.io/v1`) | Multiple CRDs, finalizers, `ApplyDetached`/`Patch`, test clock (`date.Now`), Prometheus counter, custom command |
| [virtual-machine-operator](virtual-machine-operator/) | `VirtualMachine`, `ProviderConfig` (`compute.acme.io/v1`) | External API provisioning, finalizer cleanup, concurrency limit, Prometheus histogram, custom command |

## Run tests

Each folder is its own Go module.

```sh
cd postgres-operator
go test ./...
```

## License

MIT. See [LICENSE.md](LICENSE.md).
