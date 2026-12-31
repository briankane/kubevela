#!/usr/bin/env bash
# Runs KEP-2.9 from a folder to an install, an upgrade and a rollback, and checks each refusal on the way.
#   KUBECONFIG=<an empty test cluster> VELA=<vela> ./run.sh
# The hub needs applicationTemplates.enabled, tenancy.enabled and tenancy.accessMode=enforce in the vela-core chart.
set -euo pipefail
cd "$(dirname "$0")"
vela=${VELA:-vela} work=$(mktemp -d) failed=0
trap 'rm -rf "$work"' EXIT
export NO_COLOR=1

run() { printf '\n$ %s\n' "$*" | sed "s#$vela#vela#g; s#$work/##g"; "$@" 2>&1 | sed "s#$work/##g"; }
# refused <exit code, or - for any> <words the refusal holds> <command...>
refused() {
  local code=$1 words=$2 got=0 out; shift 2
  printf '\n$ %s\n' "$*" | sed "s#$vela#vela#g; s#$work/##g"
  out=$("$@" 2>&1) || got=$?
  printf '%s\n(exit %s)\n' "$out" "$got" | sed "s#$work/##g"
  if [ "$got" = 0 ] || { [ "$code" != - ] && [ "$got" != "$code" ]; } || ! grep -qF -- "$words" <<<"$out"; then
    echo "NOT AS THE KEP SAYS: wanted exit $code and: $words"; failed=$((failed + 1))
  fi
}
same() { if [ "$2" = "$3" ]; then echo "$1: $3"; else echo "NOT AS THE KEP SAYS: $1: wanted $2, got $3"; failed=$((failed + 1)); fi; }
until_ok() { for _ in $(seq 1 60); do "$@" >/dev/null 2>&1 && return 0; sleep 2; done; echo "timed out: $*" >&2; return 1; }
app() { kubectl -n payments-api get applications.core.oam.dev sessions -o jsonpath="$1"; }

# dev is a developer in both projects, by impersonation, and has nothing on the hub itself.
kubectl config view --raw --minify --flatten -o json | jq '.users[0].user.as = "dev"' >"$work/dev"
chmod 600 "$work/dev"
as_dev() { env KUBECONFIG="$work/dev" "$@"; }
dev=(env "KUBECONFIG=$work/dev")

echo "== The hub"
kubectl apply -f platform.yaml
until_ok kubectl get ns vela-tenant-payments vela-tenant-risk
kubectl apply -f projects.yaml
until_ok kubectl get ns payments-api risk-scoring
until_ok kubectl -n vela-system get definitionrevision cache-server-v1.4.0

echo; echo "== The folder"
cp -R cache "$work/cache"
run "$vela" template lint "$work/cache"
run "$vela" template test "$work/cache" --verbose

echo; echo "== Publishing"
sed 's/">=1.2 <2"/">=2"/' cache/metadata.yaml >"$work/cache/metadata.yaml"
refused 1 "needs component cache-server >=2, and 1.4.0 is here" "$vela" template publish "$work/cache" --timeout 10s
cp cache/metadata.yaml "$work/cache/metadata.yaml"
run "$vela" template publish "$work/cache"
kubectl -n vela-system get applicationtemplates,applicationtemplaterevisions
printf '// changed\n' >>"$work/cache/template.cue"
refused 1 "version 1.0.0 of cache is published with other content" "$vela" template publish "$work/cache"
cp cache/template.cue "$work/cache/template.cue"
refused - "a published version never changes: publish a new one" kubectl -n vela-system patch applicationtemplaterevision cache-v1.0.0 --type merge -p '{"spec":{"version":"9.9.9"}}'
kubectl -n vela-system get applicationtemplaterevision cache-v1.0.0 -o json |
  jq 'del(.metadata.uid,.metadata.resourceVersion,.metadata.creationTimestamp) | .metadata.name="cache-v9.9.9"' >"$work/by-hand.json"
refused - "only KubeVela writes a template's versions" kubectl create -f "$work/by-hand.json"

echo; echo "== Installing, as a developer"
until_ok as_dev kubectl -n payments-api get templates.vela.oam.dev vela-system.cache
run "${dev[@]}" "$vela" template list --project payments-api
run "${dev[@]}" kubectl -n risk-scoring get templates.vela.oam.dev
refused 1 "there is no template cache that namespace risk-scoring may install" "${dev[@]}" "$vela" template install cache -n risk-scoring --version 1.0.0 --no-input
cat >"$work/risk.yaml" <<'YAML'
apiVersion: core.oam.dev/v1beta1
kind: Application
metadata: {name: sessions, namespace: risk-scoring}
spec: {template: {name: cache, version: 1.0.0}}
YAML
refused - "project risk/scoring may not use template cache" "${dev[@]}" kubectl create -f "$work/risk.yaml"
refused 2 "memory" "${dev[@]}" "$vela" template install cache -n payments-api --name sessions --set memory=3Gi --no-input
run "${dev[@]}" "$vela" template install cache -n payments-api --name sessions --set memory=128Mi --wait --timeout 3m --no-input
kubectl -n payments-api get applications.core.oam.dev sessions -o yaml | grep -v 'resourceVersion\|uid:\|deployTimestamp' >"$work/installed.yaml"
echo; echo "What is stored:"; app '{.spec}' | jq .
echo "What its revision records:"; kubectl -n payments-api get applicationrevision sessions-v1 -o jsonpath='{.spec.application.spec}' | jq .
app '{.status.template}' | jq .
same "the mark for older controllers" application-templates "$(app '{.metadata.annotations.app\.oam\.dev/controller-version-require}')"
refused - "are the template's, in an Application made from one" "${dev[@]}" kubectl -n payments-api patch applications.core.oam.dev sessions --type merge -p '{"spec":{"components":[{"name":"x","type":"cache-server"}]}}'

