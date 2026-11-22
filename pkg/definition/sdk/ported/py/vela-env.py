"""vela-env, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, at, bool_type, call, context, cue,
                                     decl, each, eq, first_of, hidden, map_type, ne, not_, one_of, or_, param_refs,
                                     raw_param, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import namespace
from vela_definitions.source import KubeGet, KubeGetParams

p = param_refs()
ctx = context()
labels = hidden("labels")
ns = hidden("ns")

print(define_source(
	"vela-env",
	imports=["vela/kube"],
	description="The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
	schema={
		"name": string_type,
		"namespace": string_type,
		"managed": bool_type,
		"labels": map_type(string_type),
		"annotations": map_type(string_type),
	},
	storage={
		"storageTTL": "5m",
		"onStaleFailure": "use-stale",
	},
	params=decl({
	}),
	run={
		ns: call(KubeGet, KubeGetParams(
			resource=namespace({
				"metadata": {
					"name": ctx.namespace,
				},
			}),
		)),
		labels: one_of({}).default(ns["$returns"].metadata.labels),
		"output": {
			"name": one_of(ctx.namespace).default(at(labels, "namespace.oam.dev/env")),
			"namespace": ctx.namespace,
			"managed": first_of(each(If(at(labels, "namespace.oam.dev/env").is_set()), True), False),
			"labels": labels,
			"annotations": one_of({}).default(ns["$returns"].metadata.annotations),
		},
	},
))
