"""lifecycle, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (Clause, Doc, For, If, Let, NULL, all_of, and_, call, context, cue, decl, def_,
                                     each, eq, int_type, list_type, local, ne, not_, optional, or_, param_refs,
                                     raw_param, string_type, trait_schema)
from vela_definitions.roles import define_trait

p = param_refs()
ctx = context()
lifeCycleHandler = def_("LifeCycleHandler")
port = def_("Port")
podTrait = local("PodTrait")

print(define_trait(
	"lifecycle",
	helpers={
		# A trait patching the pod template of the common pod-owning workloads, which
		# restarts their pods.
		Let("PodTrait"): all_of(trait_schema, {
			"podDisruptive": True,
			"appliesTo": list_type(string_type).default([
				"deployments.apps",
				"statefulsets.apps",
				"daemonsets.apps",
				"jobs.batch",
			]),
		}),
		port: all_of(int_type, cue("\u003e=1"), cue("\u003c=65535")),
		lifeCycleHandler: {
			optional("exec"): {
				"command": list_type(string_type),
			},
			optional("httpGet"): {
				optional("path"): string_type,
				"port": port,
				optional("host"): string_type,
				"scheme": cue("*\"HTTP\" | \"HTTPS\""),
				optional("httpHeaders"): cue(r'''[...{
	name:  string
	value: string
}]'''),
			},
			optional("tcpSocket"): {
				"port": port,
				optional("host"): string_type,
			},
		},
	},
	with_=[podTrait],
	description="Add lifecycle hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'.",
	params=decl({
		"postStart": cue_type("#LifeCycleHandler").optional(),
		"preStop": cue_type("#LifeCycleHandler").optional(),
	}),
	patch={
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
))
