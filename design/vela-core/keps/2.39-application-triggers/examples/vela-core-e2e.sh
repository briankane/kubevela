#!/usr/bin/env bash
# KEP-2.39, vela-core: Application spec.triggers on a real API server.
#
# Proves the kinds allowlist and its ConfigTemplate, one shared watch, a filter
# on changed data, history and Events, schedules, update-revision, workflow
# actions, registry polls with namespace grants, $(triggers...) on every
# surface, and trigger properties read from a source.
#
# Needs: k3d, kubectl, helm (3.8 or later, for helm push), curl, python3, docker.
# Usage: vela-core-e2e.sh [image|up|test|registries|down|all]
#   KUBEVELA  a checkout of kubevela feat/application-triggers (required for image and up)
#   CLUSTER   the k3d cluster (default kt-e2e)
set -euo pipefail

STEP=${1:-all}
HERE=$(cd "$(dirname "$0")" && pwd)
KUBEVELA=${KUBEVELA:-}
CLUSTER=${CLUSTER:-kt-e2e}
IMAGE=kt-e2e/vela-core:triggers
export KUBECONFIG="$HOME/.config/k3d/kubeconfig-$CLUSTER.yaml"
k() { kubectl "$@"; }
fail() { printf 'FAIL %s\n' "$*"; exit 1; }
pass() { printf 'ok   %s\n' "$*"; }
note() { printf 'note %s\n' "$*"; }

image() {
  [ -n "$KUBEVELA" ] || fail "set KUBEVELA to a kubevela checkout"
  # The repo's own Dockerfile cross-compiles cmd/core/main.go for the node's arch.
  docker build -t "$IMAGE" "$KUBEVELA" >/dev/null
  pass "built $IMAGE"
}

up() {
  [ -n "$KUBEVELA" ] || fail "set KUBEVELA to a kubevela checkout"
  if ! k3d cluster list "$CLUSTER" >/dev/null 2>&1; then
    k3d cluster create "$CLUSTER" --no-lb --k3s-arg '--disable=traefik@server:0' \
      --kubeconfig-update-default=false --kubeconfig-switch-context=false --wait >/dev/null
  fi
  k3d kubeconfig get "$CLUSTER" >"$KUBECONFIG"
  k3d image import -c "$CLUSTER" "$IMAGE" >/dev/null 2>&1
  helm upgrade --install kubevela "$KUBEVELA/charts/vela-core" -n vela-system --create-namespace --wait --timeout 10m \
    --set image.repository=kt-e2e/vela-core --set image.tag=triggers --set image.pullPolicy=IfNotPresent \
    --set multicluster.enabled=false \
    --set featureGates.enableApplicationTriggers=true --set featureGates.enableCelExpressions=true >/dev/null
  for gate in EnableApplicationTriggers EnableCelExpressions; do
    k -n vela-system get deploy kubevela-vela-core -o jsonpath='{.spec.template.spec.containers[0].args}' | grep -q "$gate=true" \
      || fail "the chart did not turn $gate on"
  done
  k -n vela-system rollout status deploy/kubevela-vela-core --timeout=300s >/dev/null
  pass "vela-core up with EnableApplicationTriggers"
}

app() { k -n "$1" get applications.core.oam.dev "$2" -o jsonpath="$3"; }
workflow_start() { app "$1" "$2" '{.status.workflow.startTime}'; }
phase() { app "$1" "$2" '{.status.status}'; }
publish_version() { app "$1" "$2" '{.metadata.annotations.app\.oam\.dev/publishVersion}'; }
latest_revision() { app "$1" "$2" '{.status.latestRevision.name}'; }
wait_phase() {
  for _ in $(seq 1 60); do [ "$(phase "$1" "$2")" = "$3" ] && return 0; sleep 2; done
  fail "$1/$2 never reached $3 (at $(phase "$1" "$2"); triggers $(app "$1" "$2" '{.status.triggers}'))"
}
cm_app() { # cm_app <ns> <name>: an Application of one ConfigMap, with the trigger yaml on stdin indented under triggers
  local triggers; triggers=$(cat)
  k apply -f - <<EOF
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: $2, namespace: $1}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: $2}}]}}]
  triggers:
