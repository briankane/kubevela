import "vela/definition"

// Objects is a component whose objects are given as properties: the first is
// the output and the rest are outputs, numbered from one. Each definition gives
// the objects param its type.
let Objects = definition.#Component & {
	params: objects: {}
	workload: {
		type: "autodetects.core.oam.dev"
		resource: {
			if params.objects.value != _|_ if len(params.objects.value) > 0 {
				params.objects.value[0]
			}
			...
		}
	}
	outputs: {
		if params.objects.value != _|_ for i, v in params.objects.value if i > 0 {
			"objects-\(i)": resource: v
		}
	}
}

"k8s-objects": Objects & {
	description: "K8s-objects allow users to specify raw K8s objects in properties"
	params: {
		objects: {type: [...{}], required: true}
		kstatus: {
			type: close({
				// +usage=Switch kstatus health on. Off by default here; a crate's auxiliary tiers have it on unless their kstatus block sets enabled: false.
				enabled: *false | bool
				// +usage=For kinds kstatus has no rules for, wait for Ready=True, Established=True or an observed generation that has caught up. kstatus otherwise calls such an object healthy before its controller has reported anything
				strict: *false | bool
				// +usage=Objects not checked. An entry matches an object when every field it sets matches: the output name (output, objects-1, ...), group, kind or name
				exclude?: [...{
					output?: string
					group?:  string
					kind?:   string
					name?:   string
				}]
			})
			optional:    true
			description: "Judge the objects' health with kstatus, the readiness rules kubectl and Flux use. Without it the component is healthy once its objects are applied"
		}
	}
	// Healthy once applied, unless the kstatus parameter switches kstatus on.
	status: {
		healthy: true
		if params.kstatus.value != _|_ {
			kstatus: params.kstatus.value
		}
	}
}

#K8sObject: {
	// +usage=The resource type for the Kubernetes objects
	resource?: string
	// +usage=The group name for the Kubernetes objects
	group?: string
	// +usage=If specified, fetch the Kubernetes objects with the name, exclusive to labelSelector
	name?: string
	// +usage=If specified, fetch the Kubernetes objects from the namespace. Otherwise, fetch from the application's namespace.
	namespace?: string
	// +usage=If specified, fetch the Kubernetes objects from the cluster. Otherwise, fetch from the local cluster.
	cluster?: string
	// +usage=If specified, fetch the Kubernetes objects according to the label selector, exclusive to name
	labelSelector?: [string]: string
	...
}

"ref-objects": Objects & {
	description: "Ref-objects allow users to specify ref objects to use. Notice that this component type have special handle logic."
	labels: "ui-hidden": "true"
	params: {
		objects: {type: [...#K8sObject], description: "If specified, application will fetch native Kubernetes objects according to the object description"}
		urls: {type: [...string], description: "If specified, the objects in the urls will be loaded."}
	}
	// A Deployment reports its replicas; anything else is healthy as it stands.
	status: {
		let out = context.output
		let deployment = out.apiVersion == "apps/v1" && out.kind == "Deployment"
		let ready = [if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]
		let updated = [if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]
		let replicas = [if out.status.replicas != _|_ {out.status.replicas}, 0][0]
		let observed = [if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]
		healthy: [
			if deployment {out.spec.replicas == ready && out.spec.replicas == updated && out.spec.replicas == replicas && observed >= out.metadata.generation},
			true,
		][0]
		message: [if deployment {"Ready:\(ready)/\(out.spec.replicas)"}, ""][0]
	}
}
