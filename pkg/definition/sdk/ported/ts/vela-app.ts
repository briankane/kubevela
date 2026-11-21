// vela-app, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "source",
	name: "vela-app",
	imports: ["vela/kube"],
	prelude: String.raw`#ApplicationKind: {
	apiVersion: "core.oam.dev/v1beta1"
	kind:       "Application"
}

// An Application by name and namespace, as kube.#Get takes it.
#Application: {
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}

// The cluster an Application's service entry is placed in, the hub reporting none.
#ClusterOf: {
	#service: _
	out: [if (*#service.cluster | "") != "" {*#service.cluster | ""}, "local"][0]
}

// A source reporting live status: kept for a minute, and never served stale.
let LiveStatus = definition.#Source & {
	storage: {storageTTL: "1m", onStaleFailure: "fail"}
}
`,
	spec: all(cue("LiveStatus"), {
		description: "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
		schema: cue(String.raw`{
	name:      string
	namespace: string
	phase:     string
	healthy:   bool
	revision?: string
	workflow?: {
		mode:       string
		phase:      string
		suspend:    bool
		terminated: bool
		finished:   bool
		message:    string
	}
	components: [...string]
	clusters: [...string]
	services: [string]: {
		healthy: bool
		clusters: [string]: {
			healthy:   bool
			message:   string
			namespace: string
		}
	}
}`),
		params: decl({
			"name": t.string().describe("Name of the Application to read"),
			"namespace": t.string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
		}),
		run: {
			_ns: cue("*params.namespace.value | context.namespace"),
			_app: cue(String.raw`kube.#Get & {
	$params: resource: #Application & {#name: params.name.value, #namespace: _ns}
}`),
			_status: cue("*_app.$returns.status | {}"),
			_services: cue("*_status.services | []"),
			_placed: cue(String.raw`[for s in _services {
	name: s.name
	cluster: (#ClusterOf & {#service: s}).out
	healthy:   s.healthy
	message:   *s.message | ""
	namespace: *s.namespace | ""
}]`),
			_names: cue("[for n in {for p in _placed {\"\\(p.name)\": p.name}} {n}]"),
			_clusters: cue("[for c in {for p in _placed {\"\\(p.cluster)\": p.cluster}} {c}]"),
			output: cue(String.raw`{
	name:      params.name.value
	namespace: _ns
	phase:     *_status.status | "unknown"
	healthy: len(_services) > 0 && len([for s in _services if !s.healthy {s}]) == 0
	if _status.latestRevision != _|_ {
		revision: _status.latestRevision.name
	}
	if _status.workflow != _|_ {
		workflow: {
			mode:       *_status.workflow.mode | ""
			phase:      *_status.workflow.status | "unknown"
			suspend:    *_status.workflow.suspend | false
			terminated: *_status.workflow.terminated | false
			finished:   *_status.workflow.finished | false
			message:    *_status.workflow.message | ""
		}
	}
	components: _names
	clusters:   _clusters
	services: {
		for n in _names {
			"\(n)": {
				healthy: len([for p in _placed if p.name == n if !p.healthy {p}]) == 0
				clusters: {
					for p in _placed if p.name == n {
						"\(p.cluster)": {
							healthy:   p.healthy
							message:   p.message
							namespace: p.namespace
						}
					}
				}
			}
		}
	}
}`),
		},
	}),
}));
