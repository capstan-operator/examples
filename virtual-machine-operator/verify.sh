#!/usr/bin/env bash
set -euo pipefail

START=$SECONDS
kubectl() { "$KUBECTL" --kubeconfig "$KUBECONFIG_FILE" "$@"; }
say() { printf '[%ss] %s\n' "$((SECONDS - START))" "$*"; }
fail() { say "FAIL: $*"; exit 1; }
ready() { kubectl get "$1" "$2" -o jsonpath="{.status.conditions[?(@.type==\"Ready\")].$3}"; }

wait_for() {
  local what=$1 timeout=$2
  shift 2
  for _ in $(seq "$timeout"); do
    "$@" && return 0
    sleep 1
  done
  fail "$what did not hold within ${timeout}s"
}

IMAGE="$(kubectl -n "$NAMESPACE" get deploy "$NAME" -o jsonpath='{.spec.template.spec.containers[0].image}')"

say "deploying the fake API in $NAMESPACE using $IMAGE"
kubectl -n "$NAMESPACE" apply -f - <<YAML
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fake-api
spec:
  replicas: 1
  selector:
    matchLabels:
      app: fake-api
  template:
    metadata:
      labels:
        app: fake-api
    spec:
      securityContext:
        runAsNonRoot: true
        runAsUser: 65532
      containers:
        - name: fake-api
          image: ${IMAGE}
          imagePullPolicy: IfNotPresent
          command: ["/operator", "fake-api"]
          env:
            - name: FAKE_API_TOKEN
              value: root
          ports:
            - name: http
              containerPort: 8090
          readinessProbe:
            httpGet:
              path: /healthz
              port: http
          securityContext:
            allowPrivilegeEscalation: false
---
apiVersion: v1
kind: Service
metadata:
  name: fake-api
spec:
  selector:
    app: fake-api
  ports:
    - name: http
      port: 8090
      targetPort: http
YAML
kubectl -n "$NAMESPACE" wait --for=condition=Available deploy/fake-api --timeout=120s
API="http://fake-api.${NAMESPACE}.svc.cluster.local:8090"
serves() { kubectl run "probe-$RANDOM" --rm -i --quiet --restart=Never --image=curlimages/curl:8.11.1 -- curl -sf "$API/healthz" >/dev/null 2>&1; }
wait_for "the fake API answers through its Service" 60 serves

kubectl create secret generic token --from-literal=token=root

say "a ProviderConfig and a VirtualMachine"
kubectl apply -f - <<YAML
apiVersion: compute.acme.io/v1
kind: ProviderConfig
metadata:
  name: fake
spec:
  endpoint: ${API}
  secretRef: token
---
apiVersion: compute.acme.io/v1
kind: VirtualMachine
metadata:
  name: web
spec:
  image: ubuntu-24
  cpu: 2
  memory: 4Gi
  providerRef: fake
YAML

kubectl wait --for=condition=Ready vm/web --timeout=120s
kubectl get vm web

[ "$(ready vm web reason)" = Running ] || fail "Ready reason is not Running"
[ "$(kubectl get vm web -o jsonpath='{.status.phase}')" = Running ] || fail "status.phase is not Running"
id="$(kubectl get vm web -o jsonpath='{.status.id}')"
[ -n "$id" ] || fail "status.id is empty"
[ "$(kubectl get secret web-connection -o jsonpath='{.data.id}' | base64 -d)" = "$id" ] || fail "web-connection does not hold the machine id"
[ "$(kubectl get secret web-connection -o jsonpath='{.metadata.ownerReferences[0].name}')" = web ] || fail "web-connection has no owner web"

say "a missing ProviderConfig is not ready"
kubectl apply -f - <<YAML
apiVersion: compute.acme.io/v1
kind: VirtualMachine
metadata:
  name: orphan
spec:
  image: ubuntu-24
  cpu: 1
  memory: 1Gi
  providerRef: absent
YAML
orphan_missing() { [ "$(ready vm orphan reason)" = ProviderConfigMissing ]; }
wait_for "orphan Ready reason ProviderConfigMissing" 30 orphan_missing
kubectl delete vm orphan

say "providerRef is immutable"
if kubectl patch vm web --type=merge -p '{"spec":{"providerRef":"other"}}' >/dev/null 2>&1; then
  fail "changing spec.providerRef should have been rejected"
fi

say "deleting the VirtualMachine deletes the machine"
kubectl delete vm web --timeout=60s
machines() { kubectl run "list-$RANDOM" --rm -i --quiet --restart=Never --image=curlimages/curl:8.11.1 -- curl -s -H "Authorization: Bearer root" "$API/vms"; }
none_left() { [ "$(machines | tr -d '[:space:]')" = "[]" ]; }
wait_for "the provider holds no machine" 30 none_left

say "the operator logs hold no panic"
if kubectl -n "$NAMESPACE" logs "deploy/$NAME" | grep -E -q 'panic:|runtime error:|FATAL'; then
  fail "operator logs contain panic or fatal error"
fi
say "verify complete"
