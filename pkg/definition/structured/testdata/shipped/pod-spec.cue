import (
	"list"
	"strings"
	"vela/definition"
)

// A trait patching the pod template of the common pod-owning workloads, which
// restarts their pods.
let PodTrait = definition.#Trait & {
	podDisruptive: true
	appliesTo: *["deployments.apps", "statefulsets.apps", "daemonsets.apps", "jobs.batch"] | [...string]
}

#LabelSelector: {
	matchLabels?: [string]: string
	matchExpressions?: [...{
		key:      string
		operator: *"In" | "NotIn" | "Exists" | "DoesNotExist"
		values?: [...string]
	}]
}

#SecurityProfile: {
	type: "RuntimeDefault" | "Unconfined" | "Localhost"
	// +usage:  localhostProfile is required when type is 'Localhost'
	localhostProfile?: string
}

podsecuritycontext: PodTrait & {
	description: "Adds security context to the pod spec in path 'spec.template.spec.securityContext'."
	params: {
		appArmorProfile: {type: #SecurityProfile, description: "Specify the AppArmor profile for the pod"}
		fsGroup: type:    int
		runAsGroup: type: int
		runAsUser: {type: int, description: "Specify the UID to run the entrypoint of the container process"}
		runAsNonRoot: {type: bool, default: true, description: "Specify if the container runs as a non-root user"}
		seccompProfile: {type: #SecurityProfile, description: "Specify the seccomp profile for the pod"}
	}
	patch: spec: template: spec: securityContext: {
		for k, p in params if p.value != _|_ {(k): p.value}
	}
}

topologyspreadconstraints: PodTrait & {
	description: "Add topology spread constraints hooks for every container of K8s pod for your workload which follows the pod spec in path 'spec.template'."
	params: constraints: {
		required: true
		type: [...{
			// +usage=Describe the degree to which Pods may be unevenly distributed
			maxSkew: int
			// +usage=Specify the key of node labels
			topologyKey: string
			// +usage=Indicate how to deal with a Pod if it doesn't satisfy the spread constraint
			whenUnsatisfiable: *"DoNotSchedule" | "ScheduleAnyway"
			// +usage=labelSelector to find matching Pods
			labelSelector: #LabelSelector
			// +usage=Indicate a minimum number of eligible domains
			minDomains?: int
			// +usage=A list of pod label keys to select the pods over which spreading will be calculated
			matchLabelKeys?: [...string]
			// +usage=Indicate how we will treat Pod's nodeAffinity/nodeSelector when calculating pod topology spread skew
			nodeAffinityPolicy?: *"Honor" | "Ignore"
			// +usage=Indicate how we will treat node taints when calculating pod topology spread skew
			nodeTaintsPolicy?: *"Honor" | "Ignore"
		}]
	}
	patch: spec: template: spec: topologySpreadConstraints: [for v in params.constraints.value {
		maxSkew:           v.maxSkew
		topologyKey:       v.topologyKey
		whenUnsatisfiable: v.whenUnsatisfiable
		labelSelector:     v.labelSelector
		for k in ["nodeAffinityPolicy", "nodeTaintsPolicy", "minDomains", "matchLabelKeys"] if v[k] != _|_ {(k): v[k]}
	}]
}

#PodAffinityTerm: {
	labelSelector?: #LabelSelector
	namespace?:     string
	namespaces?: [...string]
	topologyKey:        string
	namespaceSelector?: #LabelSelector
}

// Pod affinity or anti-affinity rules, as the trait takes them.
#PodAffinityRules: {
	required?: [...#PodAffinityTerm]
	preferred?: [...{
		weight:          int & >=1 & <=100
		podAffinityTerm: #PodAffinityTerm
	}]
}

#NodeSelectorReq: {
	key:      string
	operator: *"In" | "NotIn" | "Exists" | "DoesNotExist" | "Gt" | "Lt"
	values?: [...string]
}

#NodeSelectorTerm: {
	matchExpressions?: [...#NodeSelectorReq]
	matchFields?: [...#NodeSelectorReq]
}

// Named type so SDK gen-api emits AffinityRules, not Affinity (which would clash with the Affinity() constructor).
#AffinityRules: {
	nodeAffinity?: {...}
	podAffinity?: {...}
	podAntiAffinity?: {...}
}

// Namespace helpers are k8s-objects named *-ns / *-namespace (addon
// convention). A webservice named backend-ns is not skipped. raw is skipped.
#SkipScheduling: {
	name: string
	type: string
	skip: type == "raw" || (type == "k8s-objects" && (strings.HasSuffix(name, "-ns") || strings.HasSuffix(name, "-namespace")))
}

