"""export2secret, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import enum, fmt, string
from vela_definitions.define import (If, Let, NULL, and_, at, call, context, decl, def_, eq, fail, first_of, hidden,
                                     key, len_, local, marked, one_of, only_if, or_else, param_of, param_refs,
                                     parameter_schema, string_type)
from vela_definitions.roles import define_workflow_step
from vela_definitions.kinds import secret
from vela_definitions.stdlib import base64_, json_, list_
from vela_definitions.k8s import SecretRef
from vela_definitions.providers import KubeApply, KubeApplyParamsOf

p = param_refs()
ctx = context()
exportCluster = def_("ExportCluster")
place = hidden("place")
at_ = local("at")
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
	params=decl({
		"secretName": string().describe("Specify the name of the secret"),
		"environment": string().describe("The project's environment to use, in place of a namespace").optional(),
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
	category="Resource Management",
	idempotent=True,
	run={
		# The environment's namespace and cluster, or those given.
		place: {
			If(p.environment.is_unset()): {
				"namespace": or_else(p.namespace, ctx.namespace),
				"cluster": p.cluster,
			},
			If(p.environment.is_set()): {
				Let("at"): or_else(at(ctx.project.environments, p.environment), fail(fmt("the project has no environment {}", p.environment))),
				"namespace": at_.namespace,
				"cluster": first_of(only_if(and_(eq(p.cluster, ""), eq(len_(at_.clusters), 1)), at(at_.clusters, 0)), only_if(eq(p.cluster, ""), fail(fmt("environment {} is on several clusters: set cluster", p.environment))), only_if(list_.contains(at_.clusters, p.cluster), p.cluster), fail(fmt("environment {} is not on cluster {}", p.environment, p.cluster))),
			},
		},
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
				cluster=place.cluster,
				value=secret({
					If(and_(p.type.is_unset(), eq(p.kind, "docker-registry"))): {
						"type": "kubernetes.io/dockerconfigjson",
					},
					If(p.type.is_set()): {
						"type": p.type,
					},
					"metadata": {
						"name": p.secretName,
						"namespace": place.namespace,
					},
					"stringData": data,
				}),
			)),
		},
	},
))
