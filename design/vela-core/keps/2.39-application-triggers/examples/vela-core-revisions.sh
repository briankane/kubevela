#!/usr/bin/env bash
# Triggers are not part of a revision: suspending, resuming or adding a trigger cuts
# no ApplicationRevision and does not restart the workflow; a rollback keeps the
# current triggers. Runs on the kt-e2e cluster that vela-core-e2e.sh up stands up.
#
# Usage: revisions.sh            needs vela-core-e2e.sh up and the kt-e2e/vela-core:triggers image
set -euo pipefail
export KUBECONFIG="$HOME/.config/k3d/kubeconfig-kt-e2e.yaml"
NS=rev-proof
VELA=${VELA:?set VELA to a vela binary built from the branch}
k() { kubectl "$@"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }
pass() { printf 'ok   %s\n' "$*"; }
app() { k -n $NS get applications.core.oam.dev web -o jsonpath="$1"; }
revs() { k -n $NS get applicationrevisions -l app.oam.dev/name=web -o name | wc -l | tr -d ' '; }
wait_running() {
  for _ in $(seq 1 60); do [ "$(app '{.status.status}')" = running ] && return; sleep 2; done
  fail "web is $(app '{.status.status}')"
}
write() { # $1 configmap value, $2 suspend for nightly, $3 extra trigger yaml
  k apply -f - >/dev/null <<EOF
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: web, namespace: $NS, annotations: {app.oam.dev/publishVersion: "$4"}}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: web}, data: {v: "$1"}}]}}]
  triggers:
    - name: nightly
      source: {type: cronjob, properties: {schedule: "0 3 * * *"}}
      suspend: $2
      action: {type: restart-workflow}
$3
EOF
}
k wait --for=delete ns/$NS --timeout=120s >/dev/null 2>&1 || true
k create ns $NS --dry-run=client -o yaml | k apply -f - >/dev/null
k -n $NS delete applications.core.oam.dev web --ignore-not-found --wait=true >/dev/null

write one false "" v1; wait_running
r0=$(revs); s0=$(app '{.status.workflow.startTime}'); g0=$(app '{.metadata.generation}')
[ "$r0" = 1 ] || fail "expected one revision, got $r0"

write one true "" v1; sleep 8; wait_running
[ "$(app '{.metadata.generation}')" != "$g0" ] || fail "the suspend did not reach the spec"
[ "$(app '{.status.triggers[0].suspended}')" = true ] || fail "status does not show nightly suspended: $(app '{.status.triggers}')"
[ "$(revs)" = "$r0" ] || fail "suspend cut a revision: $(revs)"
[ "$(app '{.status.workflow.startTime}')" = "$s0" ] || fail "suspend restarted the workflow"
[ "$(app '{.status.latestRevision.name}')" = web-v1 ] || fail "latest revision moved: $(app '{.status.latestRevision.name}')"
pass "suspending a trigger cuts no revision and does not restart the workflow"

extra='    - name: hourly
      source: {type: cronjob, properties: {schedule: "0 * * * *"}}
      action: {type: restart-workflow}'
write one true "$extra" v1; sleep 8; wait_running
[ "$(app '{.status.triggers[*].name}')" = "nightly hourly" ] || fail "the added trigger is not running: $(app '{.status.triggers[*].name}')"
[ "$(revs)" = "$r0" ] && [ "$(app '{.status.workflow.startTime}')" = "$s0" ] || fail "adding a trigger cut a revision or restarted"
pass "adding a trigger on a pinned Application runs it, with no revision and no restart"

write two true "$extra" v2; sleep 4; wait_running
[ "$(revs)" = 2 ] || fail "a component change did not cut a revision: $(revs)"
[ "$(k -n $NS get cm web -o jsonpath='{.data.v}')" = two ] || fail "v2 not applied"
pass "a component change still cuts a revision (web-v2)"

# v3 changes the ConfigMap and suspends its workflow before finishing, and drops hourly; a rollback then goes back to
# v2, the last revision that succeeded, and keeps today's triggers (nightly only, suspended), not v2's.
k apply -f - >/dev/null <<EOF
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: web, namespace: $NS, annotations: {app.oam.dev/publishVersion: v3}}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: web}, data: {v: three}}]}}]
  workflow:
    steps:
      - {name: apply, type: apply-component, properties: {component: cm}}
      - {name: hold, type: suspend}
  triggers:
    - name: nightly
      source: {type: cronjob, properties: {schedule: "0 3 * * *"}}
      suspend: true
      action: {type: restart-workflow}
EOF
for _ in $(seq 1 60); do [ "$(app '{.status.status}')" = workflowSuspending ] && break; sleep 2; done
[ "$(app '{.status.status}')" = workflowSuspending ] || fail "v3 did not suspend: $(app '{.status.status}')"
"$VELA" workflow rollback web -n $NS >/dev/null
sleep 6; wait_running
[ "$(k -n $NS get cm web -o jsonpath='{.data.v}')" = two ] || fail "the rollback did not put v2 back"
[ "$(app '{.spec.triggers[*].name}')" = nightly ] || fail "the rollback changed the triggers: $(app '{.spec.triggers[*].name}')"
[ "$(app '{.spec.triggers[0].suspend}')" = true ] || fail "the rollback unsuspended nightly"
pass "vela workflow rollback puts v2 back and keeps the current triggers, not v2's"

"$VELA" up web -n $NS --revision web-v1 --publish-version v4 >/dev/null
sleep 6; wait_running
[ "$(k -n $NS get cm web -o jsonpath='{.data.v}')" = one ] || fail "vela up --revision did not put v1 back"
[ "$(app '{.spec.triggers[*].name}')" = nightly ] || fail "vela up --revision changed the triggers: $(app '{.spec.triggers[*].name}')"
[ "$(app '{.spec.triggers[0].suspend}')" = true ] || fail "vela up --revision unsuspended nightly, as v1 had it"
pass "vela up --revision puts v1 back and keeps the current triggers, not v1's"
k delete ns $NS --wait=false >/dev/null