// The pod affinity rules in Kubernetes' spelling.
#PodAffinity: {
	#rules: #PodAffinityRules
	if #rules.required != _|_ {
		requiredDuringSchedulingIgnoredDuringExecution: [for k in #rules.required {
			for f in ["labelSelector", "namespace", "namespaces"] if k[f] != _|_ {(f): k[f]}
			topologyKey: k.topologyKey
			if k.namespaceSelector != _|_ {
				namespaceSelector: k.namespaceSelector
			}
		}]
	}
	if #rules.preferred != _|_ {
		preferredDuringSchedulingIgnoredDuringExecution: [for k in #rules.preferred {
			weight:          k.weight
			podAffinityTerm: k.podAffinityTerm
		}]
	}
}

affinity: definition.#Trait & {
	description: "Universal pod scheduling trait (nodeSelector, affinity, tolerations, …). Patches workloads with spec.template, helmchart chart resources, and when the component output is an Application (type: addon / type: crate) upserts itself onto that Application's components and overlays auxiliary controller Deployments. Trait fields overlay any values already present."
	labels: "ui-hidden": "true"
	podDisruptive: true
	// "*" so helmchart, type: addon, and type: crate (Application primary) can carry the trait.
	appliesTo: ["*"]

	params: {
		nodeSelector: {type: [string]: string, description: "Standard Kubernetes nodeSelector; overlays any existing nodeSelector (e.g. from Helm values)"}
		affinity: {type: #AffinityRules, description: "Raw Kubernetes affinity object. When set, used as-is and takes precedence over the wrapped podAffinity/podAntiAffinity/nodeAffinity fields below."}
		podAffinity: {type: #PodAffinityRules, description: "Specify the pod affinity scheduling rules (ignored when affinity is set)"}
		podAntiAffinity: {type: #PodAffinityRules, description: "Specify the pod anti-affinity scheduling rules (ignored when affinity is set)"}
		nodeAffinity: {
			description: "Specify the node affinity scheduling rules (ignored when affinity is set)"
			type: {
				required?: {
					nodeSelectorTerms: [...#NodeSelectorTerm]
				}
				preferred?: [...{
					weight:     int & >=1 & <=100
					preference: #NodeSelectorTerm
				}]
			}
		}
		tolerations: {
			description: "Standard Kubernetes tolerations; overlays any existing tolerations"
			type: [...{
				key?:      string
				operator?: *"Equal" | "Exists"
				value?:    string
				effect?:   "NoSchedule" | "PreferNoSchedule" | "NoExecute"
				// +usage=Specify the period of time the toleration
				tolerationSeconds?: int
			}]
		}
		schedulerName: {type: string, description: "Name of the scheduler to use"}
		priorityClassName: {type: string, description: "PriorityClass name for the pod"}
		topologySpreadConstraints: {
			description: "Standard Kubernetes topologySpreadConstraints; overlays any existing constraints"
			type: [...{
				// Kubernetes rejects maxSkew < 1
				maxSkew:           int & >=1
				topologyKey:       string
				whenUnsatisfiable: *"DoNotSchedule" | "ScheduleAnyway"
				labelSelector?:    #LabelSelector
				// Kubernetes rejects minDomains < 1; only meaningful with DoNotSchedule
				minDomains?: int & >=1
				matchLabelKeys?: [...string]
				nodeAffinityPolicy?: *"Honor" | "Ignore"
				nodeTaintsPolicy?:   *"Honor" | "Ignore"
			}]
		}
	}

	// The parameters the author set, which pass to the pod spec as they are.
	let given = {for k, p in params if p.value != _|_ {(k): p.value}}
	let passed = ["nodeSelector", "affinity", "schedulerName", "priorityClassName", "topologySpreadConstraints"]

	// Shared PodSpec scheduling fields. Applied to the primary workload via patch
	// and to every auxiliary with a pod template via patchOutputs (helmchart
	// helm-resource-N, etc.). Trait fields overlay chart values / prior specs.
	let podSpec = {
		for k in passed if given[k] != _|_ {(k): given[k]}
		if given.affinity == _|_ {
			if given.podAffinity != _|_ {
				affinity: podAffinity: #PodAffinity & {#rules: given.podAffinity}
			}
			if given.podAntiAffinity != _|_ {
				affinity: podAntiAffinity: #PodAffinity & {#rules: given.podAntiAffinity}
			}
			if given.nodeAffinity != _|_ {
				affinity: nodeAffinity: {
					if given.nodeAffinity.required != _|_ {
						requiredDuringSchedulingIgnoredDuringExecution: nodeSelectorTerms: [
							for k in given.nodeAffinity.required.nodeSelectorTerms {
								for f in ["matchExpressions", "matchFields"] if k[f] != _|_ {(f): k[f]}
							}]
					}
					if given.nodeAffinity.preferred != _|_ {
						preferredDuringSchedulingIgnoredDuringExecution: [
							for k in given.nodeAffinity.preferred {
								weight:     k.weight
								preference: k.preference
							}]
					}
				}
			}
		}
		if given.tolerations != _|_ {
			tolerations: [for k in given.tolerations {
				for f in ["key", "effect", "value", "tolerationSeconds"] if k[f] != _|_ {(f): k[f]}
				if k.operator != _|_ {
					operator: "\(k.operator)"
				}
				if k.operator == _|_ {
					operator: "Equal"
				}
			}]
		}
	}

	// PodSpec scheduling keys the trait may overlay; dropped from an embedded
	// object before podSpec is applied so CUE does not conflict with prior values.
	let schedKeys = ["nodeSelector", "affinity", "tolerations", "schedulerName", "priorityClassName", "topologySpreadConstraints"]

	// A pod spec with the scheduling keys replaced by the trait's.
	let scheduled = {
		#spec: {...}
		for k, v in #spec if !list.Contains(schedKeys, k) {(k): v}
		podSpec
	}

	// For Application outputs (type: addon / type: crate):
	// 1) upsert this affinity trait onto each non-skipped component so child
	//    workloads (webservice, helmchart, nested crate, …) honor it;
	// 2) overlay PodSpec fields onto any k8s-objects that already embed a
	//    pod template (crate aux controllers).
	let scheduleAppComponents = {
		components: _
		out: [
			for c in components {
				if (#SkipScheduling & {name: c.name, type: c.type}).skip {
					c
				}
				if !(#SkipScheduling & {name: c.name, type: c.type}).skip {
					{
						// Preserve every ApplicationComponent field; only replace
						// traits and (when present) properties.objects.
						for k, v in c if k != "traits" && k != "properties" {(k): v}
						if c.properties != _|_ {
							properties: {
								for k, v in c.properties if k != "objects" {(k): v}
								if c.properties.objects != _|_ {
									objects: [
										for o in c.properties.objects {
											if o.spec != _|_ && o.spec.template != _|_ && o.spec.template.spec != _|_ {
												{
													for k, v in o if k != "spec" {(k): v}
													spec: {
														for k, v in o.spec if k != "template" {(k): v}
														template: {
															for k, v in o.spec.template if k != "spec" {(k): v}
															spec: scheduled & {#spec: o.spec.template.spec}
														}
													}
												}
											}
											if o.spec != _|_ && o.spec.jobTemplate != _|_ && o.spec.jobTemplate.spec != _|_ && o.spec.jobTemplate.spec.template != _|_ && o.spec.jobTemplate.spec.template.spec != _|_ {
												{
													for k, v in o if k != "spec" {(k): v}
													spec: {
														for k, v in o.spec if k != "jobTemplate" {(k): v}
														jobTemplate: {
															for k, v in o.spec.jobTemplate if k != "spec" {(k): v}
															spec: {
																for k, v in o.spec.jobTemplate.spec if k != "template" {(k): v}
																template: {
																	for k, v in o.spec.jobTemplate.spec.template if k != "spec" {(k): v}
																	spec: scheduled & {#spec: o.spec.jobTemplate.spec.template.spec}
																}
															}
														}
													}
												}
											}
											if (o.spec == _|_ || o.spec.template == _|_ || o.spec.template.spec == _|_) && (o.spec == _|_ || o.spec.jobTemplate == _|_ || o.spec.jobTemplate.spec == _|_ || o.spec.jobTemplate.spec.template == _|_ || o.spec.jobTemplate.spec.template.spec == _|_) {
												o
											}
										},
									]
								}
							}
						}
						traits: list.Concat([
							[if c.traits != _|_ for t in c.traits if t.type != "affinity" && t.type != "scheduling" {t}],
							// Trait properties copied onto owned Application components (same
							// fields the author set on this trait). Child components then apply
							// scheduling when they render (webservice, helmchart, type: crate, …).
							[{type: "affinity", properties: given}],
						])
					}
				}
			},
		]
	}

	// Trait fields overlay chart values / prior specs (author intent wins).
	// +patchStrategy=jsonMergePatch
	patch: {
		if context.output.spec != _|_ && context.output.spec.template != _|_ {
			spec: template: spec: podSpec
		}
		if context.output.spec != _|_ && context.output.spec.jobTemplate != _|_ && context.output.spec.jobTemplate.spec != _|_ && context.output.spec.jobTemplate.spec.template != _|_ {
			spec: jobTemplate: spec: template: spec: podSpec
		}

		// type: crate (and inline crates as k8s-objects) render an Application.
		if context.output.kind == "Application" && context.output.spec != _|_ && context.output.spec.components != _|_ {
			spec: components: (scheduleAppComponents & {components: context.output.spec.components}).out
		}
	}

	// Overlay the same fields onto every auxiliary that has a pod template
	// (helmchart chart resources, CronJobs) and onto Application auxiliaries (rare).
	// Named keys must match context.outputs.
	// +patchStrategy=jsonMergePatch
	patchOutputs: {
		for name, o in context.outputs {
			if o.spec != _|_ && o.spec.template != _|_ {
				(name): spec: template: spec: podSpec
			}
			if o.spec != _|_ && o.spec.jobTemplate != _|_ && o.spec.jobTemplate.spec != _|_ && o.spec.jobTemplate.spec.template != _|_ {
				(name): spec: jobTemplate: spec: template: spec: podSpec
			}
			if o.kind == "Application" && o.spec != _|_ && o.spec.components != _|_ {
				(name): spec: components: (scheduleAppComponents & {components: o.spec.components}).out
			}
		}
	}
}

#Size: =~"^([1-9][0-9]{0,63})(E|P|T|G|M|K|Ei|Pi|Ti|Gi|Mi|Ki)$"

// A data source for a PVC.
#VolumeSource: {
	name:     string
	kind:     string
	apiGroup: string
}

// Keys of a ConfigMap or Secret projected into the volume.
#Items: [...{
	key:  string
	path: string
	mode: *511 | int
}]

storage: PodTrait & {
	description: "Add storages on K8s pod for your workload which follows the pod spec in path 'spec.template'."
	params: {
		pvc: {
			description: "Declare pvc type storage"
			type: [...{
				name:      string
				mountOnly: *false | bool
				mountPath: string
				// +ui:advanced
				subPath?: string
				// +ui:advanced
				volumeMode: *"Filesystem" | string
				// +ui:advanced
				volumeName?: string
				accessModes: *["ReadWriteOnce"] | [...string]
				storageClassName?: string
				resources?: {
					requests: storage: #Size
					limits?: storage:  #Size
				}
				// +ui:advanced
				dataSourceRef?: #VolumeSource
				// +ui:advanced
				dataSource?: #VolumeSource
				// +ui:advanced
				selector?: {
					matchLabels?: [string]: string
					matchExpressions?: [...{
						key:      string
						operator: string
						values?: [...string]
					}]
				}
			}]
		}
		configMap: {
			description: "Declare config map type storage"
			type: [...{
				name:      string
				mountOnly: *false | bool
				mountToEnv?: {
					envName:      string
					configMapKey: string
				}
				mountToEnvs?: [...{
					envName:      string
					configMapKey: string
				}]
				mountPath?: string
				// +ui:advanced
				subPath?: string
				// +ui:advanced
				defaultMode: *420 | int
				// +ui:advanced
				readOnly: *false | bool
				data?: {...}
				// +ui:advanced
				items?: #Items
			}]
		}
		secret: {
			description: "Declare secret type storage"
			type: [...{
				name:      string
				mountOnly: *false | bool
				mountToEnv?: {
					envName:   string
					secretKey: string
				}
				mountToEnvs?: [...{
					envName:   string
					secretKey: string
				}]
				mountPath: string
				// +ui:advanced
				subPath?: string
				// +ui:advanced
				defaultMode: *420 | int
				// +ui:advanced
				readOnly: *false | bool
				stringData?: {...}
				data?: {...}
				// +ui:advanced
				items?: #Items
			}]
		}
		emptyDir: {
			description: "Declare empty dir type storage"
			type: [...{
				name:      string
				mountPath: string
				subPath?:  string
				medium:    *"" | "Memory"
			}]
		}
		hostPath: {
			description: "Declare host path type storage"
			type: [...{
				name:      string
				path:      string
				mountPath: string
				type:      *"Directory" | "DirectoryOrCreate" | "FileOrCreate" | "File" | "Socket" | "CharDevice" | "BlockDevice"
			}]
		}
	}

	let pvcs = [if params.pvc.value != _|_ {params.pvc.value}, []][0]
	let configMaps = [if params.configMap.value != _|_ {params.configMap.value}, []][0]
	let secrets = [if params.secret.value != _|_ {params.secret.value}, []][0]
	let emptyDirs = [if params.emptyDir.value != _|_ {params.emptyDir.value}, []][0]
	let hostPaths = [if params.hostPath.value != _|_ {params.hostPath.value}, []][0]

	let vols = list.Concat([
		[for v in pvcs {name: "pvc-" + v.name, persistentVolumeClaim: claimName: v.name}],
		[for v in configMaps if v.mountPath != _|_ {
			name: "configmap-" + v.name
			configMap: {
				defaultMode: v.defaultMode
				name:        v.name
				if v.items != _|_ {
					items: v.items
				}
			}
		}],
		[for v in secrets if v.mountPath != _|_ {
			name: "secret-" + v.name
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.name
				if v.items != _|_ {
					items: v.items
				}
			}
		}],
		[for v in emptyDirs {name: "emptydir-" + v.name, emptyDir: medium: v.medium}],
		[for v in hostPaths {name: "hostpath-" + v.name, hostPath: {path: v.path, type: v.type}}],
	])

	// A mount of the volume named prefix + v.name, read-only if v asks for it.
	let mountOf = {
		#prefix: string
		#v: {...}
		name:      #prefix + #v.name
		mountPath: #v.mountPath
		if #v.subPath != _|_ {
			subPath: #v.subPath
		}
		if #v.readOnly != _|_ if #v.readOnly {
			readOnly: true
		}
	}

	let mounts = list.Concat([
		[for v in pvcs if v.volumeMode == "Filesystem" {mountOf & {#prefix: "pvc-", #v: v}}],
		[for v in configMaps if v.mountPath != _|_ {mountOf & {#prefix: "configmap-", #v: v}}],
		[for v in secrets if v.mountPath != _|_ {mountOf & {#prefix: "secret-", #v: v}}],
		[for v in emptyDirs {mountOf & {#prefix: "emptydir-", #v: v}}],
		[for v in hostPaths {name: "hostpath-" + v.name, mountPath: v.mountPath}],
	])

	// Each key fed to an environment variable, as [name, source, key].
	let envKeys = list.Concat([
		[for v in configMaps if v.mountToEnv != _|_ {[v.mountToEnv.envName, "configMapKeyRef", v.name, v.mountToEnv.configMapKey]}],
		[for v in configMaps if v.mountToEnvs != _|_ for k in v.mountToEnvs {[k.envName, "configMapKeyRef", v.name, k.configMapKey]}],
		[for v in secrets if v.mountToEnv != _|_ {[v.mountToEnv.envName, "secretKeyRef", v.name, v.mountToEnv.secretKey]}],
		[for v in secrets if v.mountToEnvs != _|_ for k in v.mountToEnvs {[k.envName, "secretKeyRef", v.name, k.secretKey]}],
	])

	let devices = [for v in pvcs if v.volumeMode == "Block" {
		name:       "pvc-" + v.name
		devicePath: v.mountPath
		if v.subPath != _|_ {
			subPath: v.subPath
		}
	}]

	patch: spec: template: spec: {
		// +patchKey=name
		volumes: [for i, v in vols if !list.Contains([for w in list.Slice(vols, 0, i) {w.name}], v.name) {v}]

		containers: [{
			// +patchKey=name
			// +patchStrategy=retainKeys
			env: [for e in envKeys {name: e[0], valueFrom: (e[1]): {name: e[2], key: e[3]}}]
			// +patchKey=name
			volumeDevices: devices
			// +patchKey=name
			volumeMounts: mounts
		}, ...]
	}

	outputs: {
		for v in pvcs if v.mountOnly == false {
			"pvc-\(v.name)": resource: {
				apiVersion: "v1"
				kind:       "PersistentVolumeClaim"
				metadata: name: v.name
				spec: {
					accessModes: v.accessModes
					volumeMode:  v.volumeMode
					for k in ["volumeName", "storageClassName", "dataSourceRef", "dataSource", "selector"] if v[k] != _|_ {(k): v[k]}
					resources: requests: storage: [if v.resources.requests.storage != _|_ {v.resources.requests.storage}, "8Gi"][0]
					if v.resources.limits.storage != _|_ {
						resources: limits: storage: v.resources.limits.storage
					}
				}
			}
		}
		for v in configMaps if v.mountOnly == false {
			"configmap-\(v.name)": resource: {
				apiVersion: "v1"
				kind:       "ConfigMap"
				metadata: name: v.name
				if v.data != _|_ {
					data: v.data
				}
			}
		}
		for v in secrets if v.mountOnly == false {
			"secret-\(v.name)": resource: {
				apiVersion: "v1"
				kind:       "Secret"
				metadata: name: v.name
				for k in ["data", "stringData"] if v[k] != _|_ {(k): v[k]}
			}
		}
	}
}
