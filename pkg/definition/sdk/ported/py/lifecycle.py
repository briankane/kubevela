"""lifecycle, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"lifecycle",
	all_of(cue("PodTrait"), {
		"description": "Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
		"params": decl({
			"postStart": cue_type("#LifeCycleHandler").optional(),
			"preStop": cue_type("#LifeCycleHandler").optional(),
		}),
		"patch": {
			"spec": {
				"template": {
					"spec": {
						"containers": cue(r'''[...{
	lifecycle: {
		if params.postStart.value != _|_ {
			postStart: params.postStart.value
		}
		if params.preStop.value != _|_ {
			preStop: params.preStop.value
		}
	}
}]'''),
					},
				},
			},
		},
	}),
	prelude=r'''// A trait patching the pod template of the common pod-owning workloads, which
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
''',
))
