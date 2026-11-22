// pure-ingress, generated from its CUE by structured.GenerateSDK.
import { all, and, call, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "pure-ingress",
	helpers: {
		// Clusters before 1.19 serve only the beta Ingress API.
		"#Legacy": cue("context.clusterVersion.minor \u003c 19"),
		"#IngressAPIVersion": cue("[if #Legacy {\"networking.k8s.io/v1beta1\"}, \"networking.k8s.io/v1\"][0]"),
		// The backend an Ingress path routes to, in the shape its API version takes.
		"#Backend": {
			"#service": cue("string"),
			"#port": cue("int"),
			[If(cue("#Legacy"))]: {
				serviceName: cue("#service"),
				servicePort: cue("#port"),
			},
			[If(not(cue("#Legacy")))]: {
				service: {
					name: cue("#service"),
					port: {
						number: cue("#port"),
					},
				},
			},
		},
		"#Domain": all(cue("definition.#Parameter"), {
			type: cue("string"),
			description: "Specify the domain you want to expose",
		}),
		"#HTTP": all(cue("definition.#Parameter"), {
			type: cue(String.raw`{
	[string]: int
}`),
			required: true,
			description: "Specify the mapping relationship between the http path and the workload port",
		}),
	},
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
									paths: [
										each(For("k, v", p.http), {
											path: cue("k"),
											[If(not(cue("#Legacy")))]: {
												pathType: "ImplementationSpecific",
											},
											backend: all(cue("#Backend"), {
												"#service": ctx.name,
												"#port": cue("v"),
											}),
										}),
									],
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
