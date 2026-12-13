#!/usr/bin/env bash
set -euo pipefail

kubectl() { "$KUBECTL" --kubeconfig "$KUBECONFIG_FILE" "$@"; }

kubectl apply -f - <<YAML
apiVersion: db.acme.io/v1
kind: Postgres
metadata:
  name: orders
  namespace: default
spec:
  replicas: 1
YAML

kubectl wait --for=condition=Ready pg/orders --timeout=300s

reason="$(kubectl get pg orders -o jsonpath='{.status.conditions[?(@.type=="Ready")].reason}')"
[ "$reason" = Ready ] || { echo "Ready reason is '$reason'"; exit 1; }

endpoint="$(kubectl get pg orders -o jsonpath='{.status.endpoint}')"
[ "$endpoint" = orders.default.svc.cluster.local:5432 ] || { echo "endpoint is '$endpoint'"; exit 1; }

kubectl get pg orders
kubectl exec orders-0 -- pg_isready -U postgres
