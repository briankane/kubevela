#!/usr/bin/env bash
# Measures kube-trigger with a worker per TriggerService (base) against the
# shared engine (engine): pods, memory, Secret watch streams, and what an edit
# to one TriggerService costs. Each team gets a Secret, an EventListener for
# record-event to write to, and a TriggerService watching its namespace. Each
# TriggerService has its own name: kube-trigger main looks for a worker by name
# in every namespace, so same-named ones in other namespaces get none.
#
# Usage: bench.sh <base|engine> [teams]     needs kt-bench/* images (build.sh)
#        bench.sh down                       delete the cluster
# Env:   BASE_SRC, SRC (as for build.sh). Each mode installs from its own
#        checkout: main reads Definitions, the engine branch ActionDefinitions.
set -euo pipefail

MODE=${1:?base, engine or down}
TEAMS=${2:-50}
CLUSTER=kt-bench
export KUBECONFIG="$HOME/.config/k3d/kubeconfig-$CLUSTER.yaml"
k() { kubectl "$@"; }
log() { printf '%s\n' "$*" >&2; }

if [ "$MODE" = down ]; then
  k3d cluster delete "$CLUSTER" >/dev/null && log "deleted $CLUSTER"
  exit 0
fi

if ! k3d cluster list "$CLUSTER" >/dev/null 2>&1; then
  k3d cluster create "$CLUSTER" --no-lb --k3s-arg '--disable=traefik@server:0' --wait >/dev/null
  k3d kubeconfig get "$CLUSTER" > "$KUBECONFIG"
fi
if [ "$MODE" = base ]; then FROM=${BASE_SRC:?checkout of kube-trigger main}; else FROM=${SRC:?checkout of the engine branch}; fi
k3d image import -c "$CLUSTER" kt-bench/manager:base kt-bench/worker:base kt-bench/manager:engine >/dev/null 2>&1

# Clean slate: no TriggerServices, no team namespaces, no manager.
k delete triggerservices.standard.oam.dev -A --all --wait=true >/dev/null 2>&1 || true
for n in $(k get ns -o name | grep '^namespace/team-' || true); do k delete "$n" --wait=false >/dev/null; done; while [ -n "$(k get ns -o name | grep '^namespace/team-' || true)" ]; do sleep 3; done
k -n vela-system delete deploy kube-trigger-manager --ignore-not-found --wait=true >/dev/null

k apply -f "$FROM/config/manager/ns.yaml" >/dev/null 2>&1 || k create ns vela-system >/dev/null 2>&1 || true
k apply --server-side -f "$FROM/config/crd" >/dev/null
k apply -f "$FROM/config/definition" >/dev/null
k apply -f "$FROM/config/manager/rbac.yaml" -f "$FROM/config/manager/trigger-role.yaml" >/dev/null
sed -e "s|oamdev/kube-trigger-manager:latest|kt-bench/manager:$MODE|" "$FROM/config/manager/deployment.yaml" | k apply -f - >/dev/null
k -n vela-system rollout status deploy/kube-trigger-manager --timeout=120s >/dev/null

worker=""
if [ "$MODE" = base ]; then
  worker='  worker: {properties: {image: kt-bench/worker:base}}'
fi
for i in $(seq 1 "$TEAMS"); do
  cat <<EOF
---
apiVersion: v1
kind: Namespace
metadata: {name: team-$i}
---
apiVersion: v1
kind: Secret
metadata: {name: db-creds, namespace: team-$i}
stringData: {password: start}
---
apiVersion: standard.oam.dev/v1alpha1
kind: EventListener
metadata: {name: db-creds, namespace: team-$i}
---
apiVersion: standard.oam.dev/v1alpha1
kind: TriggerService
metadata: {name: redeploy-$i, namespace: team-$i}
spec:
$worker
  triggers:
    - source:
        type: resource-watcher
        properties: {apiVersion: v1, kind: Secret, namespace: team-$i, events: [update]}
      action: {type: record-event}
EOF
done | k apply -f - >/dev/null

if [ "$MODE" = base ]; then
  log "waiting for $TEAMS workers"
  for _ in $(seq 1 120); do
    ready=$(k get deploy -A -l trigger.oam.dev/name -o jsonpath='{range .items[*]}{.status.readyReplicas}{"\n"}{end}' | grep -c '^1$' || true)
    [ "$ready" -ge "$TEAMS" ] && break
    sleep 5
  done
fi
sleep 45 # let watches settle and metrics-server take a sample

pods=$(k get pods -A --no-headers 2>/dev/null | grep -c '^team-' || true)
mem=$(k top pods -A --no-headers 2>/dev/null | awk '$1 ~ /^team-/ || $2 ~ /^kube-trigger-manager/ {gsub("Mi","",$4); s+=$4} END {print s+0}')
watches=$(k get --raw /metrics | awk '/^apiserver_longrunning_requests\{/ && /resource="secrets"/ && /verb="WATCH"/ {s+=$NF} END {print s+0}')

# An update to one team's Secret must reach its EventListener, and only its.
k -n team-7 patch secret db-creds --type merge -p '{"stringData":{"password":"rotated"}}' >/dev/null
fired=no
for _ in $(seq 1 30); do
  if [ -n "$(k -n team-7 get eventlisteners.standard.oam.dev db-creds -o jsonpath='{.events[*].type}')" ]; then fired=yes; break; fi
  sleep 2
done
stray=$(k -n team-8 get eventlisteners.standard.oam.dev db-creds -o jsonpath='{.events[*].type}')

# What an edit to one TriggerService costs: a worker restart, or nothing.
before=$(k get pods -A --no-headers | grep -c '^team-3 ' || true)
k -n team-3 patch triggerservices.standard.oam.dev redeploy-3 --type json \
  -p '[{"op":"add","path":"/spec/triggers/0/filter","value":"context.event.type == \"update\""}]' >/dev/null
sleep 10
restarted=$(k -n team-3 get pods --no-headers 2>/dev/null | awk '$5 ~ /s$/' | wc -l | tr -d ' ')

printf 'mode=%s teams=%s pods=%s memory_mib=%s secret_watches=%s fired=%s stray=%s team3_pods_young=%s\n' \
  "$MODE" "$TEAMS" "$pods" "$mem" "$watches" "$fired" "${stray:-none}" "$restarted"
[ "$fired" = yes ] && [ -z "$stray" ]
