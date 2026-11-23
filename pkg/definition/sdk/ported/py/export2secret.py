"""export2secret, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, string
from vela_definitions.define import (If, Let, NULL, and_, call, context, decl, def_, eq, key, local, marked, one_of,
                                     param_of, param_refs, parameter_schema, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import secret
from vela_definitions.stdlib import base64_, json_
from vela_definitions.k8s import SecretRef
from vela_definitions.providers import KubeApply, KubeApplyParamsOf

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
		exportCluster: parameter_schema.with_({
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
		"cluster": exportCluster.with_({
			"description": "Specify the cluster of the secret",
		}),
		"kind": enum("generic", "docker-registry").describe("Specify the kind of the secret").default("generic"),
		"dockerRegistry": param_of({
	"username": marked(string_type).usage("Specify the username of the docker registry"),
	"password": marked(string_type).usage("Specify the password of the docker registry"),
	"server": marked(string_type.default("https://index.docker.io/v1/")).usage("Specify the server of the docker registry"),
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
			"apply": call(KubeApply.of(SecretRef), KubeApplyParamsOf(
				value=secret({
					If(and_(p.type.is_unset(), eq(p.kind, "docker-registry"))): {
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