$triggers
EOF
}
kinds_config() { # kinds_config <ns> <kinds>
  k apply -f - >/dev/null <<EOF
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: trigger-kinds, namespace: $1}
spec:
  templateRef: {name: vela-core-trigger-kinds}
  properties: {kinds: $2}
EOF
}

test_allowlist() {
  local deploy_trigger='    - {name: on-deploy, source: {type: resource-watcher, properties: {apiVersion: apps/v1, kind: Deployment}}, action: {type: restart-workflow}}'
  local out
  if out=$(echo "$deploy_trigger" | cm_app shop refused 2>&1); then fail "a Deployment trigger was admitted"; fi
  echo "$out" | grep -qF 'may watch v1/Secret, v1/ConfigMap, config.oam.dev/v1alpha1/Config, core.oam.dev/v1beta1/Application only; Configs of the vela-core-trigger-kinds ConfigTemplate set them' \
    || fail "refusal did not name the default kinds: $out"
  pass "admission refuses a kind outside the default allowlist"
  kinds_config vela-system '[{apiVersion: v1, kind: Secret}, {apiVersion: v1, kind: ConfigMap}, {apiVersion: apps/v1, kind: Deployment}]'
  out=$(echo "$deploy_trigger" | cm_app billing on-deploy 2>&1) || fail "a Deployment trigger was refused once vela-system allows it: $out"
  kinds_config shop '[{apiVersion: v1, kind: Secret}, {apiVersion: v1, kind: ConfigMap}]'
  if out=$(echo "$deploy_trigger" | cm_app shop on-deploy 2>&1); then fail "shop narrowed its kinds but a Deployment trigger was admitted"; fi
  echo "$out" | grep -qF 'may watch v1/Secret, v1/ConfigMap only' || fail "shop's refusal did not name its kinds: $out"
  k -n billing delete applications.core.oam.dev on-deploy --wait=true >/dev/null
  k -n shop delete config trigger-kinds >/dev/null
  k -n vela-system delete config trigger-kinds >/dev/null
  pass "vela-system's Config allows Deployments; shop's own Config narrows its kinds back"
}

test_watch() {
  local since first restarted hist fired billing_before ns
  since=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  for ns in shop billing; do
    k apply -f - >/dev/null <<EOF
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: $ns, namespace: $ns}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: $ns-settings}, data: {a: b}}]}}]
  triggers:
    - name: restart-on-secret
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: Secret, name: db-creds, events: [update]}}
      filter: context.changed.data != _|_
      debounce: 2s
      action: {type: restart-workflow}
    - name: every-20s
      source: {type: cronjob, properties: {schedule: "@every 20s"}}
      suspend: true
      action: {type: restart-workflow}
