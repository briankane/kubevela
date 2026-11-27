import "vela/definition"

worker: definition.#Component & {
	description: "Describes long-running, scalable, containerized services that running at backend. They do NOT have network endpoint to receive external network traffic."
	labels: "ui-hidden": "true"

	params: {
		image: {type: string, required: true, short: "i", description: "Which image would you like to use for your service"}
		imagePullPolicy: {type: string, description: "Specify image pull policy for your service"}
		imagePullSecrets: {type: [...string], description: "Specify image pull secrets for your service"}
		cmd: {type: [...string], description: "Commands to run in the container"}
		env: {
			description: "Define arguments by using environment variables"
			type: [...{
				// +usage=Environment variable name
				name: string
				// +usage=The value of the environment variable
				value?: string
				// +usage=Specifies a source the value of this var should come from
				valueFrom?: {
					// +usage=Selects a field of the pod, such as metadata.name or status.podIP
					fieldRef?: {
						// +usage=Path of the field to select, such as metadata.namespace
						fieldPath: string
						// +usage=Version of the schema the fieldPath is written in, v1 by default
						apiVersion?: string
					}
					// +usage=Selects a resource limit or request of a container, such as limits.memory
					resourceFieldRef?: {
						// +usage=The resource to select, such as limits.cpu or requests.memory
						resource: string
						// +usage=Container to read the resource from, this container by default
						containerName?: string
						// +usage=Unit the value is expressed in, such as 1Mi, 1 by default
						divisor?: string | int
					}
					// +usage=Selects a key of a secret in the pod's namespace
					secretKeyRef?: {
						// +usage=The name of the secret in the pod's namespace to select from
						name: string
						// +usage=The key of the secret to select from. Must be a valid secret key
						key: string
					}
					// +usage=Selects a key of a config map in the pod's namespace
					configMapKeyRef?: {
						// +usage=The name of the config map in the pod's namespace to select from
						name: string
						// +usage=The key of the config map to select from. Must be a valid secret key
						key: string
					}
				}
			}]
		}
		cpu: {type: string, description: "Number of CPU units for the service, like `0.5` (0.5 CPU core), `1` (1 CPU core)"}
		memory: {type: string, description: "Specifies the attributes of the memory resource required for the container."}
		volumeMounts: type: {
			// +usage=Mount PVC type volume
			pvc?: [...{
				name:      string
				mountPath: string
				// +usage=The name of the PVC
				claimName: string
			}]
			// +usage=Mount ConfigMap type volume
			configMap?: [...{
				name:        string
				mountPath:   string
				defaultMode: *420 | int
				cmName:      string
				items?: [...{
					key:  string
					path: string
					mode: *511 | int
				}]
			}]
			// +usage=Mount Secret type volume
			secret?: [...{
				name:        string
				mountPath:   string
				defaultMode: *420 | int
				secretName:  string
				items?: [...{
					key:  string
					path: string
					mode: *511 | int
				}]
			}]
			// +usage=Mount EmptyDir type volume
			emptyDir?: [...{
				name:      string
				mountPath: string
				medium:    *"" | "Memory"
			}]
			// +usage=Mount HostPath type volume
			hostPath?: [...{
				name:      string
				mountPath: string
				path:      string
			}]
		}
		volumes: {
			description: "Deprecated field, use volumeMounts instead."
			type: [...{
				name:      string
				mountPath: string
				// +usage=Specify volume type, options: "pvc","configMap","secret","emptyDir", default to emptyDir
				type: *"emptyDir" | "pvc" | "configMap" | "secret"
				if type == "pvc" {
					claimName: string
				}
				if type == "configMap" {
					defaultMode: *420 | int
					cmName:      string
					items?: [...{
						key:  string
						path: string
						mode: *511 | int
					}]
				}
				if type == "secret" {
					defaultMode: *420 | int
					secretName:  string
					items?: [...{
						key:  string
						path: string
						mode: *511 | int
					}]
				}
				if type == "emptyDir" {
					medium: *"" | "Memory"
				}
			}]
		}
		livenessProbe: {type: #HealthProbe, description: "Instructions for assessing whether the container is alive."}
		readinessProbe: {type: #HealthProbe, description: "Instructions for assessing whether the container is in a suitable state to serve traffic."}
	}

	status: {
		let out = context.output
		let ready = [if out.status.readyReplicas != _|_ {out.status.readyReplicas}, 0][0]
		let updated = [if out.status.updatedReplicas != _|_ {out.status.updatedReplicas}, 0][0]
		let replicas = [if out.status.replicas != _|_ {out.status.replicas}, 0][0]
		let observed = [if out.status.observedGeneration != _|_ {out.status.observedGeneration}, 0][0]
		healthy: out.spec.replicas == ready && out.spec.replicas == updated && out.spec.replicas == replicas && observed >= out.metadata.generation
		message: "Ready:\(ready)/\(out.spec.replicas)"
	}

	let mountsArray = [
		if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
			{
				mountPath: v.mountPath
				if v.subPath != _|_ {
					subPath: v.subPath
				}
				name: v.name
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
			{
				mountPath: v.mountPath
				if v.subPath != _|_ {
					subPath: v.subPath
				}
				name: v.name
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
			{
				mountPath: v.mountPath
				if v.subPath != _|_ {
					subPath: v.subPath
				}
				name: v.name
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
			{
				mountPath: v.mountPath
				if v.subPath != _|_ {
					subPath: v.subPath
				}
				name: v.name
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
			{
				mountPath: v.mountPath
				if v.subPath != _|_ {
					subPath: v.subPath
				}
				name: v.name
			}
		},
	]

	let volumesList = [
		if params.volumeMounts.value != _|_ && params.volumeMounts.value.pvc != _|_ for v in params.volumeMounts.value.pvc {
			{
				name: v.name
				persistentVolumeClaim: claimName: v.claimName
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.configMap != _|_ for v in params.volumeMounts.value.configMap {
			{
				name: v.name
				configMap: {
					defaultMode: v.defaultMode
					name:        v.cmName
					if v.items != _|_ {
						items: v.items
					}
				}
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.secret != _|_ for v in params.volumeMounts.value.secret {
			{
				name: v.name
				secret: {
					defaultMode: v.defaultMode
					secretName:  v.secretName
					if v.items != _|_ {
						items: v.items
					}
				}
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.emptyDir != _|_ for v in params.volumeMounts.value.emptyDir {
			{
				name: v.name
				emptyDir: medium: v.medium
			}
		},

		if params.volumeMounts.value != _|_ && params.volumeMounts.value.hostPath != _|_ for v in params.volumeMounts.value.hostPath {
			{
				name: v.name
				hostPath: {
					path: v.path
				}
			}
		},
	]

	let deDupVolumesArray = [
		for val in [
			for i, vi in volumesList {
				for j, vj in volumesList if j < i && vi.name == vj.name {
					_ignore: true
				}
				vi
			},
		] if val._ignore == _|_ {
			val
		},
	]

	workload: {
		type: "deployments.apps"
		resource: {
			apiVersion: "apps/v1"
			kind:       "Deployment"
			spec: {
				selector: matchLabels: "app.oam.dev/component": context.name

				template: {
					metadata: {
						labels: {
							"app.oam.dev/name":      context.appName
							"app.oam.dev/component": context.name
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

							if params.cpu.value != _|_ {
								resources: {
									limits: cpu:   params.cpu.value
									requests: cpu: params.cpu.value
								}
							}

							if params.memory.value != _|_ {
								resources: {
									limits: memory:   params.memory.value
									requests: memory: params.memory.value
								}
							}

							if params.volumes.value != _|_ && params.volumeMounts.value == _|_ {
								volumeMounts: [for v in params.volumes.value {
									{
										mountPath: v.mountPath
										name:      v.name
									}}]
							}

							if params.volumeMounts.value != _|_ {
								volumeMounts: mountsArray
							}

							if params.livenessProbe.value != _|_ {
								livenessProbe: params.livenessProbe.value
							}

							if params.readinessProbe.value != _|_ {
								readinessProbe: params.readinessProbe.value
							}

						}]

						if params.imagePullSecrets.value != _|_ {
							imagePullSecrets: [for v in params.imagePullSecrets.value {
								name: v
							},
							]
						}

						if params.volumes.value != _|_ && params.volumeMounts.value == _|_ {
							volumes: [for v in params.volumes.value {
								{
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
								}
							}]
						}
						if params.volumeMounts.value != _|_ {
							volumes: deDupVolumesArray
						}
					}
				}
			}
		}

	}
}

#HealthProbe: {

	// +usage=Instructions for assessing container health by executing a command. Either this attribute or the httpGet attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the httpGet attribute and the tcpSocket attribute.
	exec?: {
		// +usage=A command to be executed inside the container to assess its health. Each space delimited token of the command is a separate array element. Commands exiting 0 are considered to be successful probes, whilst all other exit codes are considered failures.
		command: [...string]
	}

	// +usage=Instructions for assessing container health by executing an HTTP GET request. Either this attribute or the exec attribute or the tcpSocket attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the tcpSocket attribute.
	httpGet?: {
		// +usage=The endpoint, relative to the port, to which the HTTP GET request should be directed.
		path: string
		// +usage=The TCP socket within the container to which the HTTP GET request should be directed.
		port: int
		httpHeaders?: [...{
			name:  string
			value: string
		}]
	}

	// +usage=Instructions for assessing container health by probing a TCP socket. Either this attribute or the exec attribute or the httpGet attribute MUST be specified. This attribute is mutually exclusive with both the exec attribute and the httpGet attribute.
	tcpSocket?: {
		// +usage=The TCP socket within the container that should be probed to assess container health.
		port: int
	}

	// +usage=Number of seconds after the container is started before the first probe is initiated.
	initialDelaySeconds: *0 | int

	// +usage=How often, in seconds, to execute the probe.
	periodSeconds: *10 | int

	// +usage=Number of seconds after which the probe times out.
	timeoutSeconds: *1 | int

	// +usage=Minimum consecutive successes for the probe to be considered successful after having failed.
	successThreshold: *1 | int

	// +usage=Number of consecutive failures required to determine the container is not alive (liveness probe) or not ready (readiness probe).
	failureThreshold: *3 | int
}
