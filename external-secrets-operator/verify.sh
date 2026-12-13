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

say "a value in the store"
store_put() { kubectl run "put-$RANDOM" --rm -i --quiet --restart=Never --image=curlimages/curl:8.11.1 -- curl -s -X PUT -H "Authorization: Bearer root" -d "$2" "$API/v1/$1"; }
store_put db '{"password":"s3cret","user":"orders"}'

kubectl apply -f - <<YAML
apiVersion: secrets.acme.io/v1
kind: SecretStore
metadata:
  name: vault
spec:
  server: ${API}
  tokenSecretRef: token
---
apiVersion: secrets.acme.io/v1
kind: ExternalSecret
metadata:
  name: orders
spec:
  secretStoreRef: vault
  refreshInterval: 1h
  data:
    - secretKey: pass
      remoteRef:
        key: db
        property: password
YAML

kubectl wait --for=condition=Ready es/orders --timeout=120s
kubectl get es orders
[ "$(ready es orders reason)" = SecretSynced ] || fail "Ready reason is not SecretSynced"
[ "$(kubectl get secret orders -o jsonpath='{.data.pass}' | base64 -d)" = s3cret ] || fail "Secret orders does not hold the password"
[ "$(kubectl get secret orders -o jsonpath='{.metadata.ownerReferences[0].name}')" = orders ] || fail "Secret orders has no owner orders"

say "dataFrom copies every property"
kubectl apply -f - <<YAML
apiVersion: secrets.acme.io/v1
kind: ExternalSecret
metadata:
  name: all
spec:
  secretStoreRef: vault
  dataFrom:
    - key: db
YAML
kubectl wait --for=condition=Ready es/all --timeout=60s
[ "$(kubectl get secret all -o jsonpath='{.data.user}' | base64 -d)" = orders ] || fail "Secret all misses the user"

say "a missing property is not ready"
kubectl apply -f - <<YAML
apiVersion: secrets.acme.io/v1
kind: ExternalSecret
metadata:
  name: broken
spec:
  secretStoreRef: vault
  data:
    - secretKey: x
      remoteRef:
        key: db
        property: nope
YAML
broken_failed() { [ "$(ready es broken status)" = False ] && [ "$(ready es broken reason)" = SecretSyncedError ]; }
wait_for "broken Ready=False SecretSyncedError" 30 broken_failed

say "a missing store is not ready"
kubectl apply -f - <<YAML
apiVersion: secrets.acme.io/v1
kind: ExternalSecret
metadata:
  name: nostore
spec:
  secretStoreRef: absent
  dataFrom:
    - key: db
YAML
nostore() { [ "$(ready es nostore reason)" = StoreMissing ]; }
wait_for "nostore Ready reason StoreMissing" 30 nostore

say "deleting an owned ExternalSecret deletes its Secret"
kubectl delete es orders --timeout=60s
gone() { ! kubectl get secret orders >/dev/null 2>&1; }
wait_for "Secret orders to be garbage collected" 60 gone

say "the operator logs hold no panic"
if kubectl -n "$NAMESPACE" logs "deploy/$NAME" | grep -E -q 'panic:|runtime error:|FATAL'; then
  fail "operator logs contain panic or fatal error"
fi
say "verify complete"
