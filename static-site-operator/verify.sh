#!/usr/bin/env bash
set -euo pipefail

kubectl() { "$KUBECTL" --kubeconfig "$KUBECONFIG_FILE" "$@"; }
ready() { kubectl get site spoon -o jsonpath="{.status.conditions[?(@.type==\"Ready\")].$1}"; }
page() { kubectl run "fetch-$RANDOM" --rm -i --quiet --restart=Never --image=alpine:3 -- wget -qO- -T 10 http://spoon; }

assert_serves() {
  local html
  html="$(page)"
  grep -q "Spoon-Knife" <<<"$html" || { echo "$1: the page has no Spoon-Knife"; echo "$html" | head -20; exit 1; }
}

wait_until() {
  local what=$1 timeout=$2 want=$3 got
  for _ in $(seq "$timeout"); do
    got="$(ready reason)"
    [ "$got" = "$want" ] && return 0
    sleep 1
  done
  echo "$what: Ready reason is '$got', want '$want'"
  exit 1
}

kubectl apply -f - <<YAML
apiVersion: web.acme.io/v1
kind: StaticSite
metadata:
  name: spoon
  namespace: default
spec:
  repository: https://github.com/octocat/Spoon-Knife
  ref: main
  host: spoon.local
  replicas: 1
  build:
    image: alpine:3
    commands: []
    output: "."
YAML

kubectl wait --for=condition=Ready site/spoon --timeout=300s

reason="$(ready reason)"
[ "$reason" = Ready ] || { echo "Ready reason is '$reason'"; exit 1; }

url="$(kubectl get site spoon -o jsonpath='{.status.url}')"
[ "$url" = http://spoon.local ] || { echo "url is '$url'"; exit 1; }

revision="$(kubectl get site spoon -o jsonpath='{.status.revision}')"
[[ "$revision" =~ ^[0-9a-f]{12}$ ]] || { echo "revision is '$revision'"; exit 1; }

assert_serves "first build"
kubectl get site spoon

kubectl patch site spoon --type=merge -p '{"spec":{"ref":"no-such-branch"}}'
sleep 15
assert_serves "a ref that does not exist"
wait_until "a ref that does not exist" 60 RefUnresolved
[ "$(ready status)" = False ] || { echo "a missing ref left Ready at '$(ready status)'"; exit 1; }
[ "$(kubectl get site spoon -o jsonpath='{.status.revision}')" = "$revision" ] || { echo "a missing ref changed the revision"; exit 1; }

kubectl patch site spoon --type=merge -p '{"spec":{"ref":"0000000000000000000000000000000000000000"}}'
wait_until "a commit that does not exist" 420 Failed
assert_serves "a build that fails"
kubectl get pods -l app=spoon
kubectl get site spoon
