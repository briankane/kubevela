// The context registry: every field KubeVela's render context can carry, its
// type, and which call sites offer it.
//
// This file is the source of truth. Go reads it - it does not restate it. A
// surface's readable set is a CUE type here, so the types an expression is
// checked against at admission and the values it is evaluated against at render
// come from one declaration and cannot drift apart.
//
// Adding a field: put it in the group that describes when it exists, and it
// appears on every surface embedding that group. A field that is present in the
// render context but readable nowhere goes in `excluded` with a reason - the
// drift tests require every field to be in one place or the other, so a new one
// upstream forces a decision rather than being silently unavailable.

// #AppIdentity is what every call site knows: which Application, where, and at
// which revision.
#AppIdentity: {
	// +usage=The Application's name
	appName: string
	// +usage=The namespace being rendered for: the Application's, or the one a topology policy places the component in
	namespace: string
	// +usage=The Application's own namespace, wherever the component is placed
	appNamespace: string
	// +usage=Name of the current ApplicationRevision; empty before the first exists
	appRevision: string
	// +usage=Revision ordinal; 0 before the first revision exists
	appRevisionNum: int
	// +usage=Labels on the Application, read by key
	appLabels: [string]: string
	// +usage=Annotations on the Application, read by key
	appAnnotations: [string]: string
}

// #ClusterIdentity is the cluster a render is dispatched to.
//
// Kept separate from #DeliveryIdentity because the two are supplied by different
// mechanisms and a surface can have one without the other - a component gets its
// cluster per placement, while a policy is rendered once for the hub. Every
// surface that embeds this must genuinely assign it: it was briefly absent on
// the policy path, where it rendered "" while the component beside it in the
// same reconcile read "local". TestRenderedPolicySurfaceMatchesTheRender exists
// because of that, and an always-empty field fails it.
#ClusterIdentity: {
	// +usage=The cluster being rendered for
	cluster: string
}

// #DeliveryIdentity is what any render built from the appfile knows about how the
// Application is being delivered. Available even where no cluster is targeted.
#DeliveryIdentity: {
	// +usage=Version of the target cluster. A struct, so never a cache-key segment
	clusterVersion: {
		major:      string
		minor:      int
		gitVersion: string
		platform:   string
	}
	// +usage=The publish version, when set
	publishVersion: string
	// +usage=The workflow being executed, when set
	workflowName: string
}

// #TenancyIdentity is whose render it is. Always set, and empty outside a project. A policy whose properties are
// substituted while the appfile is built does not have it: whose the Application is has not been read by then.
#TenancyIdentity: {
	// +usage=The Tenant the Application's project belongs to
	tenant: {
		name: string
		// The Tenants above it, outermost first, and itself
		path: [...string]
		attributes: [string]: string
	}
	// +usage=The project the Application is in
	project: {
		name: string
		attributes: [string]: string
		environments: [string]: {
			namespace: string
			clusters: [...string]
		}
	}
}

// #ComponentIdentity is what a component or trait render knows about the
// component being rendered.
//
// componentName duplicates context.name in a component's own template, which is
// the point: `name` means the component there, the step in a workflow step, and
// the binding inside a source. A definition that wants the component asks for the
// component.
#ComponentIdentity: {
	// +usage=The component being rendered
	componentName: string
	// +usage=The component's definition type
	componentType: string
	// +usage=Name of the component revision
	revision: string
	// +usage=Replica key, set by the replication policy
	replicaKey: string
}

// #TraitIdentity is the trait being rendered. There is no traitName: a trait has
// no instance name in the API - spec.components[].traits[] carries only a type -
// and inventing one would repeat the context.name ambiguity this scheme removes.
#TraitIdentity: {
	// +usage=The trait's definition type
	traitType: string
}

// #StepIdentity is the workflow step being rendered.
#StepIdentity: {
	// +usage=The step being rendered
	stepName: string
	// +usage=The step's definition type
	stepType: string
}

// #StepRun is what the workflow engine sets as it runs a step, on top of the
// Application's context. There is no stepType: only the properties path pushes it.
#StepRun: {
	// +usage=The step being run
	stepName: string
	// +usage=The step's ID in the workflow status
	stepSessionID: string
}

