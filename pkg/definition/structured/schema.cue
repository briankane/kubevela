package definition

// The vela/definition schema: the types definitions are written against.
// Markers on a field tell the engine and the SDK generators what it means:
//
//	+kind=<k>       the role a type declares, written as the header's type
//	+context=<s>    the context surface the role's template reads, from the
//	                context registry
//	+header=<path>  copy the field's value to this path of the header
//	+gvk=<path>     derive an apiVersion and kind from this resource into the
//	                header path, when both are literals and the workload type
//	                is not autodetected
//	+render=<slot>  the field feeds a runtime slot: output, outputs, patch,
//	                patchOutputs, errs, health, message, details, or run: a
//	                program whose fields are lifted to the template's top
//	                level, where the workflow engine runs them
//	+template=<path> the field is this path of a legacy X-Definition's
//	                template, for a field that feeds no runtime slot
//	+written        the template carries the field as written, as source text
//	+params         the field holds the definition's parameters
//	+parameter      the field holds the definition's parameter as one type
//	+expr           the field takes a runtime expression of its type
//	+cue            the field holds CUE source, such as a type
//	+internal       the field is the engine's, not an author's
//	+builtin        a type KubeVela supplies for parameters: kept whole at
//	                runtime, where it checks users' values

// #Parameter is one property of the definition's users, keyed by its name.
#Parameter: {
	// type is the CUE type of the value, with any constraints: int & >0.
	// +cue
	type!:        _
	description?: string
	// required means a user must set it; a parameter with a default never is.
	required: *false | bool
	// optional keeps a parameter with a default absent until a user sets it.
	optional: *false | bool
	// +expr
	default?: type
	short?:   string
	// hidden keeps the parameter out of generated docs and forms.
	hidden: *false | bool
	// immutable refuses a change once an Application has set it.
	immutable: *false | bool
	// final refuses any definition extending this one adding to it.
	final: *false | bool
	// ui are the parameter's form hints, each as written after +ui:
	// (advanced, requiresAddon=fluxcd), for the forms VelaUX draws.
	ui?: [...string]
	// removed is why the parameter is no longer accepted: it is not
	// published, and setting it fails with this message.
	removed?: string
	// value is what the definition reads: params.<name>.value.
	// +internal
	value?: _
}

// #HTTPGet is an HTTP check against a container: a probe's httpGet.
// +builtin
#HTTPGet: {
	// +usage=Path to request
	path: string
	// +usage=Port to request on
	port: int & >0 & <65536
	// +usage=Host to connect to; the pod IP when unset
	host?: string
	// +usage=Scheme to connect with
	scheme?: "HTTP" | "HTTPS"
}

// #WholeParameter is a definition's parameter as one type.
#WholeParameter: {
	// type is the CUE type of the value: *#A | #B, [string]: string, {...}.
	// +cue
	type!:        _
	description?: string
	// value is what the definition reads: parameter.value.
	// +internal
	value?: _
}

// #Params is a definition's parameters, keyed by name.
#Params: [string]: #Parameter

#Resource: {
	apiVersion: string
	kind:       string
	...
}

#Output: {
	// when, if given, decides whether the output is rendered.
	// +expr
	when?:    bool
	resource: #Resource
}

// #Outputs are the resources rendered beside the workload, keyed by name.
#Outputs: [string]: #Output

#Workload: {
	// definition defaults to the resource's apiVersion and kind when they are literals.
	// +header=attributes.workload.definition
	definition?: {apiVersion: string, kind: string}
	// +header=attributes.workload.type
	type?: string
	// +render=output
	// +gvk=attributes.workload.definition
	resource: #Resource
}

// #Requirements are what a cluster needs for a definition to be used there.
#Requirements: {
	// planes are planes of the cluster's blueprint, by the name each has there.
	planes?: [...string]
}

#Status: {
	// +expr
	// +render=health
	healthy?: bool
	// +expr
	// +render=message
	message?: string
	// +expr
	// +render=details
	details?: [string]: _
	// kstatus, when enabled, also judges the outputs with kstatus, the
	// readiness rules kubectl and Flux use.
	// +expr
	// +render=kstatus
	kstatus?: {
		enabled!: bool
		strict?:  bool
		exclude?: [...{output?: string, group?: string, kind?: string, name?: string}]
	}
}

// #Program is what a workflow step or source runs: its fields become the
// template's top-level fields, which the workflow engine reads.
#Program: {...}

// #Context is open: the controller fills it at render time.
// +internal
#Context: {...}

// #Base is what every role has.
#Base: {
	// +header=description
	description!: string
	// +header=alias
	alias?: string
	// replaces names the definitions this one takes over from: an
	// Application naming one resolves to this one.
	// +header=replaces
	replaces?: [...string]
	// +header=labels
	labels?: [string]: string
	// +header=annotations
	annotations?: [string]: string
	// +params
	params: #Params
	// parameter is the definition's parameter as one type, set in place of
	// params where it is not named fields: a choice of shapes, a map of any
	// names, or open.
	// +parameter
	parameter?: #WholeParameter
	// attributes is passed through to the definition's spec as written.
	// +header=attributes
	attributes?: {...}
}

// #Common is what the roles rendering resources share.
#Common: {
	#Base

	// +header=extends
	extends?: string
	// +header=abstract
	abstract?: bool
	// +render=outputs
	outputs?: #Outputs
	status?:  #Status
}

