import (
	"vela/definition"
	"vela/builtin"
	"vela/kube"
	"vela/util"
	"strings"
)

// #Succeeded waits until the Job applied as job has a succeeded pod.
#Succeeded: {
	#job: _
	builtin.#ConditionalWait & {
		if #job.$returns.value.status != _|_ if #job.$returns.value.status.succeeded != _|_ {
			$params: continue: #job.$returns.value.status.succeeded > 0
		}
	}
}

// #StepLog streams the logs of the pods labelled with the step's name.
#StepLog: util.#Log & {
	$params: source: resources: [{labelSelector: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"}]
}

"vela-cli": definition.#WorkflowStep & {
	idempotent: false
	description: "Run a vela command"
	category:    "Scripts & Commands"
	params: {
		command: {type: [...string], required: true, description: "Specify the vela command"}
		image: {type: string, default: "oamdev/vela-cli:v1.12.0-alpha.2", description: "Specify the image"}
		serviceAccountName: {type: string, default: "default", description: "The service account the Job runs as, in the Application's namespace"}
		storage: {
			type: {
				// +usage=Mount Secret type storage
				secret?: [...{
					name:      string
					mountPath: string
					// +ui:advanced
					subPath?: string
					// +ui:advanced
					defaultMode: *420 | int
					secretName:  string
					// +ui:advanced
					items?: [...{
						key:  string
						path: string
						mode: *511 | int
					}]
				}]
				// +usage=Declare host path type storage
				hostPath?: [...{
					name:      string
					path:      string
					mountPath: string
					type:      *"Directory" | "DirectoryOrCreate" | "FileOrCreate" | "File" | "Socket" | "CharDevice" | "BlockDevice"
				}]
			}
		}
	}
	run: {
		let secrets = [if params.storage.value != _|_ if params.storage.value.secret != _|_ for v in params.storage.value.secret {v}]
		let hostPaths = [if params.storage.value != _|_ if params.storage.value.hostPath != _|_ for v in params.storage.value.hostPath {v}]

		mountsArray: [
			for v in secrets {
				name:      "secret-" + v.name
				mountPath: v.mountPath
				if v.subPath != _|_ {
					subPath: v.subPath
				}
			},
			for v in hostPaths {
				name:      "hostpath-" + v.name
				mountPath: v.mountPath
			},
		]

		volumesList: [
			for v in secrets {
				name: "secret-" + v.name
				secret: {
					defaultMode: v.defaultMode
					secretName:  v.secretName
					if v.items != _|_ {
						items: v.items
					}
				}
			},
			for v in hostPaths {
				name: "hostpath-" + v.name
				hostPath: {
					path: v.path
					type: v.type
				}
			},
		]

		deDupVolumesArray: [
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

		// The Job runs as this account in the Application's namespace. Without it the Job creates no
		// pod and never finishes, so the step fails at once instead. Any other read error (a requester
		// who may not get service accounts) leaves the check to the Job itself.
		account: kube.#Read & {
			$params: value: {
				apiVersion: "v1"
				kind:       "ServiceAccount"
				metadata: {
					name:      params.serviceAccountName.value
					namespace: context.namespace
				}
			}
		}
		noAccount: {
			if account.$returns.err != _|_ if strings.Contains(account.$returns.err, "not found") {
				breakWorkflow: builtin.#Fail & {
					$params: message: "service account \(params.serviceAccountName.value) not found in namespace \(context.namespace): the vela-cli Job runs as it"
				}
			}
		}

		job: kube.#Apply & {
			$params: value: {
				apiVersion: "batch/v1"
				kind:       "Job"
				metadata: {
					name: "\(context.name)-\(context.stepName)-\(context.stepSessionID)"
					// The Application's namespace, whatever service account is named: the Job
					// runs with what an account of that name there may do.
					namespace: context.namespace
				}
				spec: {
					backoffLimit: 3
					template: {
						metadata: labels: "workflow.oam.dev/step-name": "\(context.name)-\(context.stepName)"
						spec: {
							containers: [{
								name:         "\(context.name)-\(context.stepName)-\(context.stepSessionID)-job"
								image:        params.image.value
								command:      params.command.value
								volumeMounts: mountsArray
							}]
							restartPolicy:      "Never"
							serviceAccountName: params.serviceAccountName.value
							volumes:            deDupVolumesArray
						}
					}
				}
			}
		}

		log: #StepLog

		fail: {
			if job.$returns.value.status != _|_ if job.$returns.value.status.failed != _|_ {
				if job.$returns.value.status.failed > 2 {
					breakWorkflow: builtin.#Fail & {
						$params: message: "failed to execute vela command"
					}
				}
			}
		}

		wait: #Succeeded & {#job: job}
	}
}