EOF
  done
  wait_phase shop shop running
  [ "$(app shop shop '{.status.triggers[*].name}')" = "restart-on-secret every-20s" ] || fail "status.triggers: $(app shop shop '{.status.triggers}')"
  [ "$(app shop shop '{.status.triggers[1].suspended}')" = true ] || fail "suspended trigger not shown as suspended"
  pass "status.triggers lists both, the suspended one as suspended"

  [ "$(k -n vela-system logs deploy/kubevela-vela-core --since-time="$since" | grep -c 'watching /v1, Resource=secrets in cluster local' || true)" = 1 ] \
    || fail "want one shared Secret watch for two Applications"
  pass "two Applications share one Secret watch"

  first=$(workflow_start shop shop)
  k -n shop label secret db-creds touched=yes --overwrite >/dev/null
  sleep 8
  [ "$(workflow_start shop shop)" = "$first" ] || fail "a label-only change restarted the workflow"
  pass "a label change to the Secret does not restart (the filter reads changed data)"

  k -n shop patch secret db-creds --type merge -p '{"stringData":{"password":"rotated"}}' >/dev/null
  restarted=""
  for _ in $(seq 1 30); do
    restarted=$(workflow_start shop shop); [ -n "$restarted" ] && [ "$restarted" != "$first" ] && break; restarted=""; sleep 2
  done
  [ -n "$restarted" ] || fail "rotating the Secret did not restart the workflow"
  pass "rotating the Secret restarts the workflow ($first -> $restarted)"

  for _ in $(seq 1 15); do
    hist=$(app shop shop '{.status.triggers[?(@.name=="restart-on-secret")].history[0].result}'); [ "$hist" = Succeeded ] && break; sleep 2
  done
  [ "$hist" = Succeeded ] || fail "no Succeeded firing in history: '$hist'"
  k -n shop get events --field-selector involvedObject.kind=Application,involvedObject.name=shop,reason=TriggerFired \
    -o jsonpath='{.items[*].message}' | grep -q 'trigger restart-on-secret fired' || fail "no TriggerFired event"
  [ -z "$(app shop shop '{.metadata.annotations.app\.oam\.dev/restart-workflow}')" ] || fail "metadata was touched"
  billing_before=$(workflow_start billing billing)
  sleep 5
  [ "$(workflow_start billing billing)" = "$billing_before" ] || fail "billing restarted on shop's Secret"
  pass "history, a TriggerFired event, metadata untouched, only shop restarted"

  # Unsuspending edits spec.triggers, which is not part of the revision.
  rev_before=$(latest_revision billing billing)
  k -n billing patch applications.core.oam.dev billing --type json -p '[{"op":"replace","path":"/spec/triggers/1/suspend","value":false}]' >/dev/null
  fired=""
  for _ in $(seq 1 30); do fired=$(app billing billing '{.status.triggers[1].lastFired}'); [ -n "$fired" ] && break; sleep 2; done
  [ -n "$fired" ] || fail "the schedule never fired"
  [ -n "$(app billing billing '{.status.triggers[1].nextFire}')" ] || fail "no nextFire"
  pass "resuming the schedule fires it and shows the next run"
  [ "$(latest_revision billing billing)" = "$rev_before" ] || fail "unsuspending cut a revision: $(latest_revision billing billing)"
  pass "unsuspending made no revision ($rev_before)"

  k -n billing delete applications.core.oam.dev billing --wait=true >/dev/null
  k -n shop delete applications.core.oam.dev shop --wait=true >/dev/null
  for _ in $(seq 1 15); do
    k -n vela-system logs deploy/kubevela-vela-core --since-time="$since" | grep -q 'stopped watching /v1, Resource=secrets in cluster local' && {
      pass "deleting the Applications stops the watch"; return 0; }
    sleep 1
  done
  fail "the Secret watch outlived its Applications"
}

test_update_revision() {
  local out rev
  if out=$(echo '    - {name: new-revision, source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release}}, action: {type: update-revision}}' \
      | cm_app billing unpinned 2>&1); then fail "update-revision admitted without a publishVersion"; fi
  echo "$out" | grep -qF 'set app.oam.dev/publishVersion first' || fail "refusal unclear: $out"
  pass "update-revision is refused without a publishVersion"

  k -n billing create configmap release --from-literal=release=2026.12.18 --from-literal=note=a --dry-run=client -o yaml | k apply -f - >/dev/null
  k apply -f - >/dev/null <<'EOF'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: pinned, namespace: billing, annotations: {app.oam.dev/publishVersion: "2026.12.18"}}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: pinned}}]}}]
  triggers:
    - name: new-revision
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release, events: [update]}}
      debounce: 2s
      action: {type: update-revision, properties: {version: "$(context.data.data.release)"}}
EOF
  wait_phase billing pinned running
  rev=$(latest_revision billing pinned)
  k -n billing patch configmap release --type merge -p '{"data":{"note":"b"}}' >/dev/null
  sleep 8
  [ "$(publish_version billing pinned)" = 2026.12.18 ] && [ "$(latest_revision billing pinned)" = "$rev" ] \
    || fail "an unchanged release changed the publishVersion or the revision"
  pass "a change that leaves the release alone makes no revision"
  k -n billing patch configmap release --type merge -p '{"data":{"release":"2026.12.19"}}' >/dev/null
  for _ in $(seq 1 30); do
    [ "$(publish_version billing pinned)" = 2026.12.19 ] && [ "$(latest_revision billing pinned)" != "$rev" ] && break; sleep 2
  done
  [ "$(publish_version billing pinned)" = 2026.12.19 ] || fail "publishVersion not read from the ConfigMap"
  [ "$(latest_revision billing pinned)" != "$rev" ] || fail "no new revision"
  pass "a new release sets publishVersion and makes a revision"
  k -n billing delete applications.core.oam.dev pinned --wait=true >/dev/null
}

