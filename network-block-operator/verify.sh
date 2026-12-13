#!/usr/bin/env bash
set -euo pipefail

START=$SECONDS
kubectl() { "$KUBECTL" --kubeconfig "$KUBECONFIG_FILE" "$@"; }
say() { printf '[%ss] %s\n' "$((SECONDS - START))" "$*"; }
fail() { say "FAIL: $*"; exit 1; }
ready() { kubectl get nb "$1" -o jsonpath="{.status.conditions[?(@.type==\"Ready\")].$2}"; }
has_policy() { kubectl -n "$1" get networkpolicy "$2" -o name >/dev/null 2>&1; }

wait_for() {
  local what=$1 timeout=$2
  shift 2
  for _ in $(seq "$timeout"); do
    "$@" && return 0
    sleep 1
  done
  fail "$what did not hold within ${timeout}s"
}

policy_gone() { ! has_policy "$1" "$2"; }

reaches() { kubectl -n "$1" exec probe -- curl -s -o /dev/null -m 5 http://1.1.1.1 >/dev/null 2>&1; }

wait_reaches() { for _ in $(seq 6); do reaches "$1" && return 0; done; return 1; }

start_probe() {
  kubectl -n "$1" run probe --restart=Never --image=curlimages/curl:8.11.1 -- sleep 3600
  kubectl -n "$1" wait --for=condition=Ready pod/probe --timeout=120s
}

say "namespace blocked-ns gets the label blocked=yes"
kubectl create namespace blocked-ns
kubectl label namespace blocked-ns blocked=yes

say "NetworkBlock egress to 1.1.1.1/32 for namespaces labelled blocked=yes"
kubectl apply -f - <<YAML
apiVersion: net.acme.io/v1
kind: NetworkBlock
metadata:
  name: no-one-one
spec:
  direction: egress
  namespaces:
    blocked: "yes"
  block:
    - cidr: 1.1.1.1/32
YAML
kubectl wait --for=condition=Ready nb/no-one-one --timeout=60s
kubectl get nb no-one-one

say "the policy exists in blocked-ns and not in default"
wait_for "the policy in blocked-ns" 30 has_policy blocked-ns no-one-one
has_policy default no-one-one && fail "default has a policy"
[ "$(kubectl get nb no-one-one -o jsonpath='{.status.policies}')" = 1 ] || fail "status.policies is not 1"
[ "$(kubectl get nb no-one-one -o jsonpath='{.status.ranges}')" = 1 ] || fail "status.ranges is not 1"
[ "$(kubectl -n blocked-ns get networkpolicy no-one-one -o jsonpath='{.spec.egress[0].to[1].ipBlock.except[0]}')" = 1.1.1.1/32 ] || fail "the policy does not except 1.1.1.1/32"
[ "$(kubectl -n blocked-ns get networkpolicy no-one-one -o jsonpath='{.metadata.ownerReferences[0].kind}')" = NetworkBlock ] || fail "the policy has no NetworkBlock owner"

enforced=unknown
start_probe default
start_probe blocked-ns
sleep 5
say "does the CNI enforce NetworkPolicy? a pod in default reaches 1.1.1.1"
if wait_reaches default; then
  say "a pod in blocked-ns must not reach 1.1.1.1"
  enforced=no
  for _ in $(seq 6); do
    reaches blocked-ns || { enforced=yes; break; }
  done
else
  say "no internet from a pod in default: the enforcement check is skipped"
  enforced=skipped
fi
say "ENFORCEMENT: $enforced"

say "providers: a cloudflare block"
kubectl apply -f - <<YAML
apiVersion: net.acme.io/v1
kind: NetworkBlock
metadata:
  name: no-cloudflare
spec:
  direction: ingress
  namespaces:
    blocked: "yes"
  block:
    - provider: cloudflare
YAML
providers=available
for _ in $(seq 60); do
  reason="$(ready no-cloudflare reason)"
  [ "$reason" = Ready ] && break
  sleep 1
done
if [ "$reason" = Ready ]; then
  ranges="$(kubectl get nb no-cloudflare -o jsonpath='{.status.ranges}')"
  [ "$ranges" -ge 10 ] || fail "cloudflare gave $ranges ranges"
  wait_for "the cloudflare policy" 30 has_policy blocked-ns no-cloudflare
  say "cloudflare gave $ranges ranges"
elif [ "$reason" = ProviderUnavailable ]; then
  providers=unavailable
else
  fail "no-cloudflare is not Ready: reason $reason"
fi
say "PROVIDERS: $providers"
kubectl delete nb no-cloudflare
wait_for "the cloudflare policy to go" 30 policy_gone blocked-ns no-cloudflare

say "removing the label prunes the policy"
kubectl label namespace blocked-ns blocked-
wait_for "the policy in blocked-ns to go" 30 policy_gone blocked-ns no-one-one
if [ "$enforced" = yes ]; then
  wait_reaches blocked-ns || fail "blocked-ns still cannot reach 1.1.1.1 after the policy is gone"
  say "blocked-ns reaches 1.1.1.1 again"
fi

say "a new labelled namespace gets the policy without waiting for the refresh"
kubectl create namespace blocked-new
kubectl label namespace blocked-new blocked=yes
wait_for "the policy in blocked-new" 30 has_policy blocked-new no-one-one
say "the policy appeared in blocked-new"

kubectl get nb
kubectl get networkpolicy -A
say "verify complete, enforcement $enforced, providers $providers"
