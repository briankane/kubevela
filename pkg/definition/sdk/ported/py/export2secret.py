"""export2secret, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, local, ne, not_, or_, param_refs, parameter_schema, raw_param,
                                     string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import secret
from vela_definitions.providers import KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
exportCluster = def_("ExportCluster")
data = local("data")

print(define_workflow_step(
	"export2secret",
	imports=["encoding/base64", "encoding/json", "vela/kube"],
	helpers={
		exportCluster: all_of(parameter_schema, {
			"type": string_type,
			"default": "",
		}),
	},
	description="Export data to Kubernetes Secret in your workflow.",
	category="Resource Management",
	params=decl({
		"secretName": string().describe("Specify the name of the secret"),
		"namespace": string().describe("Specify the namespace of the secret").optional(),
		"type": string().describe("Specify the type of the secret").optional(),
		"data": cue_type("{}").describe("Specify the data of secret"),
		"cluster": raw_param("#ExportCluster \u0026 {description: \"Specify the cluster of the secret\"}"),
		"kind": enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
		"dockerRegistry": cue_type(r'''{
	// +usage=Specify the username of the docker registry
	username: string
	// +usage=Specify the password of the docker registry
	password: string
	// +usage=Specify the server of the docker registry
	server: *"https://index.docker.io/v1/" | string
}''').describe("Specify the docker data").optional(),
	}),
	run={
		"secret": {
			"data": cue("*params.data.value | {}"),
			If(and_(eq(p.kind, "docker-registry"), p.dockerRegistry.is_set())): {
				Let("registry"): p.dockerRegistry,
				"registryData": {
					"auths": cue(r'''{
	"\(registry.server)": {
		username: registry.username
		password: registry.password
		auth:     base64.Encode(null, "\(registry.username):\(registry.password)")
	}
}'''),
				},
				"data": {
					".dockerconfigjson": cue("json.Marshal(registryData)"),
				},
			},
			"apply": call(KubeApply, KubeApplyParams(
				value=secret({
					If(and_(not_(p.type.is_set()), eq(p.kind, "docker-registry"))): {
						"type": "kubernetes.io/dockerconfigjson",
					},
					If(p.type.is_set()): {
						"type": p.type,
					},
					"metadata": {
						"namespace": string_type.default(ctx.namespace),
						"name": p.secretName,
						If(p.namespace.is_set()): {
							"namespace": p.namespace,
						},
					},
					"stringData": data,
				}),
				cluster=p.cluster,
			)),
		},
	},
))
