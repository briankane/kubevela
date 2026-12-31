#!/usr/bin/env bash
# KEP-2.39: the TriggerDefinitions and ActionDefinitions KubeVela installs, run on a k3d cluster with
# authentication on. The chart installs them, actions act on their Application, polled and watched
# sources fire, and admission refuses what they do not take.
#
# Usage: definitions-e2e.sh up|run|down
#   CHART   path to charts/vela-core of a kubevela checkout at the commit under test (required for up)
#   IMAGE   vela-core image built from that checkout, repo:tag (required for up)
#   WORKFLOWRUN_CRD  where the WorkflowRun CRD comes from (vela-core ships none; vela-workflow does)
# Needs k3d, kubectl, helm, jq, python3. The host serves three things the cluster reaches as
# host.k3d.internal: a Helm index and a fake Prometheus on REPO_PORT, and a POST recorder on HOOK_PORT.
set -euo pipefail
CLUSTER=${CLUSTER:-kt-builtins}
REPO_PORT=${REPO_PORT:-18093}
HOOK_PORT=${HOOK_PORT:-18094}
HOST=host.k3d.internal
WORKFLOWRUN_CRD=${WORKFLOWRUN_CRD:-https://raw.githubusercontent.com/kubevela/workflow/main/charts/vela-workflow/crds/core.oam.dev_workflowruns.yaml}
WORK=${WORK:-$(mktemp -d)}
REPO=$WORK/repo
HOOKS=$WORK/hooks
export KUBECONFIG=${KUBECONFIG_FILE:-$HOME/.config/k3d/kubeconfig-$CLUSTER.yaml}
FAILED=0
APP=

pass() { printf 'ok   %s\n' "$*"; }
fail() { printf 'FAIL %s\n' "$*"; FAILED=1; diag; }
# diag prints what the Application in APP says of its triggers, and vela-core's lines naming it.
diag() { [ -n "$APP" ] || return 0
  printf '     triggers: %s\n' "$(kubectl -n shop get applications.core.oam.dev "$APP" -o jsonpath='{.status.triggers}' 2>&1)"
  kubectl -n vela-system logs deploy/kubevela-vela-core --tail=2000 2>&1 | grep -F "$APP" | tail -5 | sed 's/^/     log: /'; }
# within <seconds> <what> <command...> polls the command until it succeeds.
within() { local end=$((SECONDS + $1)) what=$2; shift 2
  until "$@" >/dev/null 2>&1; do [ $SECONDS -ge $end ] && { fail "$what"; return 0; }; sleep 1; done; pass "$what"; }

app() { kubectl -n shop get applications.core.oam.dev "$1" -o jsonpath="$2"; }
published() { [ "$(app "$1" '{.metadata.annotations.app\.oam\.dev/publishVersion}')" = "$2" ]; }
paused() { [ -n "$(app "$1" '{.metadata.labels.controller\.core\.oam\.dev/pause}')" ]; }
running() { [ "$(app "$1" '{.status.status}')" = running ]; }
observed() { [ "$(app "$1" "{.status.triggers[0].observed.$2}")" = "$3" ]; }
waits() { local w; w=$(app "$1" '{.status.triggers[0].message}')
  if [ -z "$2" ]; then [ -z "$w" ]; else grep -qF -- "$2" <<<"$w"; fi; }
outcm() { [ "$(kubectl -n shop get cm "$1-out" -o jsonpath='{.data.v}')" = "$2" ]; }
counted() { [ "$(kubectl -n vela-system get "$1" --no-headers 2>/dev/null | wc -l | tr -d ' ')" = "$2" ]; }
# refused <what> <message>: the manifest on stdin must be refused with message.
refused() { local out; out=$(kubectl apply -f - 2>&1 || true)
  if grep -qF -- "$2" <<<"$out"; then pass "refused: $1"; else fail "not refused ($1): $out"; fi; }

# index <version...> writes the Helm index the registry "charts" serves.
index() { mkdir -p "$REPO"; { echo "apiVersion: v1"; echo "entries:"; echo "  redis:"
  for v in "$@"; do echo "    - {name: redis, version: $v, urls: [redis-$v.tgz]}"; done; } >"$REPO/index.yaml"; }
# prom <value> sets what the fake Prometheus answers to every instant query.
prom() { mkdir -p "$REPO/api/v1"
  printf '{"status":"success","data":{"resultType":"vector","result":[{"metric":{},"value":[1,"%s"]}]}}' "$1" >"$REPO/api/v1/query"; }
serve_repo() { (cd "$REPO" && exec python3 -m http.server "$REPO_PORT" --bind 127.0.0.1 >/dev/null 2>&1) & echo $!; }
# serve_hooks records each POST's body and Authorization header in $HOOKS/<path>. Its output goes
# to a file, so $(serve_hooks) returns at once.
serve_hooks() { mkdir -p "$HOOKS"; rm -f "$HOOKS"/*
  python3 - "$HOOKS" "$HOOK_PORT" >"$WORK/hooks.log" 2>&1 <<'PY' &
import http.server, sys, os
d, port = sys.argv[1], int(sys.argv[2])
class H(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        body = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with open(os.path.join(d, self.path.strip("/") or "root"), "ab") as f:
            f.write(body + b"\n" + (self.headers.get("Authorization") or "").encode() + b"\n")
        self.send_response(200); self.end_headers()
    def log_message(self, *a): pass
http.server.HTTPServer(("127.0.0.1", port), H).serve_forever()
PY
  echo $!; }
hooked() { grep -qF -- "$2" "$HOOKS/$1" 2>/dev/null; }
stamp() { kubectl -n shop get deploy "$1" -o jsonpath='{.spec.template.metadata.annotations.kubectl\.kubernetes\.io/restartedAt}'; }
restarted() { [ -n "$(stamp "$1")" ]; }
pods() { [ "$(kubectl -n shop get pods -l app.oam.dev/component="$1" --no-headers 2>/dev/null | grep -c Running)" -ge 1 ]; }

up() {
  : "${CHART:?set CHART to charts/vela-core of the kubevela checkout under test}" "${IMAGE:?set IMAGE to repo:tag}"
  k3d cluster list "$CLUSTER" >/dev/null 2>&1 || k3d cluster create "$CLUSTER" --no-lb --k3s-arg '--disable=traefik@server:0' \
    --kubeconfig-update-default=false --kubeconfig-switch-context=false --wait >/dev/null
  mkdir -p "$(dirname "$KUBECONFIG")"; k3d kubeconfig get "$CLUSTER" >"$KUBECONFIG"
  k3d image import -c "$CLUSTER" "$IMAGE" >/dev/null
  helm upgrade --install kubevela "$CHART" -n vela-system --create-namespace --wait --timeout 8m \
    --set image.repository="${IMAGE%:*}" --set image.tag="${IMAGE##*:}" --set image.pullPolicy=IfNotPresent \
    --set multicluster.enabled=true --set multicluster.metrics.enabled=true \
    --set authentication.enabled=true --set authentication.withUser=true \
    --set featureGates.enableApplicationTriggers=true --set featureGates.enableCelExpressions=true >/dev/null
  pass "vela-core up with authentication and triggers"
}

actions() {
  within 60 "the chart installed 13 ActionDefinitions" counted actiondefinitions 13
  within 60 "the chart installed 19 TriggerDefinitions" counted triggerdefinitions 19
  kubectl create ns shop 2>/dev/null || true
  # Applications run as their author; k3d's system:admin is admin only through system:masters,
  # which an Application's identity does not carry.
  kubectl -n shop create rolebinding admin-edit --clusterrole=edit --user=system:admin 2>/dev/null || true
  for a in bump tagged freeze; do kubectl -n shop create cm "release-$a" 2>/dev/null || true; done
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: bump, namespace: shop, annotations: {app.oam.dev/publishVersion: "41"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: bump-out}, data: {a: b}}]}}
  triggers:
    - name: on-release
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release-bump}}
      debounce: 1s
      action: {type: update-revision}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: tagged, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: tagged-out}, data: {a: b}}]}}
  triggers:
    - name: on-release
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release-tagged}}
      debounce: 1s
      action: {type: update-revision, properties: {version: "$(context.data.data.v)"}}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: freeze, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: freeze-out}, data: {a: b}}]}}
  triggers:
    - name: on-release
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release-freeze}}
      debounce: 1s
      action: {type: pause-reconciliation}
YAML
  for a in bump tagged freeze; do within 120 "$a is running" running "$a"; done
  sleep 3
  kubectl -n shop patch cm release-bump --type merge -p '{"data":{"v":"1"}}' >/dev/null
  kubectl -n shop patch cm release-tagged --type merge -p '{"data":{"v":"v7"}}' >/dev/null
  kubectl -n shop patch cm release-freeze --type merge -p '{"data":{"v":"1"}}' >/dev/null
  within 60 "update-revision bumps an integer publishVersion" published bump 42
  within 60 "update-revision sets the version read from the event" published tagged v7
  within 60 "pause-reconciliation pauses the Application" paused freeze

  refused "restart-step with no step" "restart-step needs a step" <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: bad1, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: config, type: k8s-objects, properties: {objects: []}}]
  triggers:
    - name: on-release
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release-bad1}}
      action: {type: restart-step}
YAML
  refused "terminate takes no step" "field not allowed" <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: bad2, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: config, type: k8s-objects, properties: {objects: []}}]
  triggers:
    - name: on-release
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release-bad2}}
      action: {type: terminate, properties: {step: deploy}}
YAML
  refused "a step the workflow lacks" 'the workflow has no step "nope"' <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: bad3, namespace: shop}
spec:
  components: [{name: config, type: k8s-objects, properties: {objects: []}}]
  workflow: {steps: [{name: deploy, type: deploy, properties: {policies: []}}]}
  triggers:
    - name: on-release
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: ConfigMap, name: release-bad3}}
      action: {type: resume, properties: {step: nope}}
YAML
}

polls() {
  index 1.0.0 1.2.0 2.0.0
  prom 0.01
  local srv; srv=$(serve_repo); trap "kill $srv 2>/dev/null" RETURN
  # The registry "charts", granted to shop, in vela-system's addon registry list.
  local regs; regs=$(kubectl -n vela-system get cm vela-addon-registry -o jsonpath='{.data.registries}' 2>/dev/null || true)
  regs=$(jq -c --arg u "http://$HOST:$REPO_PORT" '. + {charts: {name: "charts", helm: {url: $u}, namespaces: ["shop"]}}' <<<"${regs:-{\}}")
  kubectl -n vela-system create cm vela-addon-registry --from-literal=registries="$regs" --dry-run=client -o yaml | kubectl apply -f - >/dev/null

  APP=chart
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: chart, namespace: shop, annotations: {app.oam.dev/publishVersion: "1", app.oam.dev/cel-expressions: "true"}}
spec:
  components:
    - name: config
      type: k8s-objects
      properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: chart-out}, data: {v: "$(triggers.watched.version)"}}]}
  triggers:
    - name: watched
      source: {type: helm-repository, properties: {registry: charts, chart: redis, version: "^1", interval: 1m}}
      action: {type: update-revision, properties: {version: "$(context.data.version)"}}
YAML
  within 120 "helm-repository records the highest version in range without firing" observed chart version 1.2.0
  within 60 "a component reads the version the trigger found" outcm chart 1.2.0
  published chart 1 && pass "the first poll does not fire" || fail "the first poll fired"
  index 1.0.0 1.2.0 1.3.0 2.0.0
  within 150 "a new chart version in range fires update-revision with it" published chart 1.3.0
  within 90 "the component follows the new version" outcm chart 1.3.0

  APP=cfg
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: db, namespace: shop}
spec: {properties: {password: one}}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: cfg, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: cfg-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: config, properties: {name: db}}
      action: {type: update-revision}
YAML
  within 120 "cfg is running" running cfg
  sleep 3
  kubectl -n shop patch configs.config.oam.dev db --type merge -p '{"spec":{"properties":{"password":"two"}}}' >/dev/null
  within 60 "a change to a Config's spec fires" published cfg 2
  within 30 "config records the generation" observed cfg generation 2
  app cfg '{.status.triggers[0].observed}' | grep -q two && fail "a Config's properties reached status" || pass "a Config's properties never reach status"

  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: addon-watch, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: addon-watch-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: addon, properties: {registry: charts, addon: redis, interval: 1m}}
      action: {type: restart-workflow}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: crate-watch, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: crate-watch-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: crate, properties: {registry: charts, crate: redis, version: "^1", interval: 1m}}
      action: {type: restart-workflow}
YAML
  within 120 "addon records the highest release" observed addon-watch version 2.0.0
  within 120 "crate records the highest version in range" observed crate-watch version 1.3.0

  # metric: the Prometheus is a Config in vela-system, which the Application's user must be allowed to get.
  APP=errors
  kubectl -n vela-system create role prom-config --verb=get --resource=configs.config.oam.dev --resource-name=prom >/dev/null 2>&1 || true
  kubectl -n vela-system create rolebinding prom-config --role=prom-config --user=system:admin >/dev/null 2>&1 || true
  kubectl apply -f - >/dev/null <<YAML
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: prom, namespace: vela-system}
spec: {properties: {url: "http://$HOST:$REPO_PORT"}}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: errors, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: c, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: errors-out}, data: {v: "1"}}]}}]
  triggers:
    - name: watched
      source: {type: metric, properties: {config: prom, query: "rate(errors[5m])", above: 0.05, interval: 1m}}
      filter: 'context.data.state == "firing"'
      action: {type: update-revision}
YAML
  within 120 "metric records ok below the threshold" observed errors state ok
  prom 0.2
  within 150 "crossing the threshold fires" published errors 2
  prom 0.01
  within 150 "metric records ok again" observed errors state ok
  published errors 2 && pass "going back under is filtered out" || fail "going back under fired"

  APP=
  refused "a read outside the schema" "records chart, registry, version" <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: bad4, namespace: shop, annotations: {app.oam.dev/publishVersion: "1", app.oam.dev/cel-expressions: "true"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: bad4-out}, data: {v: "$(triggers.watched.commit)"}}]}}
  triggers:
    - name: watched
      source: {type: helm-repository, properties: {registry: charts, chart: redis}}
      action: {type: restart-workflow}
YAML
  refused "a poll more often than a minute" "below the minimum" <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: bad5, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: config, type: k8s-objects, properties: {objects: []}}]
  triggers:
    - name: watched
      source: {type: helm-repository, properties: {registry: charts, chart: redis, interval: 10s}}
      action: {type: restart-workflow}
YAML
  refused "a source with no TriggerDefinition" "no TriggerDefinition ftp" <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: bad6, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: config, type: k8s-objects, properties: {objects: []}}]
  triggers:
    - name: watched
      source: {type: ftp, properties: {}}
      action: {type: restart-workflow}
YAML
}

applications() {
  # app-event: web follows api's deploys.
  APP=web
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: api, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: c, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: api-out}, data: {v: "1"}}]}}]
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: web, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: web-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: app-event, properties: {name: api, events: [deployed]}}
      action: {type: update-revision}
YAML
  within 120 "api is running" running api
  within 120 "web is running" running web
  sleep 3
  kubectl -n shop annotate applications.core.oam.dev api app.oam.dev/publishVersion=2 --overwrite >/dev/null
  within 120 "a new revision of api running fires web" published web 2
  within 30 "app-event records api's revision" observed web revision api-v2
  observed web event deployed && pass "app-event records the event" || fail "app-event's event"

  # component-event and app-event on health: flaky's component is ready while /tmp/ready exists.
  APP=comp-watch
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: flaky, namespace: shop}
spec:
  components:
    - name: server
      type: webservice
      properties:
        image: busybox:1.36
        cmd: [sh, -c, "touch /tmp/ready; sleep 36000"]
        readinessProbe: {exec: {command: [cat, /tmp/ready]}, periodSeconds: 2, failureThreshold: 1}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: comp-watch, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: comp-watch-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: component-event, properties: {name: flaky, component: server, events: [unhealthy, healthy]}}
      action: {type: update-revision}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: health-watch, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: health-watch-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: app-event, properties: {name: flaky, events: [unhealthy, healthy]}}
      action: {type: update-revision}
YAML
  within 240 "flaky is running" running flaky
  within 120 "comp-watch is running" running comp-watch
  within 120 "health-watch is running" running health-watch
  sleep 3
  local pod; pod=$(kubectl -n shop get pod -l app.oam.dev/component=server -o jsonpath='{.items[0].metadata.name}')
  kubectl -n shop exec "$pod" -- rm /tmp/ready
  within 420 "a component turning unhealthy fires component-event" published comp-watch 2
  within 30 "component-event records the component" observed comp-watch 'components[0].component' server
  observed comp-watch 'components[0].event' unhealthy && pass "component-event records unhealthy" || fail "component-event's event"
  within 420 "the Application turning unhealthy fires app-event" published health-watch 2
  observed health-watch event unhealthy && pass "app-event records unhealthy" || fail "app-event's event"
  kubectl -n shop exec "$pod" -- touch /tmp/ready
  within 420 "the component recovering fires component-event again" published comp-watch 3
  observed comp-watch 'components[0].event' healthy && pass "component-event records healthy" || fail "component-event's recovery"
  within 420 "the Application recovering fires app-event again" published health-watch 3
  observed health-watch event healthy && pass "app-event records healthy" || fail "app-event's recovery"
}

objects() {
  # secret: data changes fire, the values never reach status.
  APP=rotate
  kubectl -n shop create secret generic token --from-literal=t=one >/dev/null 2>&1 || true
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: rotate, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: rotate-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: secret, properties: {name: token}}
      action: {type: update-revision}
YAML
  within 120 "rotate is running" running rotate
  sleep 3
  kubectl -n shop label secret token team=a >/dev/null
  sleep 15
  published rotate 1 && pass "a label on the Secret does not fire" || fail "a label fired"
  kubectl -n shop patch secret token --type merge -p '{"stringData":{"t":"two"}}' >/dev/null
  within 60 "a change to the Secret's data fires" published rotate 2
  app rotate '{.status.triggers[0].observed}' | grep -qE 'one|two|b25l|dHdv' && fail "a Secret value reached status" || pass "a Secret's values never reach status"

  # job: a kind beyond the defaults, allowed from vela-system, and vela-core given RBAC on it.
  APP=migrate
  local job; job=$(cat <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: migrate, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: migrate-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: job, properties: {name: migrate}}
      action: {type: update-revision}
YAML
)
  refused "a Job by default" "may watch" <<<"$job"
  kinds Job
  JOB=$job within 60 "a Job is allowed once vela-system allows it" apply_job
  within 120 "migrate is running" running migrate
  within 90 "a watch vela-core may not list is the trigger's message" waits migrate forbidden
  kubectl create clusterrole trigger-jobs --verb=get,list,watch --resource=jobs.batch >/dev/null 2>&1 || true
  kubectl create clusterrolebinding trigger-jobs --clusterrole=trigger-jobs --serviceaccount=vela-system:kubevela-vela-core >/dev/null 2>&1 || true
  within 120 "the message clears once vela-core may list Jobs" waits migrate ''
  kubectl -n shop create job migrate --image=busybox:1.36 -- true >/dev/null
  within 180 "a Job finishing fires" published migrate 2
  within 30 "job records the result" observed migrate result Succeeded
}

apply_job() { kubectl apply -f - <<<"$JOB"; }

# kinds <set> writes the trigger kinds Config: Job adds batch/v1 Job; all adds WorkflowRun, Pod and
# DefinitionRevision as well.
kinds() {
  local extra="      - {apiVersion: batch/v1, kind: Job}"
  [ "$1" = all ] && extra="$extra
      - {apiVersion: core.oam.dev/v1alpha1, kind: WorkflowRun}
      - {apiVersion: v1, kind: Pod}
      - {apiVersion: core.oam.dev/v1beta1, kind: DefinitionRevision}"
  kubectl apply -f - >/dev/null <<YAML
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: trigger-kinds, namespace: vela-system}
spec:
  templateRef: {name: vela-core-trigger-kinds}
  properties:
    kinds:
      - {apiVersion: v1, kind: Secret}
      - {apiVersion: v1, kind: ConfigMap}
      - {apiVersion: config.oam.dev/v1alpha1, kind: Config}
      - {apiVersion: core.oam.dev/v1beta1, kind: Application}
$extra
YAML
}

more() {
  local srv; srv=$(serve_hooks); trap "kill $srv 2>/dev/null" RETURN

  # configmap firing restart-component; the stamp outlives the next apply.
  APP=roll
  kubectl -n shop create cm roll-cfg --from-literal=level=info >/dev/null 2>&1 || true
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: roll, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: web, type: webservice, properties: {image: "busybox:1.36", cmd: [sleep, "86400"]}}]
  triggers:
    - name: on-config
      source: {type: configmap, properties: {name: roll-cfg}}
      debounce: 1s
      action: {type: restart-component, properties: {component: web}}
YAML
  within 180 "the web component runs" pods web
  restarted web && fail "restarted before any change" || pass "not restarted before the ConfigMap changes"
  kubectl -n shop patch cm roll-cfg --type merge -p '{"data":{"level":"debug"}}' >/dev/null
  within 90 "a ConfigMap data change restarts the component" restarted web
  within 30 "configmap records a digest" bash -c "[ \$(kubectl -n shop get applications.core.oam.dev roll -o jsonpath='{.status.triggers[0].observed.digest}' | wc -c) -ge 64 ]"
  local s1; s1=$(stamp web)
  kubectl -n shop label cm roll-cfg x=y --overwrite >/dev/null; sleep 15
  [ -n "$s1" ] && [ "$(stamp web)" = "$s1" ] && pass "a label change does not restart" || fail "a label change restarted: '$s1' '$(stamp web)'"
  kubectl -n shop annotate applications.core.oam.dev roll app.oam.dev/publishVersion=2 --overwrite >/dev/null
  within 120 "roll runs revision 2" bash -c "[ \$(kubectl -n shop get applications.core.oam.dev roll -o jsonpath='{.status.latestRevision.name}') = roll-v2 ]"
  sleep 10
  [ -n "$s1" ] && [ "$(stamp web)" = "$s1" ] && pass "the stamp outlives the next apply" || fail "the next apply changed the stamp: '$s1' '$(stamp web)'"

  # notify-webhook and notify-slack through Configs in shop, one sensitive.
  APP=told
  kubectl -n shop create role notify-configs --verb=get --resource=configs.config.oam.dev >/dev/null 2>&1 || true
  kubectl -n shop create rolebinding notify-configs --role=notify-configs --user=system:admin >/dev/null 2>&1 || true
  kubectl -n shop create secret generic hook-properties \
    --from-literal=properties="{\"url\":\"http://$HOST:$HOOK_PORT/hook\",\"headers\":{\"Authorization\":\"Bearer e2e\"}}" >/dev/null 2>&1 || true
  kubectl -n shop create cm told-cfg --from-literal=v=1 >/dev/null 2>&1 || true
  kubectl apply -f - >/dev/null <<YAML
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: hook, namespace: shop}
spec: {propertiesFrom: {secretRef: {name: hook-properties}}}
---
apiVersion: config.oam.dev/v1alpha1
kind: Config
metadata: {name: team, namespace: shop}
spec: {properties: {url: "http://$HOST:$HOOK_PORT/slack"}}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: told, namespace: shop}
spec:
  components: [{name: c, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: told-out}, data: {v: "1"}}]}}]
  triggers:
    - name: hook
      source: {type: configmap, properties: {name: told-cfg}}
      debounce: 1s
      action: {type: notify-webhook, properties: {config: hook, body: {summary: "\$(context.output.name) changed"}}}
    - name: slack
      source: {type: configmap, properties: {name: told-cfg}}
      debounce: 1s
      action: {type: notify-slack, properties: {config: team, text: "told-cfg is \$(context.output.digest)"}}
YAML
  within 90 "told is running" running told
  kubectl -n shop patch cm told-cfg --type merge -p '{"data":{"v":"2"}}' >/dev/null
  within 90 "notify-webhook posts its body" hooked hook '"summary":"told-cfg changed"'
  within 30 "notify-webhook sends the sensitive Config's header" hooked hook 'Bearer e2e'
  within 30 "notify-slack posts its text" hooked slack '"text":"told-cfg is '
  kubectl -n shop get applications.core.oam.dev told -o yaml | grep -qF "$HOOK_PORT" && fail "the URL is in the Application" || pass "the URL is nowhere in the Application"

  # workflowrun-event. The CRD comes from vela-workflow; this script writes the status a workflow
  # controller would, through executing first: an informer that has not yet listed sees a state,
  # not a move into it.
  APP=nightly
  kubectl apply --server-side -f "$WORKFLOWRUN_CRD" >/dev/null
  kubectl wait --for condition=established crd/workflowruns.core.oam.dev --timeout=60s >/dev/null
  kinds all
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: nightly, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: nightly-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: workflowrun-event, properties: {name: nightly, events: [succeeded, failed]}}
      action: {type: update-revision}
YAML
  within 120 "nightly is running" running nightly
  within 90 "nightly's trigger is ready" waits nightly ''
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1alpha1
kind: WorkflowRun
metadata: {name: nightly, namespace: shop}
spec:
  workflowSpec:
    steps:
      - name: write
        type: apply-object
        properties: {value: {apiVersion: v1, kind: ConfigMap, metadata: {name: nightly-done, namespace: shop}, data: {ok: "1"}}}
YAML
  kubectl -n shop patch workflowruns.core.oam.dev nightly --subresource=status --type merge \
    -p '{"status":{"mode":{"steps":"StepByStep","subSteps":"DAG"},"status":"executing","suspend":false,"terminated":false,"finished":false}}' >/dev/null
  sleep 10
  kubectl -n shop patch workflowruns.core.oam.dev nightly --subresource=status --type merge \
    -p '{"status":{"status":"succeeded","finished":true}}' >/dev/null
  within 180 "a WorkflowRun succeeding fires" published nightly 2
  within 30 "workflowrun-event records the event" observed nightly event succeeded

  # run-workflowrun: a ConfigMap change starts a run of the Workflow backup, as the Application's
  # user, who may make WorkflowRuns.
  APP=kick
  kubectl -n shop create role workflowruns --verb=get,create,patch,update --resource=workflowruns.core.oam.dev >/dev/null 2>&1 || true
  kubectl -n shop create rolebinding workflowruns --role=workflowruns --user=system:admin >/dev/null 2>&1 || true
  kubectl -n shop create cm kick-cfg --from-literal=v=1 >/dev/null 2>&1 || true
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1alpha1
kind: Workflow
metadata: {name: backup, namespace: shop}
steps: [{name: hold, type: suspend}]
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: kick, namespace: shop, annotations: {app.oam.dev/publishVersion: "1", app.oam.dev/cel-expressions: "true"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: kick-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: configmap, properties: {name: kick-cfg}}
      action: {type: run-workflowrun, properties: {workflow: backup, context: {by: "$(context.data.metadata.name)"}}}
YAML
  within 120 "kick is running" running kick
  within 90 "kick's trigger is ready" waits kick ''
  kubectl -n shop patch cm kick-cfg --type merge -p '{"data":{"v":"2"}}' >/dev/null
  within 90 "a ConfigMap change starts a WorkflowRun" bash -c "kubectl -n shop get workflowruns.core.oam.dev -l trigger.oam.dev/application=kick -o jsonpath='{.items[0].spec.workflowRef}' | grep -qx backup"
  [ "$(kubectl -n shop get workflowruns.core.oam.dev -l trigger.oam.dev/application=kick -o jsonpath='{.items[0].spec.context.by}')" = kick-cfg ] \
    && pass "the run's context reads the event" || fail "the run's context"

  # pod-restarts: a component that exits at once reaches two restarts. vela-core lists Pods.
  APP=crashy
  kubectl create clusterrole trigger-pods --verb=get,list,watch --resource=pods >/dev/null 2>&1 || true
  kubectl create clusterrolebinding trigger-pods --clusterrole=trigger-pods --serviceaccount=vela-system:kubevela-vela-core >/dev/null 2>&1 || true
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: crashy, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: crash, type: webservice, properties: {image: "busybox:1.36", cmd: [sh, -c, "exit 1"]}}]
  triggers:
    - name: crashing
      source: {type: pod-restarts, properties: {component: crash, restarts: 2}}
      action: {type: update-revision}
YAML
  within 240 "a container reaching two restarts fires" published crashy 2
  observed crashy restarts 2 && pass "pod-restarts records the restarts" || fail "pod-restarts' observed"
  kubectl -n shop delete applications.core.oam.dev crashy --wait=false >/dev/null

  # definition-update: a new ComponentDefinition it names gets its first revision.
  APP=defs
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: defs, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: defs-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: definition-update, properties: {definitions: [e2e-marker]}}
      action: {type: update-revision}
YAML
  within 120 "defs is running" running defs
  within 90 "defs's trigger is ready" waits defs ''
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: ComponentDefinition
metadata: {name: e2e-marker, namespace: vela-system}
spec:
  workload: {definition: {apiVersion: v1, kind: ConfigMap}}
  schematic: {cue: {template: "output: {apiVersion: \"v1\", kind: \"ConfigMap\", data: v: parameter.v}\nparameter: v: *\"a\" | string\n"}}
YAML
  within 90 "a named definition's new revision fires" published defs 2
  observed defs name e2e-marker && pass "definition-update records the definition" || fail "definition-update's observed"
  kubectl -n shop get applications.core.oam.dev defs -o yaml | grep -qF 'parameter.v' && fail "the revision reached the Application" || pass "the definition's template is nowhere in the Application"

  # cluster-event and cluster-health, on a cluster Secret that never answers.
  APP=fleet
  kubectl apply -f - >/dev/null <<'YAML'
apiVersion: v1
kind: Secret
metadata:
  name: fake-eu
  namespace: vela-system
  labels: {cluster.core.oam.dev/cluster-credential-type: ServiceAccountToken, region: eu}
type: Opaque
stringData: {endpoint: "https://10.255.255.1:6443", token: e2e-cluster-token}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: fleet, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: fleet-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: cluster-event, properties: {matchingLabels: {region: eu}, events: [joined, left, labels-changed]}}
      action: {type: update-revision}
---
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: health, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components:
    - {name: config, type: k8s-objects, properties: {objects: [{apiVersion: v1, kind: ConfigMap, metadata: {name: health-out}, data: {v: x}}]}}
  triggers:
    - name: watched
      source: {type: cluster-health, properties: {clusters: [fake-eu], for: 1m, interval: 1m}}
      action: {type: update-revision}
YAML
  within 120 "fleet is running" running fleet
  kubectl -n vela-system label secret fake-eu region=us --overwrite >/dev/null
  within 90 "a cluster leaving the selector fires" published fleet 2
  within 30 "cluster-event records the cluster" observed fleet name fake-eu
  observed fleet selected false && pass "cluster-event says it is no longer selected" || fail "cluster-event's selected"
  kubectl -n shop get applications.core.oam.dev fleet -o yaml | grep -qF e2e-cluster-token && fail "the cluster Secret reached the Application" || pass "the cluster Secret is nowhere in the Application"
  refused "a resource-watcher of vela-system" "own namespace only" <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: fleet2, namespace: shop, annotations: {app.oam.dev/publishVersion: "1"}}
spec:
  components: [{name: config, type: k8s-objects, properties: {objects: []}}]
  triggers:
    - name: watched
      source: {type: resource-watcher, properties: {apiVersion: v1, kind: Secret, namespace: vela-system}}
      action: {type: update-revision}
YAML
  APP=health
  within 240 "an unreachable cluster past its grace period fires" published health 2
  within 30 "cluster-health records the cluster" bash -c "kubectl -n shop get applications.core.oam.dev health -o jsonpath='{.status.triggers[0].observed.unhealthy}' | grep -q fake-eu"
}

run() { actions; polls; applications; objects; more
  echo "$( [ $FAILED = 0 ] && echo passed || echo FAILED )"; return $FAILED; }

case ${1:-} in
  up) up ;;
  run) run ;;
  down) k3d cluster delete "$CLUSTER" >/dev/null && echo deleted ;;
  *) sed -n 2,11p "$0"; exit 2 ;;
esac