"restart-workflow": definition.#WorkflowStep & {
	idempotent: false
	description: "Schedule the current Application's workflow to restart at a specific time, after a duration, or at recurring intervals"
	category:    "Workflow Control"
	scope:       "Application"
	params: {
		at: {
			type:        string & =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(\\.[0-9]+)?(Z|[+-][0-9]{2}:[0-9]{2})$"
			description: "Schedule restart at a specific RFC3339 timestamp (e.g., \"2025-01-15T14:30:00Z\")"
		}
		after: {
			type:        string & =~"^[0-9]+(s|m|h|d)$"
			description: "Schedule restart after a relative duration from now (e.g., \"5m\", \"1h\", \"2d\")"
		}
		every: {
			type:        string & =~"^[0-9]+(s|m|h|d)$"
			description: "Schedule recurring restarts every specified duration (e.g., \"5m\", \"1h\", \"24h\")"
		}
	}
	run: {
		_paramCount: len([for k in ["at", "after", "every"] if params[k].value != _|_ {1}])

		if _paramCount != 1 {
			validateParams: builtin.#Fail & {
				$params: message: "Exactly one of 'at', 'after', or 'every' parameters must be specified (found \(_paramCount))"
			}
		}

		// The annotation value the script sets, in VALUE.
		_script: string
		if params.at.value != _|_ {
			// A fixed timestamp, as given.
			_script: """
				VALUE="\(params.at.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""
		}
		if params.after.value != _|_ {
			// A duration from now, as a timestamp.
			_script: """
				DURATION="\(params.after.value)"

				# Convert duration to seconds
				SECONDS=0
				if [[ "$DURATION" =~ ^([0-9]+)s$ ]]; then
					SECONDS=${BASH_REMATCH[1]}
				elif [[ "$DURATION" =~ ^([0-9]+)m$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 60))
				elif [[ "$DURATION" =~ ^([0-9]+)h$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 3600))
				elif [[ "$DURATION" =~ ^([0-9]+)d$ ]]; then
					SECONDS=$((${BASH_REMATCH[1]} * 86400))
				else
					echo "ERROR: Invalid duration format: $DURATION (expected format: 30s, 5m, 1h, or 2d)"
					exit 1
				fi

				# Calculate future timestamp using seconds offset
				VALUE=$(date -u -d "@$(($(date +%s) + SECONDS))" +%Y-%m-%dT%H:%M:%SZ)
				echo "Calculated timestamp for after '$DURATION' ($SECONDS seconds): $VALUE"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""
		}
		if params.every.value != _|_ {
			// A recurring interval, passed as the duration.
			_script: """
				VALUE="\(params.every.value)"
				kubectl annotate application \(context.name) -n \(context.namespace) app.oam.dev/restart-workflow="$VALUE" --overwrite
				"""
		}

		job: kube.#Apply & {
			$params: value: {
				apiVersion: "batch/v1"
				kind:       "Job"
				metadata: {
					name:      "\(context.name)-restart-workflow-\(context.stepSessionID)"
					namespace: "vela-system"
				}
				spec: {
					backoffLimit: 3
					template: spec: {
						containers: [{
							name:  "kubectl-annotate"
							image: "bitnami/kubectl:latest"
							command: ["/bin/sh", "-c"]
							args: [_script]
						}]
						restartPolicy:      "Never"
						serviceAccountName: "kubevela-vela-core"
					}
				}
			}
		}

		wait: #Succeeded & {#job: job}
	}
}

