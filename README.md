# Capstan examples

Five example Kubernetes operators built with [Capstan](https://capstan-operator.github.io/) (`github.com/capstan-operator/capstan`).

| Example | CRDs | Key features shown |
|---|---|---|
| [postgres-operator](postgres-operator/) | `Postgres` (`db.acme.io/v1`) | StatefulSet, PVC resize patching, mutating and validating webhooks, CEL rules, env config |
| [network-block-operator](network-block-operator/) | `NetworkBlock` (`net.acme.io/v1`) | Cluster-scoped resource, cross-namespace `NetworkPolicy`, `httpclient` with fakes, `schema.Each` |
| [external-secrets-operator](external-secrets-operator/) | `ExternalSecret`, `SecretStore` (`secrets.acme.io/v1`) | Multiple CRDs, finalizers, `ApplyDetached`/`Patch`, test clock (`date.Now`), Prometheus counter, custom command |
| [team-operator](team-operator/) | `Team` (`platform.acme.io/v1alpha1`) | Cluster-scoped owner of a namespace, `RoleBinding`, `ResourceQuota` and `NetworkPolicy`, schema defaults and rules, printer column |
| [virtual-machine-operator](virtual-machine-operator/) | `VirtualMachine`, `ProviderConfig` (`compute.acme.io/v1`) | External API provisioning, finalizer cleanup, concurrency limit, Prometheus histogram, custom command |

## Develop

Install [mise](https://mise.jdx.dev/), then run:

```sh
mise install
```

This installs Go, golangci-lint and pre-commit, and sets up the git hooks. Commits run the format, vet, tidy and lint checks. Pushes run the tests. Each check runs only in the modules with changed files.

## Run tests

Each folder is its own Go module.

```sh
cd postgres-operator
go test ./...
```

## License

MIT. See [LICENSE.md](LICENSE.md).
