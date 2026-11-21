package workloads

import "vela/k8s"

"cron-task": _Pod & {
	// The resource is a CronJob, checked field by field.
	workload: resource: k8s.#CronJob
	description: "Describes cron jobs that run code or a script to completion."
	workload: type: "autodetects.core.oam.dev"

	params: {
		schedule: {type: string, required: true, description: "Specify the schedule in Cron format, see https://en.wikipedia.org/wiki/Cron"}
		startingDeadlineSeconds: {type: int, description: "Specify deadline in seconds for starting the job if it misses scheduled"}
		suspend: {type: bool, default: false, description: "suspend subsequent executions"}
		concurrencyPolicy: {type: "Allow" | "Forbid" | "Replace", default: "Allow", description: "Specifies how to treat concurrent executions of a Job"}
		successfulJobsHistoryLimit: {type: int, default: 3, description: "The number of successful finished jobs to retain"}
		failedJobsHistoryLimit: {type: int, default: 1, description: "The number of failed finished jobs to retain"}
		count: {type: int, default: 1, short: "c", description: "Specify number of tasks to run in parallel"}
		restart: {type: string, default: "Never", description: "Define the job restart policy, the value can only be Never or OnFailure. By default, it's Never."}
		volumeMounts: type: #VolumeMounts
		hostAliases: {type: #HostAliases, description: "An optional list of hosts and IPs that will be injected into the pod's hosts file"}
		ttlSecondsAfterFinished: {type: int, description: "Limits the lifetime of a Job that has finished"}
		activeDeadlineSeconds: {type: int, description: "The duration in seconds relative to the startTime that the job may be continuously active before the system tries to terminate it"}
		backoffLimit: {type: int, default: 6, description: "The number of retries before marking this job failed"}
		livenessProbe: type:  #HealthProbe
		readinessProbe: type: #HealthProbe
	}

	_pod: spec: {
		restartPolicy: params.restart.value
		if params.hostAliases.value != _|_ {
			hostAliases: [for v in params.hostAliases.value {ip: v.ip, hostnames: v.hostnames}]
		}
	}

	workload: resource: {
		if context.clusterVersion.minor < 25 {
			apiVersion: "batch/v1beta1"
		}
		if context.clusterVersion.minor >= 25 {
			apiVersion: "batch/v1"
		}
		kind: "CronJob"
		spec: {
			schedule:                   params.schedule.value
			concurrencyPolicy:          params.concurrencyPolicy.value
			suspend:                    params.suspend.value
			successfulJobsHistoryLimit: params.successfulJobsHistoryLimit.value
			failedJobsHistoryLimit:     params.failedJobsHistoryLimit.value
			if params.startingDeadlineSeconds.value != _|_ {
				startingDeadlineSeconds: params.startingDeadlineSeconds.value
			}
			jobTemplate: {
				metadata: _pod.metadata
				spec: {
					parallelism: params.count.value
					completions: params.count.value
					if params.ttlSecondsAfterFinished.value != _|_ {
						ttlSecondsAfterFinished: params.ttlSecondsAfterFinished.value
					}
					if params.activeDeadlineSeconds.value != _|_ {
						activeDeadlineSeconds: params.activeDeadlineSeconds.value
					}
					backoffLimit: params.backoffLimit.value
					template:     _pod
				}
			}
		}
	}
}
