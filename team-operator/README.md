# team-operator

Gives each team a namespace from a cluster-scoped `Team` (`platform.acme.io/v1alpha1`) custom resource.

## How it works

- Applies a `Namespace` named `team-<name>`, a `RoleBinding`, a `ResourceQuota` and a `NetworkPolicy`. The `Team` owns all four.
- The `RoleBinding` gives each member the built-in `edit` ClusterRole in the namespace.
- The `ResourceQuota` limits CPU and memory from `spec.quota`.
- The `NetworkPolicy` lets in the pods of the same namespace and the namespaces of the teams in `spec.allowFrom`. All other ingress is denied.
- Deleting a `Team` deletes the namespace, and with it everything inside. Kubernetes does this through the owner reference, so the operator has no finalizer.

## Resource

```yaml
apiVersion: platform.acme.io/v1alpha1
kind: Team
metadata:
  name: alpha          # a DNS label of at most 57 characters
spec:
  members: [ada@acme.io, grace@acme.io]   # at least 1
  quota:
    cpu: "2"           # default "4"
    memory: 4Gi        # default "8Gi"
  allowFrom: [beta]    # optional, names of other teams
```

## Deploy

```sh
kind create cluster --name team-operator --config kind.yaml --kubeconfig bin/kubeconfig
export KUBECONFIG=$PWD/bin/kubeconfig

docker build -t team-operator:dev .
kind load docker-image team-operator:dev --name team-operator
capstan build --out=deploy

kubectl create namespace team-operator
kubectl apply --server-side -f deploy/crds -f deploy/rbac
kubectl apply -n team-operator -f manifests/operator.yaml
```

`bootstrap/app.go` lists the `bind` verb on the `edit` ClusterRole in `Options.Permissions`. `capstan build` adds it to `deploy/rbac/role.yaml`. Without it, the API server refuses a `RoleBinding` that grants permissions the operator does not hold.

## Try it

```sh
kubectl apply -f - <<'YAML'
apiVersion: platform.acme.io/v1alpha1
kind: Team
metadata:
  name: alpha
spec:
  members: [ada@acme.io, grace@acme.io]
  quota:
    cpu: "2"
    memory: 4Gi
  allowFrom: [beta]
---
apiVersion: platform.acme.io/v1alpha1
kind: Team
metadata:
  name: beta
spec:
  members: [linus@acme.io]
YAML
```

```sh
kubectl get teams
```

```text
NAME    READY   NAMESPACE    AGE
alpha   True    team-alpha   5s
beta    True    team-beta    5s
```

```sh
kubectl -n team-alpha get rolebinding,resourcequota,networkpolicy
```

```text
NAME                                            ROLE               AGE
rolebinding.rbac.authorization.k8s.io/members   ClusterRole/edit   5s

NAME                   REQUEST   LIMIT                                   AGE
resourcequota/limits             limits.cpu: 0/2, limits.memory: 0/4Gi   5s

NAME                                      POD-SELECTOR   AGE
networkpolicy.networking.k8s.io/ingress   <none>         5s
```

```sh
capstan explain team/alpha
```

```text
Team alpha                                   Ready=True  Ready  (22s ago)
  generation 2, observed 2, last reconcile 10s ago, took 32ms, next on the next change
Applied
  Namespace      team-alpha          Current  Resource is current
  RoleBinding    team-alpha/members  Current  Resource is current
  ResourceQuota  team-alpha/limits   Current  Resource is current
  NetworkPolicy  team-alpha/ingress  Current  Resource is current
Ready
  Ready: 4 applied objects are current, computed by kstatus
Errors
  none in the last 4 reconciles
```

Change a member and the quota, and the objects follow:

```sh
kubectl patch team alpha --type=merge -p '{"spec":{"members":["ada@acme.io","hopper@acme.io"],"quota":{"cpu":"6"}}}'
kubectl -n team-alpha get resourcequota limits
```

```text
NAME     REQUEST   LIMIT                                   AGE
limits             limits.cpu: 0/6, limits.memory: 0/4Gi   15s
```

Delete a team and its namespace goes:

```sh
kubectl delete team beta
kubectl get ns | grep -E '^team-(alpha|beta) '
```

```text
team-alpha           Active   66s
```

## Test

```sh
go test ./...
```