// #PolicyIdentity is the policy instance being rendered.
#PolicyIdentity: {
	// +usage=The policy's name, from its spec.policies[] entry
	policyName: string
	// +usage=The policy's type
	policyType: string
}

// #PolicyRevisionIdentity is version metadata, available only where a policy
// renders through renderPolicyCUETemplate.
#PolicyRevisionIdentity: {
	policyRevisionName: string
	policyRevisionHash: string
	policyRevision:     int
}

// #PublishedContext is what an Application-scoped policy published via output.ctx,
// wrapped under `custom` by NewContext and carried into every render that follows.
//
// Two things make it unlike every other field. It is absent unless some policy
// set it, and its shape is whatever that policy chose - so it cannot be typed
// beyond `_`. Both are already handled rules rather than special cases: a read
// into an open region must assert its type (`& string`), and a read that may be
// absent must carry a default (`*... | fallback`). Using it needs both.
#PublishedContext: {
	// +usage=Data published by an Application-scoped policy's output.ctx. Absent
	// unless a policy set it, and unshaped - a read needs a type assertion and a default
	custom: _
}

// #OperationIdentity is what every step of an Operation knows about it.
#OperationIdentity: {
	// +usage=The Operation's name
	operationName: string
	// +usage=What the Operation acts on: Component, Application or None
	operationScope: string
	// +usage=The Operation's parameters, with their defaults filled in. Typed at admission by the template's own schema
	operationParams: {...}
	// +usage=When the Operation started, in RFC 3339
	startTime: string
	// +usage=The namespace the Operation is in
	namespace: string
}

// #OperationTarget is the component an Operation acts on, as it is in the step's cluster. It is read again before a step
// that follows another.
#OperationTarget: {
	// +usage=The component acted on
	componentName: string
	// +usage=The component's definition type
	componentType: string
	// +usage=The component's properties
	componentParams: {...}
	// +usage=The component's health in this cluster
	status: {
		healthy: bool
		message: string
		details: {...}
	}
	// +usage=The component's main object as it is now
	output: _
	// +usage=The component's other objects as they are now, by the name its template or trait gives them
	outputs: [string]: _
	// +usage=Replica key, set by the replication policy
	replicaKey: string
}

// #Event is what kube-trigger says of an event, by the kind of source that
// saw it.
#Event: {
	// +usage=The kind of source that saw the event: resource-watcher, cron, or a poll's or owner's kind
	sourceType?: string
	// +usage=What happened: the watch's type and cluster, a poll's changed key, or the cron's firing
	event?: _
	// +usage=The object or value the event is about
	data?: _
	// +usage=When the event happened, RFC 3339
	timestamp?: string
	// +usage=For a watch, the fields that changed since the object was last seen
	changed?: {...}
	// +usage=For a watch, the object as it was before
	old?: _
	// +usage=For a poll, the value it read the time before
	previous?: _
}

// labels name each surface in error messages, so a message says "application-
// scoped policy" rather than the key used to look it up.
//
// Both forms are declared because both are needed and neither is derivable:
// "policy" pluralises to "policies", and a message reads either "unavailable in
// workflow steps" or "not readable in workflow step properties" depending on
// what it is saying.
labels: {
	component:               "component"
	trait:                   "trait"
	workflowstep:            "workflow step"
	"workflowstep-template": "workflow step template"
	"composition-template":  "composition"
	"trigger-template":      "trigger template"
	"action-template":       "action"
	"source-template":       "source template"
	"policy-template":       "policy template"
	"policy-default":        "built-in policy"
	"policy-rendered":       "policy"
	"policy-app":            "application-scoped policy"
	operationComponent:      "step of an Operation on a component"
	operationApplication:    "step of an Operation on an Application"
	operationCluster:        "step of an Operation with no target"
	trigger:                 "trigger"
}

