package workloads

import (
	"vela/definition"
)

// _Pod: the pod template every workload wraps.

// _Pod is a workload whose resource carries _pod, the pod template.
_Pod: definition.#Component & {
	params: #PodParams

	let vm = params.volumeMounts.value
	let mounts = [
		for kind in ["pvc", "configMap", "secret", "emptyDir", "hostPath"] if vm != _|_ if vm[kind] != _|_ for v in vm[kind] {
			mountPath: v.mountPath
			if v.subPath != _|_ {
				subPath: v.subPath
			}
			if v.readOnly != _|_ {
				readOnly: v.readOnly
			}
			if v.mountPropagation != _|_ {
				mountPropagation: v.mountPropagation
			}
			name: v.name
		},
	]
	let volumesList = [
		if vm != _|_ if vm.pvc != _|_ for v in vm.pvc {
			name: v.name
			persistentVolumeClaim: claimName: v.claimName
		},
		if vm != _|_ if vm.configMap != _|_ for v in vm.configMap {
			name: v.name
			configMap: {
				defaultMode: v.defaultMode
				name:        v.cmName
				if v.items != _|_ {
					items: v.items
				}
			}
		},
		if vm != _|_ if vm.secret != _|_ for v in vm.secret {
			name: v.name
			secret: {
				defaultMode: v.defaultMode
				secretName:  v.secretName
				if v.items != _|_ {
					items: v.items
				}
			}
		},
		if vm != _|_ if vm.emptyDir != _|_ for v in vm.emptyDir {
			name: v.name
			emptyDir: medium: v.medium
		},
		if vm != _|_ if vm.hostPath != _|_ for v in vm.hostPath {
			name: v.name
			hostPath: path: v.path
		},
	]

	// The first volume of each name wins.
	let podVolumes = [
		for i, vi in volumesList if len([for j, vj in volumesList if j < i && vj.name == vi.name {vj}]) == 0 {vi},
	]
	let legacy = params.volumes.value != _|_ && params.volumeMounts.value == _|_

	_pod: {
		metadata: {
			labels: {
				if params.labels.value != _|_ {
					params.labels.value
				}
				"app.oam.dev/name":      context.appName
				"app.oam.dev/component": context.name
			}
			if params.annotations.value != _|_ {
				annotations: params.annotations.value
			}
		}
		spec: {
			containers: [{
				name:  context.name
				image: params.image.value
				if params.imagePullPolicy.value != _|_ {
					imagePullPolicy: params.imagePullPolicy.value
				}
				if params.cmd.value != _|_ {
					command: params.cmd.value
				}
				if params.env.value != _|_ {
					env: params.env.value
				}

				// limit, where a workload declares it, raises the limit above the request.
				if params.cpu.value != _|_ {
					resources: {
						requests: cpu: params.cpu.value
						limits: cpu: [if params.limit.value.cpu != _|_ {params.limit.value.cpu}, params.cpu.value][0]
					}
				}
				if params.memory.value != _|_ {
					resources: {
						requests: memory: params.memory.value
						limits: memory: [if params.limit.value.memory != _|_ {params.limit.value.memory}, params.memory.value][0]
					}
				}
				if legacy {
					volumeMounts: [for v in params.volumes.value {mountPath: v.mountPath, name: v.name}]
				}
				if params.volumeMounts.value != _|_ {
					volumeMounts: mounts
				}
				if params.livenessProbe.value != _|_ {
					livenessProbe: params.livenessProbe.value
				}
				if params.readinessProbe.value != _|_ {
					readinessProbe: params.readinessProbe.value
				}
			}]
			if params.imagePullSecrets.value != _|_ {
				imagePullSecrets: [for v in params.imagePullSecrets.value {name: v}]
			}
			if legacy {
				volumes: [for v in params.volumes.value {
					name: v.name
					if v.type == "pvc" {
						persistentVolumeClaim: claimName: v.claimName
					}
					if v.type == "configMap" {
						configMap: {
							defaultMode: v.defaultMode
							name:        v.cmName
							if v.items != _|_ {
								items: v.items
							}
						}
					}
					if v.type == "secret" {
						secret: {
							defaultMode: v.defaultMode
							secretName:  v.secretName
							if v.items != _|_ {
								items: v.items
							}
						}
					}
					if v.type == "emptyDir" {
						emptyDir: medium: v.medium
					}
				}]
			}
			if params.volumeMounts.value != _|_ {
				volumes: podVolumes
			}
		}
	}
}
