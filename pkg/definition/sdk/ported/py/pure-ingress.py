"""pure-ingress, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"pure-ingress",
	{
		"description": "Enable public web traffic for the component without creating a Service.",
		"labels": {
			"ui-hidden": "true",
			"deprecated": "true",
		},
		"podDisruptive": False,
		"appliesTo": [
			"*",
		],
		"conflictsWith": [],
		"workloadRefPath": "",
		"params": decl({
			"domain": raw_param("#Domain \u0026 {required: true}"),
			"http": raw_param("#HTTP"),
		}),
		"outputs": {
			"ingress": {
				"resource": {
					"apiVersion": cue("#IngressAPIVersion"),
					"kind": "Ingress",
					"metadata": {
						"name": ctx.name,
					},
					"spec": {
						"rules": [
							{
								"host": p.domain,
								"http": {
									"paths": cue(r'''[for k, v in params.http.value {
	path: k
	if !#Legacy {
		pathType: "ImplementationSpecific"
	}
	backend: #Backend & {#service: context.name, #port: v}
}]'''),
								},
							},
						],
					},
				},
			},
		},
		"status": {
			Let("lb"): ctx.outputs.ingress.status.loadBalancer,
			Let("rules"): ctx.outputs.ingress.spec.rules,
			Let("host"): cue("[if rules != _|_ if len(rules) \u003e 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
			"message": cue(r'''[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]'''),
		},
	},
	prelude=r'''// Clusters before 1.19 serve only the beta Ingress API.
#Legacy: context.clusterVersion.minor < 19

#IngressAPIVersion: [if #Legacy {"networking.k8s.io/v1beta1"}, "networking.k8s.io/v1"][0]

// The backend an Ingress path routes to, in the shape its API version takes.
#Backend: {
	#service: string
	#port:    int
	if #Legacy {
		serviceName: #service
		servicePort: #port
	}
	if !#Legacy {
		service: {
			name: #service
			port: number: #port
		}
	}
}

#Domain: definition.#Parameter & {type: string, description: "Specify the domain you want to expose"}

#HTTP: definition.#Parameter & {
	type: [string]: int
	required:    true
	description: "Specify the mapping relationship between the http path and the workload port"
}
''',
))
