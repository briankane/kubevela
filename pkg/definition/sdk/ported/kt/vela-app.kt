// vela-app, generated from its CUE by structured.GenerateSDK.
package ported

import io.kubevela.definitions.*
import io.kubevela.definitions.source.*

/** velaApp publishes vela-app. */
fun velaApp(): String = define(
	kind = "source",
	name = "vela-app",
	imports = listOf("vela/kube"),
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
		"description" to "The status of another KubeVela Application - phase, overall health, workflow state, and per-component status broken down by the cluster each is placed in. Status only; never its spec.",
		"schema" to obj(
			"name" to cue("string"),
			"namespace" to cue("string"),
			"phase" to cue("string"),
			"healthy" to cue("bool"),
			"revision?" to cue("string"),
			"workflow?" to obj(
				"mode" to cue("string"),
				"phase" to cue("string"),
				"suspend" to cue("bool"),
				"terminated" to cue("bool"),
				"finished" to cue("bool"),
				"message" to cue("string"),
			),
			"components" to cue("[...string]"),
			"clusters" to cue("[...string]"),
			"services" to cue("""{
	[string]: {
		healthy: bool
		clusters: [string]: {
			healthy:   bool
			message:   string
			namespace: string
		}
	}
}"""),
		),
		"params" to decl(obj(
			"name" to t.string().describe("Name of the Application to read"),
			"namespace" to t.string().describe("Namespace it lives in. Defaults to the consuming Application's own.").optional(),
		)),
		"run" to obj(
			"_ns" to cue("*params.namespace.value | context.namespace"),
			"_app" to call(KubeGet, KubeGetParams(
				resource = As<KubeGetParamsResource>(all(cue("#Application"), obj(
					"#name" to p("name"),
					"#namespace" to cue("_ns"),
				))),
			)),
			"_status" to cue("*_app.\$returns.status | {}"),
			"_services" to cue("*_status.services | []"),
			"_placed" to arr(
				each(For("s", cue("_services")), obj(
					"name" to cue("s.name"),
					"cluster" to cue("(#ClusterOf & {#service: s}).out"),
					"healthy" to cue("s.healthy"),
					"message" to cue("*s.message | \"\""),
					"namespace" to cue("*s.namespace | \"\""),
				)),
			),
			"_names" to cue("[for n in {for p in _placed {\"\\(p.name)\": p.name}} {n}]"),
			"_clusters" to cue("[for c in {for p in _placed {\"\\(p.cluster)\": p.cluster}} {c}]"),
			"output" to obj(
				"name" to p("name"),
				"namespace" to cue("_ns"),
				"phase" to cue("*_status.status | \"unknown\""),
				"healthy" to and(cue("(len(_services) > 0)"), eq(cue("len([for s in _services if !s.healthy {s}])"), 0)),
				If(cue("_status.latestRevision").isSet()) to obj(
					"revision" to cue("_status.latestRevision.name"),
				),
				If(cue("_status.workflow").isSet()) to obj(
					"workflow" to obj(
						"mode" to cue("*_status.workflow.mode | \"\""),
						"phase" to cue("*_status.workflow.status | \"unknown\""),
						"suspend" to cue("*_status.workflow.suspend | false"),
						"terminated" to cue("*_status.workflow.terminated | false"),
						"finished" to cue("*_status.workflow.finished | false"),
						"message" to cue("*_status.workflow.message | \"\""),
					),
				),
				"components" to cue("_names"),
				"clusters" to cue("_clusters"),
				"services" to cue("""{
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
}"""),
			),
		),
	)),
)
