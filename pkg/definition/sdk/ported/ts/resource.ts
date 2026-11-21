// resource, generated from its CUE by structured.GenerateSDK.
import { all, and, Clause, context, cue, decl, define, Doc, each, eq, For, If, Let, ne, not, or, paramRefs, rawParam, t } from "../../ts/typed";

const p = paramRefs();
const ctx = context();

console.log(define({
	kind: "trait",
	name: "resource",
	prelude: String.raw`// A trait patching the pod template of the common pod-owning workloads, which
// restarts their pods.
let PodTrait = definition.#Trait & {
	podDisruptive: true
	appliesTo: *["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"] | [...string]
}

#Quantity: =~"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"
`,
	spec: all(cue("PodTrait"), {
		description: "Add resource requests and limits on K8s pod for your workload which follows the pod spec in path 'spec.template.'",
		appliesTo: [
			"deployments.apps",
			"statefulsets.apps",
			"daemonsets.apps",
			"jobs.batch",
			"cronjobs.batch",
		],
		params: decl({
			"cpu": t.cue("*1 | number | string").describe("Specify the amount of cpu for requests and limits; set alone, memory is left as the workload sets it").optional(),
			"memory": t.cue("*\"2048Mi\" | #Quantity").describe("Specify the amount of memory for requests and limits; set alone, cpu is left as the workload sets it").optional(),
			"requests": t.cue(String.raw`{
	// +usage=Specify the amount of cpu for requests
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for requests
	memory: *"2048Mi" | #Quantity
}`).describe("Specify the resources in requests").optional(),
			"limits": t.cue(String.raw`{
	// +usage=Specify the amount of cpu for limits
	cpu: *1 | number | string
	// +usage=Specify the amount of memory for limits
	memory: *"2048Mi" | #Quantity
}`).describe("Specify the resources in limits").optional(),
		}),
		[Let("c")]: p.cpu,
		[Let("m")]: p.memory,
		[Let("req")]: p.requests,
		[Let("lim")]: p.limits,
		[Let("both")]: {
			resources: cue(String.raw`{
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
}`),
		},
		[Let("onlyOne")]: and(and(ne(cue("c").isSet(), cue("m").isSet()), not(cue("req").isSet())), not(cue("lim").isSet())),
		[Let("one")]: cue(String.raw`{
	if c != _|_ {
		// +patchStrategy=retainKeys
		cpu: c
	}
	if m != _|_ {
		// +patchStrategy=retainKeys
		memory: m
	}
}`),
		[Let("content")]: cue("[if onlyOne {{resources: {requests: one, limits: one}}}, if !onlyOne {both}][0]"),
		patch: cue(String.raw`{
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
}`),
	}),
}));
