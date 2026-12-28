#!/bin/sh
set -eu
export GOWORK=off
root=$(pwd)
modules="postgres-operator network-block-operator external-secrets-operator team-operator virtual-machine-operator"
cmd=$1
shift
selected=""
for f in "$@"; do
  top=${f%%/*}
  case " $modules " in
    *" $top "*) selected="$selected $top" ;;
    *) selected="$modules"; break ;;
  esac
done
[ -n "$selected" ] || selected=$modules
for m in $(printf '%s\n' $selected | sort -u); do
  echo "== $m"
  (cd "$root/$m" && sh -c "$cmd")
done