plurals: {
	component:               "components"
	trait:                   "traits"
	workflowstep:            "workflow steps"
	"workflowstep-template": "workflow step templates"
	"composition-template":  "compositions"
	"trigger-template":      "trigger templates"
	"action-template":       "actions"
	"source-template":       "source templates"
	"policy-template":       "policy templates"
	"policy-default":        "built-in policies"
	"policy-rendered":       "policies"
	"policy-app":            "application-scoped policies"
	operationComponent:      "steps of an Operation on a component"
	operationApplication:    "steps of an Operation on an Application"
	operationCluster:        "steps of an Operation with no target"
	trigger:                 "triggers"
}

// surfaces are the call sites. Each is the readable context at that point.
//
// `name` is declared per surface rather than in a group because it genuinely
// means something different at each: the component, the Application, the binding.
// That ambiguity is why the policy surfaces omit it and offer policyName instead.
surfaces: {
	// A ComponentDefinition or TraitDefinition template, and the property
	// expressions substituted immediately before it runs.
	component: {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#ClusterIdentity
		#ComponentIdentity
		#PublishedContext

		// +usage=The component being rendered
		name: string
	}
	// A trait renders against its component's context and adds its own type.
	trait: {
		surfaces.component
		#TraitIdentity
	}

	// A workflow step's properties, substituted before the engine sees them.
	workflowstep: {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#ClusterIdentity
		#PublishedContext
		#StepIdentity

		// +usage=The step being rendered
		name: string
	}

	// A PolicyDefinition with a CUE template, rendered through the same engine a
	// component uses (generatePolicyUnstructuredFromCUEModule). Its context is
	// component-shaped because it is built the same way - but no component
	// identity is pushed, and context.name is the policy. Its cluster is the hub:
	// the render happens once and Dispatch sends the result there.
	"policy-rendered": {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#ClusterIdentity
		#PublishedContext
		#PolicyIdentity

		// +usage=The policy being rendered
		name: string
	}

	// A built-in policy - topology, override and the rest - whose expressions are
	// substituted while the appfile is built, before any render. Narrower than the scoped path because it draws on the
	// Appfile alone - there is no cluster yet, and no policy revision metadata.
	"policy-default": {
		#AppIdentity
		#PolicyIdentity
	}

	// An Application-scoped policy, rendered by renderPolicyCUETemplate. It gets
	// revision metadata and clusterVersion, but no cluster: that render targets
	// no cluster at all.
	"policy-app": {
		#AppIdentity
		#PolicyIdentity
		#PolicyRevisionIdentity

		// A later scoped policy sees what an earlier one published:
		// storeAdditionalContextInCtx merges rather than replaces.
		#PublishedContext
		clusterVersion: {
			major:      string
			minor:      int
			gitVersion: string
			platform:   string
		}
	}

	// A step of an OperationTemplate whose attach.scope is None: its properties, if and forEach.items, substituted as the
	// step starts, in each cluster.
	operationCluster: {
		#OperationIdentity
		#TenancyIdentity
		#ClusterIdentity
	}
	// The same, where attach.scope is Application.
	operationApplication: {
		#OperationIdentity
		#AppIdentity
		#TenancyIdentity
		#ClusterIdentity
	}
	// The same, where attach.scope is Component.
	operationComponent: {
		surfaces.operationApplication
		#OperationTarget
	}

	// A trigger's source properties, resolved each reconcile once the appfile is
	// built, before the trigger is handed to the engine. Its cluster is the hub,
	// where a trigger watches and polls, and there is no delivery to read.
	trigger: {
		#AppIdentity
		#ClusterIdentity
	}
}