test_workflow_actions() {
  local out
  k -n billing create configmap approval --from-literal=approved=no --dry-run=client -o yaml | k apply -f - >/dev/null
  k apply -f - >/dev/null <<'EOF'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: gated, namespace: billing}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: gated}}]}}]
  workflow:
    steps:
      - {name: approve, type: suspend}
      - {name: deploy, type: apply-component, properties: {component: cm}}
  triggers:
    - name: approved
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: approval, events: [update]}}
      filter: context.data.data.approved == "yes"
      debounce: 1s
      action: {type: resume, properties: {step: approve}}
EOF
  wait_phase billing gated workflowSuspending
  k -n billing patch configmap approval --type merge -p '{"data":{"note":"not yet"}}' >/dev/null
  sleep 6
  [ "$(phase billing gated)" = workflowSuspending ] || fail "resumed before approval"
  k -n billing patch configmap approval --type merge -p '{"data":{"approved":"yes"}}' >/dev/null
  wait_phase billing gated running
  k -n billing get configmap gated >/dev/null || fail "the step after the gate did not run"
  pass "resume: the approval ConfigMap releases the suspend step"
  k -n billing delete applications.core.oam.dev gated --wait=true >/dev/null

  k apply -f - >/dev/null <<'EOF'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: no-waiting, namespace: billing}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: no-waiting}}]}}]
  workflow:
    steps: [{name: hold, type: suspend}]
  triggers:
    - name: never-wait
      source: {type: app-event, properties: {events: [workflow-suspended]}}
      action: {type: terminate}
EOF
  wait_phase billing no-waiting workflowTerminated
  pass "app-event: suspending fires terminate"
  if out=$(k -n billing patch applications.core.oam.dev no-waiting --type json \
      -p '[{"op":"replace","path":"/spec/triggers/0/source/properties/events","value":["suspended"]}]' 2>&1); then
    fail "an unknown event was admitted"
  fi
  echo "$out" | grep -q 'spec.triggers\[0\].source' || fail "refusal unclear: $out"
  pass "admission refuses an event app-event does not have"
  k -n billing delete applications.core.oam.dev no-waiting --wait=true >/dev/null

  undo() { # undo <publishVersion> <workflow yaml or empty>
    k apply -f - >/dev/null <<EOF
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: undo, namespace: billing, annotations: {app.oam.dev/publishVersion: "$1"}}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: undo}, data: {v: "$1"}}]}}]
$2
  triggers:
    - name: undo-on-hold
      source: {type: app-event, properties: {events: [workflow-suspended]}}
      action: {type: rollback}
EOF
  }
  undo 1 ""
  wait_phase billing undo running
  undo 2 '  workflow: {steps: [{name: hold, type: suspend}]}'
  for _ in $(seq 1 45); do
    [ "$(publish_version billing undo)" = 1 ] && [ "$(phase billing undo)" = running ] && break; sleep 2
  done
  [ "$(publish_version billing undo)" = 1 ] && [ "$(phase billing undo)" = running ] \
    || fail "no rollback: publishVersion $(publish_version billing undo), trigger $(app billing undo '{.status.triggers[0]}')"
  [ -z "$(app billing undo '{.spec.workflow}')" ] || fail "the spec still has revision 2's workflow"
  pass "rollback: revision 2 suspending takes the Application back to publishVersion 1, its spec with it"
  k -n billing delete applications.core.oam.dev undo --wait=true >/dev/null
}

