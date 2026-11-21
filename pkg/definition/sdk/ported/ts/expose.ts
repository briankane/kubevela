// expose, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "expose",
	imports: ["strconv", "strings"],
	spec: {
		description: "Expose port to enable web traffic for your component.",
		podDisruptive: false,
		stage: "PostDispatch",
		appliesTo: [
			"deployments.apps",
			"statefulsets.apps",
		],
		params: decl({
			"port": t.list(t.int()).describe("Deprecated, the old way to specify the exposion ports").optional(),
			"ports": t.cue(String.raw`[...{
	// +usage=Number of port to expose on the pod's IP address
	port: int
	// +usage=Name of the port
	name?: string
	// +usage=Protocol for port. Must be UDP, TCP, or SCTP
	protocol: *"TCP" | "UDP" | "SCTP"
	// +usage=exposed node port. Only Valid when exposeType is NodePort
	nodePort?: int
}]`).describe("Specify portsyou want customer traffic sent to").optional(),
			"annotations": t.cue(String.raw`{
	[string]: string
}`).describe("Specify the annotations of the exposed service"),
			"matchLabels": t.cue(String.raw`{
	[string]: string
}`).optional(),
			"type": t.enum("ClusterIP", "NodePort", "LoadBalancer", "ExternalName").describe("Specify what kind of Service you want. options: \"ClusterIP\",\"NodePort\",\"LoadBalancer\",\"ExternalName\"").default("ClusterIP"),
		}),
		outputs: {
			service: {
				resource: {
					apiVersion: "v1",
					kind: "Service",
					metadata: {
						name: ctx.name,
						annotations: p.annotations,
					},
					spec: cue(String.raw`{
	if params.matchLabels.value == _|_ {
		selector: "app.oam.dev/component": context.name
	}
	if params.matchLabels.value != _|_ {
		selector: params.matchLabels.value
	}

	// compatible with the old way
	if params.port.value != _|_ if params.ports.value == _|_ {
		ports: [for p in params.port.value {
			name:       "port-" + strconv.FormatInt(p, 10)
			port:       p
			targetPort: p
		}]
	}
	if params.ports.value != _|_ {
		ports: [for v in params.ports.value {
			port:       v.port
			targetPort: v.port
			if v.name != _|_ {
				name: v.name
			}
			if v.name == _|_ {
				_name: "port-" + strconv.FormatInt(v.port, 10)
				name:  *_name | string
				if v.protocol != "TCP" {
					name: _name + "-" + strings.ToLower(v.protocol)
				}
			}
			if v.nodePort != _|_ if params.type.value == "NodePort" {
				nodePort: v.nodePort
			}
			if v.protocol != _|_ {
				protocol: v.protocol
			}
		}]
	}
	type: params.type.value
}`),
				},
			},
		},
		status: {
			[Let("svc")]: ctx.outputs.service,
			[Let("ip")]: cue("[if svc.status.loadBalancer.ingress[0].ip != _|_ {svc.status.loadBalancer.ingress[0].ip}, \"\"][0]"),
			healthy: or(ne(cue("svc.spec.type"), "LoadBalancer"), ne(cue("ip"), "")),
			message: cue(String.raw`[
	if svc.spec.type == "ClusterIP" {"ClusterIP: \(svc.spec.clusterIP)"},
	if svc.spec.type == "LoadBalancer" && ip != "" {"ExternalIP: \(ip)"},
	if svc.spec.type == "LoadBalancer" {"ExternalIP: Pending"},
	"",
][0]`),
		},
	},
}));
