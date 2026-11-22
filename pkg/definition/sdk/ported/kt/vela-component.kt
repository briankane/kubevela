// vela-component, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

/** velaComponent publishes vela-component. */
fun velaComponent(): String = define(
	kind = "source",
	name = "vela-component",
	imports = listOf("strings", "vela/kube"),
	helpers = obj(
		"#ApplicationKind" to obj(
			"apiVersion" to "core.oam.dev/v1beta1",
			"kind" to "Application",
		),
		// An Application by name and namespace, as kube.#Get takes it.
		"#Application" to cue("""{
	#ApplicationKind
	#name:      string
	#namespace: string
	metadata: {
		name:      #name
		namespace: #namespace
	}
}"""),
		// The cluster an Application's service entry is placed in, the hub reporting none.
		"#ClusterOf" to obj(
			"#service" to cue("_"),
			"out" to cue("[if (*#service.cluster | \"\") != \"\" {*#service.cluster | \"\"}, \"local\"][0]"),
		),
		// A source reporting live status: kept for a minute, and never served stale.
		Let("LiveStatus") to all(cue("definition.#Source"), obj(
			"storage" to obj(
				"storageTTL" to "1m",
				"onStaleFailure" to "fail",
			),
		)),
	),
	spec = all(cue("LiveStatus"), obj(
		"description" to "The status of one placement of one component of a KubeVela Application - health, message, details and traits keyed by type, the first of each type where a component carries more than one. Status only; never its spec.",
		"schema" to obj(
			"name" to cue("string"),
			"healthy" to cue("bool"),
			"workloadHealthy" to cue("bool"),
			"message" to cue("string"),
			"details" to cue("""{
	[string]: string
}"""),
			"cluster" to cue("string"),
			"namespace" to cue("string"),
			"traits" to cue("""{
	[string]: {
		healthy: bool
		pending: bool
		message: string
		details: [string]: string
	}
}"""),
		),
		"params" to decl(obj(
			"app" to t.string().describe("Name of the Application"),
			"component" to t.string().describe("Name of the component within it"),
			"namespace" to t.string().describe("Namespace the Application lives in. Defaults to the consumer's own.").optional(),
			"cluster" to t.string().describe("Which placement of the component to read. Defaults to local, the hub.").optional(),
		)),
		"run" to obj(
			"_ns" to cue("*params.namespace.value | context.namespace"),
			"_app" to call(KubeGet, KubeGetParams(
				resource = As<KubeGetParamsResource>(all(cue("#Application"), obj(
					"#name" to p("app"),
					"#namespace" to cue("_ns"),
				))),
			)),
			"_cluster" to cue("*params.cluster.value | \"local\""),
			"_services" to cue("*_app.\$returns.status.services | []"),
			"_named" to arr(
				each(Clause("for s in _services if s.name == params.component.value"), obj(
					"cluster" to cue("(#ClusterOf & {#service: s}).out"),
					"svc" to cue("s"),
				)),
			),
			"_matches" to cue("[for p in _named if p.cluster == _cluster {p}]"),
			"errs" to cue("""[
	if len(_named) == 0 {
		"application \(_ns)/\(params.app.value) reports no component \(params.component.value)"
	},
	if len(_named) > 0 && len(_matches) == 0 {
		"component \(params.component.value) of application \(_ns)/\(params.app.value) is not placed in cluster \(_cluster); it is in: " +
		strings.Join([for p in _named {p.cluster}], ", ")
	},
]"""),
			"_svc" to cue("[if len(_matches) > 0 {_matches[0].svc}, {}][0]"),
			"_traits" to cue("*_svc.traits | []"),
			"output" to obj(
				"name" to p("component"),
				"healthy" to cue("*_svc.healthy | false"),
				"workloadHealthy" to cue("*_svc.workloadHealthy | false"),
				"message" to cue("*_svc.message | \"\""),
				"details" to cue("*_svc.details | {}"),
				"cluster" to cue("_cluster"),
				"namespace" to cue("*_svc.namespace | _ns"),
				// Keyed by type, so where a component carries two traits of one type the first wins:
				// the guard emits an entry only at the first index of its type.
				"traits" to cue("""{
	for i, t in _traits if [for j, u in _traits if u.type == t.type {j}][0] == i {
		"\(t.type)": {
			healthy: t.healthy
			pending: *t.pending | false
			message: *t.message | ""
			details: *t.details | {}
		}
	}
}"""),
			),
		),
	)),
)