// templates are what a definition's template reads, where that is not any
// surface's context: not places a property expression is substituted, so
// they are neither offered for an expression nor valid for a source read.
templates: {
	// A WorkflowStepDefinition template, as the workflow engine runs it: the
	// Application's context (appfile.WorkflowContextData) with the running step
	// added. Unlike surfaces.workflowstep, a step's properties, context.name is the
	// Application, which is how that context is built, and there is no cluster:
	// a step is not placed the way a component is.
	"workflowstep-template": {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#PublishedContext
		#StepRun

		// +usage=The Application; read stepName for the step
		name: string
		// +usage=The pass of a forEach running the step: the item and its index. Set only inside a forEach
		each?: {
			item:  _
			index: int
			// The item's forEach.key, or its index when the loop has none.
			key: *"\(index)" | string
		}
	}

	// A composition's #apply, #read and #delete, as the composition engine
	// runs each for one part at one placement. Its status reads observed and
	// outputs alone.
	"composition-template": {
		// +usage=The part being run: the last segment of its path
		name: string
		// +usage=The part's path in the composition, its parent parts first
		path: string
		// +usage=The namespace of the placement the part runs at
		namespace: string
		// +usage=The cluster of the placement the part runs at
		cluster: string
		// +usage=The Application's name
		appName: string
		// +usage=The Application's namespace
		appNamespace: string
		// +usage=What the part has recorded of the outside system, by kind and id
		records: [...{
			kind: string
			id: {...}
			fields: {...}
		}]
		// +usage=Whether the part only observes, changing nothing
		observeOnly: bool
		// +usage=The key the part creates its object under, once it has one
		createKey?: string
		// +usage=What #read last kept of the outside system
		observed?: {...}
	}

	// A TriggerDefinition's template: its declaration (watch, poll or
	// schedule, and schema) reads the Application alone; fire and output read
	// the event too, once one happens.
	"trigger-template": {
		#Event

		// +usage=The Application whose trigger this is
		appName: string
		// +usage=The Application's namespace
		namespace: string
	}

	// A PolicyDefinition's template, as either render reads it: a policy that
	// renders resources (generatePolicyUnstructuredFromCUEModule) sees the
	// components' rendered resources, and an Application-scoped one
	// (renderPolicyCUETemplate) the Application's spec and its own revision.
	"policy-template": {
		#AppIdentity
		#TenancyIdentity
		#DeliveryIdentity
		#ClusterIdentity
		#PublishedContext
		#PolicyIdentity
		#PolicyRevisionIdentity

		// +usage=The policy being rendered
		name: string
		// +usage=Each component's rendered resources, by component name: ready, workload, and traits by type and resource
		artifacts: [string]: {...}
		// +usage=The Application's components, as its spec writes them; for an Application-scoped policy
		appComponents: [...{...}]
		// +usage=The Application's workflow, as its spec writes it; for an Application-scoped policy
		appWorkflow: _
		// +usage=The Application's policies, as its spec writes them; for an Application-scoped policy
		appPolicies: [...{...}]
	}

	// A SourceDefinition's template, as the source engine resolves it for one
	// binding: the Application and the cluster it is read for. The engine
	// passes only the fields the source's cache key covers.
	"source-template": {
		#AppIdentity
		#ClusterIdentity

		// +usage=The source's name in the Application
		name: string
	}

	// An ActionDefinition's template, as an Application's trigger fires it:
	// the event, and the Application it acts on.
	"action-template": {
		#Event

		// +usage=The Application the action acts on
		appName: string
		// +usage=The Application's namespace
		namespace: string
	}
}

// excluded are fields the render context carries that *no* surface offers, each
// with the reason. Being explicit is what makes the drift tests useful.
//
// A field available on some surfaces but not others does not belong here: the
// reason is derivable, and reporting "available on: component, trait" beats prose
// that has to be kept true by hand.
excluded: {
	// +reason=internal plumbing for source resolution, not user-facing context
	appSources: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceTypes: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceTemplates: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceSensitivePaths: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceNamespaces: _
	// +reason=internal plumbing for source resolution, not user-facing context
	appSourceCacheStore: _
	// +reason=internal plumbing for source resolution, not user-facing context
	sourceResolutionStatuses: _
	// +reason=an app-wide list; readable in principle but not yet typed here
	components: _
	// +reason=an app-wide list; readable in principle but not yet typed here
	appComponents: _
	// +reason=an app-wide list; readable in principle but not yet typed here
	appPolicies: _
	// +reason=an app-wide object; readable in principle but not yet typed here
	appWorkflow: _
	// +reason=produced by the render, so it does not exist when properties are substituted
	outputSecretName: _
	// +reason=the properties being substituted; reading them from within is circular
	parameter: _
	// +reason=empty but in a Tenant's plane set up on a destination, whose own expressions are resolved first
	destination: _
	// +reason=the workflow engine's trace span for one reconcile, for its own tracing
	spanID: _
}
