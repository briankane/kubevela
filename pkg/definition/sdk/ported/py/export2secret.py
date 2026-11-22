"""export2secret, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, fmt, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, key, local, ne, not_, one_of, or_, param_of, param_refs,
                                     parameter_schema, raw_param, string_type, usage)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import secret
from vela_definitions.stdlib import base64_, json_
from vela_definitions.providers import KubeApply, KubeApplyParams

p = param_refs()
ctx = context()
exportCluster = def_("ExportCluster")
data = local("data")
registry = local("registry")
registryData = local("registryData")

print(define_workflow_step(
	"export2secret",
	imports=["vela/kube"],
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
		"data": param_of({}).describe("Specify the data of secret"),
		"cluster": all_of(exportCluster, {
			"description": "Specify the cluster of the secret",
		}),
		"kind": enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
		"dockerRegistry": param_of({
	Doc("username"): usage("Specify the username of the docker registry"),
	"username": string_type,
	Doc("password"): usage("Specify the password of the docker registry"),
	"password": string_type,
	Doc("server"): usage("Specify the server of the docker registry"),
	"server": string_type.default("https://index.docker.io/v1/"),
}).describe("Specify the docker data").optional(),
	}),
	run={
		"secret": {
			"data": one_of({}).default(p.data),
			If(and_(eq(p.kind, "docker-registry"), p.dockerRegistry.is_set())): {
				Let("registry"): p.dockerRegistry,
				"registryData": {
					"auths": {
						key(fmt("{}", registry.server)): {
							"username": registry.username,
							"password": registry.password,
							"auth": base64_.encode(NULL, fmt("{}:{}", registry.username, registry.password)),
						},
					},
				},
				"data": {
					".dockerconfigjson": json_.marshal(registryData),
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
