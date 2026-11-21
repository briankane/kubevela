// export-service, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "workflow-step",
	name: "export-service",
	imports: ["vela/kube", "vela/op"],
	spec: {
		description: "Export service to clusters specified by topology.",
		category: "Application Delivery",
		scope: "Application",
		params: decl({
			"name": t.string().describe("Specify the name of the export destination").optional(),
			"namespace": t.string().describe("Specify the namespace of the export destination").optional(),
			"ip": t.string().describe("Specify the ip to be export"),
			"port": t.int().describe("Specify the port to be used in service"),
			"targetPort": t.int().describe("Specify the port to be export"),
			"topology": t.string().describe("Specify the topology to export").optional(),
		}),
		run: {
			meta: cue(String.raw`{
	name:      *context.name | string
	namespace: *context.namespace | string
	if params.name.value != _|_ {
		name: params.name.value
	}
	if params.namespace.value != _|_ {
		namespace: params.namespace.value
	}
}`),
			objects: [
				{
					apiVersion: "v1",
					kind: "Service",
					metadata: cue("meta"),
					spec: {
						type: "ClusterIP",
						ports: [
							{
								protocol: "TCP",
								port: p.port,
								targetPort: p.targetPort,
							},
						],
					},
				},
				{
					apiVersion: "v1",
					kind: "Endpoints",
					metadata: cue("meta"),
					subsets: [
						{
							addresses: [
								{
									ip: p.ip,
								},
							],
							ports: [
								{
									port: p.targetPort,
								},
							],
						},
					],
				},
			],
			getPlacements: cue(String.raw`op.#GetPlacementsFromTopologyPolicies & {
	policies: *[] | [...string]
	if params.topology.value != _|_ {
		policies: [params.topology.value]
	}
}`),
			apply: cue(String.raw`{
	for p in getPlacements.placements {
		for o in objects {
			"\(p.cluster)-\(o.kind)": kube.#Apply & {
				$params: {
					value:   o
					cluster: p.cluster
				}
			}
		}
	}
}`),
		},
	},
}));
