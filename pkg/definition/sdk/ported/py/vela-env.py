"""vela-env, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.define import (at, bool_type, call, context, decl, first_of, hidden, map_type, one_of, only_if,
                                     param_refs, string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import namespace
from vela_definitions.source import KubeGet, KubeGetParams

p = param_refs()
ctx = context()
labels = hidden("labels")
ns = KubeGet.hidden("ns")

print(define_source(
	"vela-env",
	imports=["vela/kube"],
	description="The KubeVela environment an Application is deployed into - its name, namespace, whether the namespace is a managed env, and the labels and annotations a platform keeps there. Reads the Application's own namespace only.",
	params=decl({
	}),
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
	run={
		ns: call(KubeGet, KubeGetParams(
			resource=namespace({
				# The Application's namespace, not the one a component is placed in: the read
				# runs as the controller.
				"metadata": {
					"name": ctx.appNamespace,
				},
			}),
		)),
		labels: one_of({}).default(ns.returns().get("metadata", "labels")),
		"output": {
			"name": one_of(ctx.appNamespace).default(at(labels, "namespace.oam.dev/env")),
			"namespace": ctx.appNamespace,
			"managed": first_of(only_if(at(labels, "namespace.oam.dev/env").is_set(), True), False),
			"labels": labels,
			"annotations": one_of({}).default(ns.returns().get("metadata", "annotations")),
		},
	},
))
