"""configmap-local, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, string
from vela_definitions.define import (and_, call, context, decl, eq, first_of, hidden, map_type, ne, only_if, param_refs,
                                     string_type)
from vela_definitions.roles import define_source
from vela_definitions.kinds import config_map
from vela_definitions.source import KubeGet, KubeGetParams

p = param_refs()
ctx = context()
cluster = hidden("cluster")
cm = KubeGet.hidden("cm")
namespace = hidden("namespace")
onSpoke = hidden("onSpoke")

print(define_source(
	"configmap-local",
	imports=["vela/kube"],
	description="Reads a ConfigMap's data from the Application's own namespace on the hub, or, with from: placement, from the cluster being rendered for. Values are strings, as Kubernetes stores them.",
	params=decl({
		"name": string().describe("Name of the ConfigMap"),
		"from": enum("hub", "placement").describe("Where to read it. hub (the default) reads the Application's own namespace on the hub, wherever the component is placed. placement reads the cluster the component is rendered for: on the hub, the Application's own namespace; on another cluster, the namespace the Application's topology placed the component in.").default("hub"),
	}),
	schema={
		"data": map_type(string_type),
	},
	storage={
		"storageTTL": "5m",
		"onStaleFailure": "use-stale",
	},
	run={
		# On a managed cluster, the placement namespace is one the Application's topology deploys
		# to, which the project is permitted to use. On the hub, a placement namespace could be
		# another project's: the read runs as the controller, so it stays in the Application's own.
		onSpoke: and_(and_(eq(p["from"], "placement"), ne(ctx.cluster, "local")), ne(ctx.cluster, "")),
		cluster: first_of(only_if(onSpoke, ctx.cluster), "local"),
		namespace: first_of(only_if(onSpoke, ctx.namespace), ctx.appNamespace),
		cm: call(KubeGet, KubeGetParams(
			cluster=cluster,
			resource=config_map({
				"metadata": {
					"name": p.name,
					"namespace": namespace,
				},
			}),
		)),
		"output": {
			"data": cm.returns().get("data"),
		},
	},
))
