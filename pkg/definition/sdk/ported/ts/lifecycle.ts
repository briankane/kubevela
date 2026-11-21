// lifecycle, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "lifecycle",
	prelude: String.raw`// A trait patching the pod template of the common pod-owning workloads, which
// restarts their pods.
let PodTrait = definition.#Trait & {
	podDisruptive: true
	appliesTo: *["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"] | [...string]
}

#Port: int & >=1 & <=65535

#LifeCycleHandler: {
	exec?: command: [...string]
	httpGet?: {
		path?:  string
		port:   #Port
		host?:  string
		scheme: *"HTTP" | "HTTPS"
		httpHeaders?: [...{
			name:  string
			value: string
		}]
	}
	tcpSocket?: {
		port:  #Port
		host?: string
	}
}
`,
	spec: all(cue("PodTrait"), {
		description: "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		params: decl({
			"postStart": t.cue("#LifeCycleHandler").optional(),
			"preStop": t.cue("#LifeCycleHandler").optional(),
		}),
		patch: {
			spec: {
				template: {
					spec: {
						containers: cue(String.raw`[...{
	lifecycle: {
		if params.postStart.value != _|_ {
			postStart: params.postStart.value
		}
		if params.preStop.value != _|_ {
			preStop: params.preStop.value
		}
	}
}]`),
					},
				},
			},
		},
	}),
}));