echo; echo "== An edit that is not published"
category() { kubectl get clusterrole vela:templates:vela-system.cache -o jsonpath='{.metadata.labels.access\.oam\.dev/template-category}'; }
kubectl -n vela-system patch applicationtemplate cache --type merge -p '{"spec":{"category":"web"}}'
until_ok kubectl -n vela-system wait applicationtemplate cache --for=condition=Published=False --timeout=1s
sleep 3
same "the category that grants it" database "$(category)"
same "what the project may install" template.vela.oam.dev/vela-system.cache "$(as_dev kubectl -n payments-api get templates.vela.oam.dev -o name)"
kubectl -n vela-system patch applicationtemplate cache --type merge -p '{"spec":{"category":"database"}}'

echo; echo "== A new version"
sed 's/^version: .*/version: 1.1.0/' cache/metadata.yaml >"$work/cache/metadata.yaml"
cat >"$work/cache/parameter.cue" <<'CUE'
parameter: {
	// +usage=Memory for the cache
	// +ui:label=Memory
	memory: *"64Mi" | "128Mi" | "256Mi"
	// +usage=How many connections it takes at once
	// +ui:label=Most Connections
	connections: *1000 | int & >0 & <=10000
}
CUE
cat >"$work/cache/template.cue" <<'CUE'
output: components: [{
	name: context.install.name
	type: "cache-server"
	properties: {memory: parameter.memory, maxClients: parameter.connections}
}]
CUE
run "$vela" template publish "$work/cache"
same "the install stays where it is" 1.0.0 "$(app '{.spec.template.version}')"
run "${dev[@]}" "$vela" template installs --project payments-api --outdated
run "${dev[@]}" "$vela" template upgrade sessions -n payments-api --set connections=2000 --dry-run --no-input
run "${dev[@]}" "$vela" template upgrade sessions -n payments-api --set connections=2000 --wait --timeout 3m --no-input
same "what runs" "--maxclients 2000" "$(kubectl -n payments-api get deploy sessions -o json | jq -r '.spec.template.spec.containers[0].args[0:2]|join(" ")')"
refused - "cache-v1.1.0 is in use by payments-api/sessions: move them to another version first" kubectl -n vela-system delete applicationtemplaterevision cache-v1.1.0

echo; echo "== Back to 1.0.0"
run "${dev[@]}" "$vela" template upgrade sessions -n payments-api --version 1.0.0 --set connections=null --wait --timeout 3m --no-input
same "what runs" "--maxclients 1000" "$(kubectl -n payments-api get deploy sessions -o json | jq -r '.spec.template.spec.containers[0].args[0:2]|join(" ")')"

echo; echo "== A grant that is withdrawn"
kubectl patch tenant payments --type merge -p '{"spec":{"grants":[]}}'
until_ok sh -c "KUBECONFIG='$work/dev' kubectl -n payments-api get templates.vela.oam.dev -o name | grep -q . && exit 1 || exit 0"
kubectl -n payments-api delete deploy sessions
# Wakes the controller, which otherwise looks again every --application-re-sync-period.
kubectl -n payments-api annotate applications.core.oam.dev sessions example.com/look-again=now --overwrite
until_ok kubectl -n payments-api get deploy sessions
echo "what it made still comes back"
refused 1 "there is no template cache that namespace payments-api may install" "${dev[@]}" "$vela" template upgrade sessions -n payments-api --version 1.1.0 --no-input
refused - "project payments/api may not use template cache" "${dev[@]}" kubectl -n payments-api patch applications.core.oam.dev sessions --type merge -p '{"spec":{"parameters":{"memory":"256Mi"}}}'
kubectl patch tenant payments --type merge -p '{"spec":{"grants":["vela:templates:category:database"]}}'

echo; echo "== Removing it"
run "${dev[@]}" kubectl -n payments-api delete applications.core.oam.dev sessions
# The template goes first: while it is there, KubeVela writes the version it is at again.
kubectl -n vela-system delete applicationtemplate cache
kubectl -n vela-system delete applicationtemplaterevision cache-v1.0.0 cache-v1.1.0
sleep 3
same "versions left" "" "$(kubectl -n vela-system get applicationtemplaterevisions -o name)"
echo; if [ "$failed" = 0 ]; then echo "all as the KEP says"; else echo "$failed not as the KEP says"; exit 1; fi