chart_index() { # chart_index <version>...: the Helm repository offers redis at those versions
  local entries="" v
  for v in "$@"; do entries="$entries    - {name: redis, version: $v, urls: [redis-$v.tgz]}
"; done
  printf 'apiVersion: v1\nentries:\n  redis:\n%s' "$entries" |
    k -n kt-registries exec -i deploy/charts -- sh -c 'cat > /usr/share/nginx/html/index.yaml'
}
git_commit() { # git_commit <message>: an empty commit on main; prints its hash
  k -n kt-registries exec deploy/git -- sh -c "set -e; rm -rf /tmp/w; git clone -q /srv/config.git /tmp/w 2>/dev/null; cd /tmp/w;
    git -c user.name=e2e -c user.email=e2e@example.com commit -q --allow-empty -m '$1'; git push -q origin HEAD:main; git rev-parse HEAD" | tail -1
}
oci_push() { # oci_push <version>: chart api at that tag, through the port-forward on 15000
  local d; d=$(mktemp -d)
  mkdir -p "$d/api/templates"
  printf 'apiVersion: v2\nname: api\nversion: %s\n' "$1" >"$d/api/Chart.yaml"
  helm package -d "$d" "$d/api" >/dev/null && helm push "$d/api-$1.tgz" oci://localhost:15000 --plain-http >/dev/null 2>&1 \
    || fail "helm push api $1 failed"
  rm -rf "$d"
}
observed() { app "$1" "$2" "{.status.triggers[0].observed.$3}"; }
wait_observed() {
  for _ in $(seq 1 50); do [ "$(observed "$1" "$2" "$3")" = "$4" ] && return 0; sleep 3; done
  fail "$1/$2 observed.$3 is '$(observed "$1" "$2" "$3")', want '$4' (message: $(app "$1" "$2" '{.status.triggers[0].message}'))"
}
follow_app() { # follow_app <ns> <name> <source type> <properties>
  echo "    - {name: follow, source: {type: $3, properties: $4}, action: {type: restart-workflow}}" | cm_app "$1" "$2" >/dev/null
}

test_registries() {
  local since pf out d resolved commit chart_start image_start config_start
  since=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  k delete namespace kt-registries --ignore-not-found --wait=true >/dev/null
  k apply -f "$HERE/vela-core-registries.yaml" >/dev/null
  for d in charts oci git; do k -n kt-registries rollout status deploy/$d --timeout=180s >/dev/null; done
  # CoreDNS lags a new Service; a first poll on "no such host" fails.
  for d in charts oci git; do
    resolved=""
    for _ in $(seq 1 30); do
      k -n kt-registries exec deploy/charts -- nslookup "$d.kt-registries.svc.cluster.local" >/dev/null 2>&1 && { resolved=1; break; }
      sleep 2
    done
    [ -n "$resolved" ] || fail "$d.kt-registries.svc never resolved"
  done
  chart_index 1.0.0
  git_commit one >/dev/null
  k -n kt-registries port-forward svc/oci 15000:5000 >/dev/null 2>&1 &
  pf=$!
  # Expanded now: pf is local and gone by the time the EXIT trap runs.
  trap "kill $pf 2>/dev/null || true" EXIT
  for _ in $(seq 1 30); do curl -fsS -o /dev/null http://localhost:15000/v2/ 2>/dev/null && break; sleep 1; done
  oci_push 1.0.0

  # Granted to billing only. Helm and git in the addon list (merged with what is there);
  # the plain-HTTP OCI registry in the crate list, since an http:// registry is
  # plain-HTTP OCI only from there.
  k -n vela-system get configmap vela-addon-registry -o jsonpath='{.data.registries}' 2>/dev/null |
    python3 -c '
import json, sys
raw = sys.stdin.read().strip()
regs = json.loads(raw) if raw else {}
regs["charts"] = {"name": "charts", "helm": {"url": "http://charts.kt-registries.svc"}, "namespaces": ["billing"]}
regs["config"] = {"name": "config", "git": {"url": "git://git.kt-registries.svc/config"}, "namespaces": ["billing"]}
print(json.dumps(regs))' |
    k -n vela-system create configmap vela-addon-registry --from-file=registries=/dev/stdin --dry-run=client -o yaml |
    k apply --server-side --force-conflicts -f - >/dev/null
  printf '%s' '{"images": {"name": "images", "helm": {"url": "http://oci.kt-registries.svc:5000"}, "namespaces": ["billing"]}}' |
    k -n vela-system create configmap vela-crate-registry --from-file=registries=/dev/stdin --dry-run=client -o yaml |
    k apply --server-side --force-conflicts -f - >/dev/null

  follow_app billing chart-a helm-repository '{registry: charts, chart: redis, version: "^1", interval: 1m}'
  follow_app billing chart-b helm-repository '{registry: charts, chart: redis, version: "^1", interval: 1m}'
  follow_app billing image oci '{registry: images, repository: api, version: "^1", interval: 1m}'
  follow_app billing config git '{registry: config, ref: main, interval: 1m}'
  follow_app shop chart-shop helm-repository '{registry: charts, chart: redis, version: "^1", interval: 1m}'
  k -n billing create configmap rel-1.0.0 --from-literal=note=first --dry-run=client -o yaml | k apply -f - >/dev/null
  k -n billing create configmap rel-1.1.0 --from-literal=note=second --dry-run=client -o yaml | k apply -f - >/dev/null
  k -n billing create configmap which-chart --from-literal=chart=redis --dry-run=client -o yaml | k apply -f - >/dev/null
  k apply -f - >/dev/null <<'EOF'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: follow-tag, namespace: billing, annotations: {app.oam.dev/cel-expressions: "true"}}