// #Git is a build context in a branch of a git repository.
#Git: {
	git:    string
	branch: *"master" | string
}

"build-push-image": definition.#WorkflowStep & {
	idempotent: false
	description: "Build and push image from git url"
	alias:       ""
	attributes: {}
	category: "CI Integration"
	params: {
		kanikoExecutor: {
			type:        string
			default:     "ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"
			description: "Specify the kaniko executor image, default to ghcr.io/osscontainertools/kaniko:v1.29.1@sha256:e7cba1f7e70c01c8ee1cbe622d07990c04dea550430c4c81319d26679226cd37"
		}
		context: {
			type:        #Git | string
			required:    true
			description: "Specify the context to build image, you can use context with git and branch or directly specify the context, please refer to https://github.com/GoogleContainerTools/kaniko#kaniko-build-contexts"
		}
		dockerfile: {type: string, default: "./Dockerfile", description: "Specify the dockerfile"}
		image: {type: string, required: true, description: "Specify the image"}
		platform: {type: string, description: "Specify the platform to build"}
		buildArgs: {type: [...string], description: "Specify the build args"}
		credentials: {
			description: "Specify the credentials to access git and image registry"
			type: {
				// +usage=Specify the credentials to access git
				git?: {
					// +usage=Specify the secret name
					name: string
					// +usage=Specify the secret key
					key: string
				}
				// +usage=Specify the credentials to access image registry
				image?: {
					// +usage=Specify the secret name
					name: string
					// +usage=Specify the secret key
					key: *".dockerconfigjson" | string
				}
			}
		}
		verbosity: {
			type:        "panic" | "fatal" | "error" | "warn" | "debug" | "trace" | "info"
			default:     "info"
			description: "Specify the verbosity level"
		}
	}
	run: {
		let build = params.context.value
		let creds = params.credentials.value
		let pod = "\(context.name)-\(context.stepSessionID)-kaniko"
		url: {
			if build.git != _|_ {
				address: strings.TrimPrefix(build.git, "git://")
				value:   "git://\(address)#refs/heads/\(build.branch)"
			}
			if build.git == _|_ {
				value: build
			}
		}
		kaniko: kube.#Apply & {
			$params: value: {
				apiVersion: "v1"
				kind:       "Pod"
				metadata: {
					name:      pod
					namespace: context.namespace
				}
				spec: {
					containers: [{
						args: [
							"--dockerfile=\(params.dockerfile.value)",
							"--context=\(url.value)",
							"--destination=\(params.image.value)",
							"--verbosity=\(params.verbosity.value)",
							if params.platform.value != _|_ {
								"--customPlatform=\(params.platform.value)"
							},
							if params.buildArgs.value != _|_ for arg in params.buildArgs.value {
								"--build-arg=\(arg)"
							},
						]
						image: params.kanikoExecutor.value
						name:  "kaniko"
						if creds != _|_ if creds.image != _|_ {
							volumeMounts: [{
								mountPath: "/kaniko/.docker/"
								name:      creds.image.name
							}]
						}
						if creds != _|_ if creds.git != _|_ {
							env: [{
								name: "GIT_TOKEN"
								valueFrom: secretKeyRef: {
									key:  creds.git.key
									name: creds.git.name
								}
							}]
						}
					}]
					if creds != _|_ if creds.image != _|_ {
						volumes: [{
							name: creds.image.name
							secret: {
								defaultMode: 420
								items: [{
									key:  creds.image.key
									path: "config.json"
								}]
								secretName: creds.image.name
							}
						}]
					}
					restartPolicy: "Never"
				}
			}
		}
		log: util.#Log & {
			$params: source: resources: [{
				name:      pod
				namespace: context.namespace
			}]
		}
		read: kube.#Read & {
			$params: value: {
				apiVersion: "v1"
				kind:       "Pod"
				metadata: {
					name:      pod
					namespace: context.namespace
				}
			}
		}
		wait: builtin.#ConditionalWait & {
			if read.$returns.value.status != _|_ {
				$params: continue: read.$returns.value.status.phase == "Succeeded"
			}
		}
	}
}
