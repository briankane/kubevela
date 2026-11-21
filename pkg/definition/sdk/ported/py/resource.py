"""resource, generated from its CUE by structured.GenerateSDK."""
from vela_definitions.core import boolean, cue_type, enum, integer, list_of, number, string
from vela_definitions.define import (NULL, Clause, Doc, For, If, Let, all_of, and_, context, cue, decl, define, each,
                                     eq, ne, not_, or_, param_refs, raw_param)

p = param_refs()
ctx = context()

print(define(
	"trait",
	"resource",
	all_of(cue("PodTrait"), {
		"description": "Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'",
		"appliesTo": [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
			"cronjobs.batch",
		],
		"params": decl({
			"cpu": cue_type("*1 | number | string").describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
			"memory": cue_type("*\"2048Mi\" | #Quantity").describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
			"requests": cue_type(r'''{
	// +usage=Specify the amount of cpu for requests
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for requests
	memory: *"2048Mi" | #Quantity
}''').describe("Specify the resources in requests").optional(),
			"limits": cue_type(r'''{
	// +usage=Specify the amount of cpu for limits
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for limits
	memory: *"2048Mi" | #Quantity
}''').describe("Specify the resources in limits").optional(),
		}),
		Let("c"): p.cpu,
		Let("m"): p.memory,
		Let("req"): p.requests,
		Let("lim"): p.limits,
		Let("both"): {
			"resources": cue(r'''{
	if c != _|_ && m != _|_ && req == _|_ && lim == _|_ {
		// +patchStrategy=retainKeys
		requests: {cpu: c, memory: m}
		// +patchStrategy=retainKeys
		limits: {cpu: c, memory: m}
	}
	if req != _|_ {
		// +patchStrategy=retainKeys
		requests: {cpu: req.cpu, memory: req.memory}
	}
	if lim != _|_ {
		// +patchStrategy=retainKeys
		limits: {cpu: lim.cpu, memory: lim.memory}
	}
}'''),
		},
		Let("onlyOne"): and_(and_(ne(cue("c").is_set(), cue("m").is_set()), not_(cue("req").is_set())), not_(cue("lim").is_set())),
		Let("one"): cue(r'''{
	if c != _|_ {
		// +patchStrategy=retainKeys
		cpu: c
	}
	if m != _|_ {
		// +patchStrategy=retainKeys
		memory: m
	}
}'''),
		Let("content"): cue("[if onlyOne {{resources: {requests: one, limits: one}}}, if !onlyOne {both}][0]"),
		"patch": cue(r'''{
	if context.output.spec != _|_ if context.output.spec.template != _|_ {
		spec: template: spec: {
			// +patchKey=name
			containers: [content]
		}
	}
	if context.output.spec != _|_ if context.output.spec.jobTemplate != _|_ {
		spec: jobTemplate: spec: template: spec: {
			// +patchKey=name
			containers: [content]
		}
	}
}'''),
	}),
	prelude=r'''// A trait patching the pod template of the common pod-owning workloads, which
// restarts their pods.
let PodTrait = definition.#Trait & {
	podDisruptive: true
	appliesTo: *["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"] | [...string]
}

#Quantity: =~"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"
''',
))