spec:
  components:
    - name: cm
      type: k8s-objects
      properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: follow-tag}, data: {image: 'api:$(triggers["new-image"].tag)'}}]}
  triggers:
    - name: new-image
      source: {type: oci, properties: {registry: images, repository: api, version: "^1", interval: 1m}}
      action: {type: restart-workflow}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: follow-all, namespace: billing, annotations: {app.oam.dev/cel-expressions: "true"}}
spec:
  sources:
    - {name: rel, type: configmap-local, properties: {name: 'rel-$(triggers["new-image"].tag)'}}
  components:
    - name: by-policy
      type: k8s-objects
      properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: by-policy}, data: {v: unset}}]}
    - name: by-source
      type: k8s-objects
      properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: by-source}, data: {v: '$(source.rel.data.note)'}}]}
  policies:
    - name: env
      type: override
      properties:
        components:
          - name: by-policy
            properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: by-policy}, data: {v: '$(triggers["new-image"].tag)'}}]}
  workflow:
    steps:
      - {name: deploy, type: deploy, properties: {policies: [env]}}
      - name: by-step
        type: apply-object
        properties: {value: {apiVersion: v1, kind: ConfigMap, metadata: {name: by-step, namespace: billing}, data: {v: '$(triggers["new-image"].tag)'}}}
  triggers:
    - name: new-image
      source: {type: oci, properties: {registry: images, repository: api, version: "^1", interval: 1m}}
      action: {type: restart-workflow}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: chart-from-source, namespace: billing, annotations: {app.oam.dev/cel-expressions: "true"}}
spec:
  sources:
    - {name: which, type: configmap-local, properties: {name: which-chart}}
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: chart-from-source}}]}}]
  triggers:
    - name: follow
      source: {type: helm-repository, properties: {registry: charts, chart: '$(source.which.data.chart)', version: "^1", interval: 1m}}
      action: {type: restart-workflow}
EOF

  wait_observed billing chart-a version 1.0.0
  wait_observed billing image tag 1.0.0
  [ -n "$(observed billing config commit)" ] || fail "git recorded no commit"
  wait_observed billing chart-from-source version 1.0.0
  [ "$(observed billing chart-from-source chart)" = redis ] || fail "chart-from-source polled the wrong chart"
  pass "first polls record chart 1.0.0, tag 1.0.0 and the branch's commit without firing; a source named the chart"

  out=$(k apply -f - 2>&1 <<'EOF' || true
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: chart-loop, namespace: billing, annotations: {app.oam.dev/cel-expressions: "true"}}
spec:
  sources:
    - {name: which, type: configmap-local, properties: {name: 'chart-$(triggers.follow.version)'}}
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: chart-loop}}]}}]
  triggers:
    - name: follow
      source: {type: helm-repository, properties: {registry: charts, chart: '$(source.which.data.chart)'}}
      action: {type: restart-workflow}
