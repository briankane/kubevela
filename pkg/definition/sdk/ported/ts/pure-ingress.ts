// pure-ingress, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "pure-ingress",
	prelude: String.raw`// Clusters before 1.19 serve only the beta Ingress API.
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
`,
	spec: {
		description: "Enable public web traffic for the component without creating a Service.",
		labels: {
			"ui-hidden": "true",
			deprecated: "true",
		},
		podDisruptive: false,
		appliesTo: [
			"*",
		],
		conflictsWith: [],
		workloadRefPath: "",
		params: decl({
			"domain": rawParam("#Domain \u0026 {required: true}"),
			"http": rawParam("#HTTP"),
		}),
		outputs: {
			ingress: {
				resource: {
					apiVersion: cue("#IngressAPIVersion"),
					kind: "Ingress",
					metadata: {
						name: ctx.name,
					},
					spec: {
						rules: [
							{
								host: p.domain,
								http: {
									paths: cue(String.raw`[for k, v in params.http.value {
	path: k
	if !#Legacy {
		pathType: "ImplementationSpecific"
	}
	backend: #Backend & {#service: context.name, #port: v}
}]`),
								},
							},
						],
					},
				},
			},
		},
		status: {
			[Let("lb")]: ctx.outputs.ingress.status.loadBalancer,
			[Let("rules")]: ctx.outputs.ingress.spec.rules,
			[Let("host")]: cue("[if rules != _|_ if len(rules) \u003e 0 if rules[0].host != _|_ {rules[0].host}, \"\"][0]"),
			message: cue(String.raw`[
	if lb.ingress == _|_ {"No loadBalancer found, visiting by using 'vela port-forward " + context.appName + " --route'\n"},
	if lb.ingress != _|_ if len(lb.ingress) > 0 if lb.ingress[0].ip != _|_ {"Visiting URL: " + host + ", IP: " + lb.ingress[0].ip},
	if lb.ingress != _|_ if len(lb.ingress) > 0 {"Visiting URL: " + host},
][0]`),
		},
	},
}));