// +kind=component
// +context=component
#Component: {
	#Common

	// +header=attributes.podDisruptive
	podDisruptive?: bool
	// requirements are what a cluster has to have for the definition to be
	// used there: planes of its blueprint, by name.
	// +header=attributes.requirements
	requirements?: #Requirements
	// type is composition for a component that drives an outside system
	// through #apply, #read and #delete, rather than outputting resources.
	// +header=attributes.type
	type?: "composition"
	// #apply makes the outside system match the parameters, as a
	// vela/composition #Resource. Each of the three is a definition, so it
	// makes its calls only when the composition engine runs it.
	// +render=#apply
	#apply?: {...}
	// #read observes the outside system without changing it, as a
	// vela/composition #Observe.
	// +render=#read
	#read?: {...}
	// #delete removes what #apply made, once the component goes.
	// +render=#delete
	#delete?: {...}
	workload: #Workload
	// errors are why the component refuses what a user set, in its own
	// words. Last, so it publishes after what it reads.
	// +expr
	// +render=errs
	errors?: [...string]
	// legacyErrors are refusals a --legacy-* flag may let through, by the
	// flag's name less its prefix: service-account-role-verbs.
	// +expr
	// +render=legacyErrs
	legacyErrors?: [string]: [...string]
}

// +kind=trait
// +context=trait
#Trait: {
	#Common

	// +header=attributes.podDisruptive
	podDisruptive?: bool
	// requirements are what a cluster has to have for the definition to be
	// used there: planes of its blueprint, by name.
	// +header=attributes.requirements
	requirements?: #Requirements
	// +header=attributes.stage
	stage?: "PreDispatch" | "DefaultDispatch" | "PostDispatch"
	// +header=attributes.appliesToWorkloads
	appliesTo?: [...string]
	// +header=attributes.appliesToComponents
	appliesToComponents?: [...string]
	// +header=attributes.conflictsWith
	conflictsWith?: [...string]
	// +header=attributes.workloadRefPath
	workloadRefPath?: string
	// +render=patch
	patch?: {...}
	// +render=patchOutputs
	patchOutputs?: [string]: {...}
	// errors are why the trait refuses what a user set, in its own words.
	// Last, so it publishes after patch, which it reads.
	// +expr
	// +render=errs
	errors?: [...string]
	// legacyErrors are refusals a --legacy-* flag may let through, by the
	// flag's name less its prefix: service-account-role-verbs.
	// +expr
	// +render=legacyErrs
	legacyErrors?: [string]: [...string]
}

// +kind=policy
// +context=policy-template
#Policy: {
	#Base

	// +header=attributes.manageHealthCheck
	manageHealthCheck?: bool
	// scope Application makes the policy transform the Application through output.
	// +header=attributes.scope
	scope?: "Application"
	// +header=attributes.global
	global?: bool
	// +header=attributes.priority
	priority?: int
	// enabled, if given, decides whether an Application-scoped policy applies.
	// +expr
	// +template=config.enabled
	enabled?: bool
	// +render=output
	output?: {...}
	// outputs are the resources a policy reading context.artifacts renders
	// beside output.
	// +render=outputs
	outputs?: #Outputs
	// ctx is the shape of what output.ctx sets, read as context.custom.
	// +template=schema.ctx
	ctx?: {...}
	status?: #Status
}

// +kind=workflow-step
// +context=workflowstep-template
#WorkflowStep: {
	#Base

	// category groups the step in a catalogue.
	// +header=annotations.category
	category?: string
	// scope is where the step may be used, such as Application.
	// +header=labels.scope
	scope?: string
	// idempotent says the step is safe to run again: doing it twice leaves
	// what doing it once does. An Operation runs a step that is not again
	// only when somebody forces it.
	// +header=attributes.idempotent
	idempotent?: bool
	// +render=run
	run?: #Program
}

// #Storage is how long a source's output is kept and what happens when a
// refresh fails.
#Storage: {
	storageTTL?:     string
	onStaleFailure?: string
}

// +kind=trigger
// +context=trigger-template
#Trigger: {
	#Base

	// watch is the objects the trigger watches; one of watch, poll and
	// schedule says what it reads.
	// +render=watch
	watch?: {...}
	// poll reads output on an interval, firing when it changes.
	// +render=poll
	poll?: {...}
	// schedule fires on a cron schedule.
	// +render=schedule
	schedule?: {...}
	// schema is the shape of output, which an action's properties read.
	// +render=schema
	schema?: {...}
	// fire is whether an event fires the trigger; it always does when unset.
	// +expr
	// +render=fire
	fire?: bool
	// output is what the trigger hands its actions, as context.data.
	// +render=output
	output?: _
}

// #TriggerAction is an action a trigger fires: what kube-trigger calls an
// ActionDefinition.
// +kind=action
// +context=action-template
#TriggerAction: {
	#Base

	// run is the action's program: the calls it makes when a trigger fires.
	// +render=run
	run?: #Program
}

// +kind=source
// +context=source-template
#Source: {
	#Base

	// schema is the shape of the source's output.
	// +template=schema
	// +written
	schema!: {...}
	// +template=storage
	storage?: #Storage
	// run computes output, which must match schema.
	// +render=run
	run?: #Program
}