EOF
)
  echo "$out" | grep -qF 'trigger follow reads a source that waits on it (follow -> follow), so neither would ever resolve' \
    || fail "a source reading its trigger back was admitted: $out"
  pass "admission refuses a source that reads the trigger back"

  [ "$(k -n vela-system logs deploy/kubevela-vela-core --since-time="$since" | grep -c 'polling helm-repository|billing|' || true)" = 1 ] \
    || fail "want one shared poll for chart-a, chart-b and chart-from-source"
  pass "three Applications following redis ^1 in billing share one poll"

  for _ in $(seq 1 30); do app shop chart-shop '{.status.triggers[0].message}' | grep -qF 'does not grant namespace "shop"' && break; sleep 3; done
  app shop chart-shop '{.status.triggers[0].message}' | grep -qF 'the last poll failed:' || fail "shop was not refused"
  [ -z "$(observed shop chart-shop version)" ] || fail "a namespace the registry does not grant saw the version"
  pass "a namespace the registry does not grant waits on the refusal and sees nothing"

  rendered() { k -n billing get configmap "$1" -o jsonpath="{.data.$2}" 2>/dev/null; }
  surfaces() { printf '%s %s %s' "$(rendered by-policy v)" "$(rendered by-source v)" "$(rendered by-step v)"; }
  for _ in $(seq 1 40); do [ "$(rendered follow-tag image)" = api:1.0.0 ] && break; sleep 3; done
  [ "$(rendered follow-tag image)" = api:1.0.0 ] || fail "follow-tag rendered '$(rendered follow-tag image)'"
  out=$(k apply -f - 2>&1 <<'EOF' || true
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: follow-typo, namespace: billing, annotations: {app.oam.dev/cel-expressions: "true"}}
spec:
  components: [{name: cm, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: follow-typo}, data: {v: '$(triggers.nope.tag)'}}]}}]
EOF
)
  echo "$out" | grep -qF 'the application has no trigger named "nope"' || fail "a read of a missing trigger was admitted: $out"
  for _ in $(seq 1 40); do [ "$(surfaces)" = "1.0.0 first 1.0.0" ] && break; sleep 3; done
  [ "$(surfaces)" = "1.0.0 first 1.0.0" ] || fail "policy/source/step rendered '$(surfaces)'"
  pass "a component, an override policy, a source and a step read the trigger; a missing trigger is refused"

  chart_start=$(workflow_start billing chart-a); image_start=$(workflow_start billing image); config_start=$(workflow_start billing config)
  chart_index 1.0.0 1.1.0 2.0.0
  oci_push 1.1.0
  commit=$(git_commit two)
  wait_observed billing chart-a version 1.1.0
  wait_observed billing image tag 1.1.0
  wait_observed billing config commit "$commit"
  wait_observed billing chart-from-source version 1.1.0
  sleep 3
  [ "$(workflow_start billing chart-a)" != "$chart_start" ] || fail "a new chart version did not restart"
  [ "$(workflow_start billing image)" != "$image_start" ] || fail "a new tag did not restart"
  [ "$(workflow_start billing config)" != "$config_start" ] || fail "a new commit did not restart"
  pass "a chart in range (1.1.0, not 2.0.0), a new tag and a new commit each fire"
  for _ in $(seq 1 40); do [ "$(rendered follow-tag image)" = api:1.1.0 ] && [ "$(surfaces)" = "1.1.0 second 1.1.0" ] && break; sleep 3; done
  [ "$(rendered follow-tag image)" = api:1.1.0 ] || fail "follow-tag rendered '$(rendered follow-tag image)'"
  [ "$(surfaces)" = "1.1.0 second 1.1.0" ] || fail "policy/source/step rendered '$(surfaces)'"
  pass "the new tag reaches the component, the policy, the source (now rel-1.1.0) and the step, specs untouched"

  for a in chart-a chart-b image config follow-tag follow-all chart-from-source; do k -n billing delete applications.core.oam.dev $a --wait=true >/dev/null; done
  k -n shop delete applications.core.oam.dev chart-shop --wait=true >/dev/null
}

test_all() {
  for ns in shop billing; do
    k create ns "$ns" --dry-run=client -o yaml | k apply -f - >/dev/null
    k -n "$ns" create secret generic db-creds --from-literal=password=start --dry-run=client -o yaml | k apply -f - >/dev/null
  done
  test_allowlist
  test_watch
  test_update_revision
  test_workflow_actions
  test_registries
  echo "all checks passed"
}

case "$STEP" in
  image) image ;;
  up) up ;;
  test) test_all ;;
  registries) test_registries ;;
  down) k3d cluster delete "$CLUSTER" >/dev/null && echo "deleted $CLUSTER" ;;
  all) image; up; test_all ;;
  *) echo "usage: $0 [image|up|test|registries|down|all]" >&2; exit 2 ;;
esac
