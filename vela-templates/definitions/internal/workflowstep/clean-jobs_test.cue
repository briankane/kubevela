import (
	"vela/kube"
	"vela/test"
)

_objects: {
	_name: string
	_labels: {...}
	job: {
		apiVersion: "batch/v1"
		kind:       "Job"
		metadata: {name: _name, labels: _labels}
		spec: template: spec: {
			restartPolicy: "Never"
			containers: [{name: "run", image: "busybox"}]
		}
	}
	pod: {
		apiVersion: "v1"
		kind:       "Pod"
		metadata: {name: _name, labels: _labels}
		spec: containers: [{name: "run", image: "busybox"}]
	}
}

_ours: _objects & {_name: "ours", _labels: "workflow.oam.dev/name": "test-app"}
_theirs: _objects & {_name: "theirs", _labels: {"workflow.oam.dev/name": "other-app", batch: "nightly"}}

// A Job is deleted orphaning its pods, and with no garbage collector to lift
// the orphan finalizer it stays, marked for deletion.
_gone: {
	_name: string
	job: {
		call: kube.#Read & {$params: value: {apiVersion: "batch/v1", kind: "Job", metadata: name: _name}}
		returns: value: metadata: deletionTimestamp: string
	}
	pod: {
		call: kube.#Read & {$params: value: {apiVersion: "v1", kind: "Pod", metadata: name: _name}}
		returns: err: =~"not found"
	}
}

_kept: {
	_name: string
	objects: [{apiVersion: "batch/v1", kind: "Job", metadata: {name: _name, deletionTimestamp?: _|_}}, {apiVersion: "v1", kind: "Pod", metadata: name: _name}]
}

"deletes the application's jobs and pods in the step's namespace": test.#WorkflowStepExec & {
	definition: "clean-jobs"
	resources: [_ours.job, _ours.pod, _theirs.job, _theirs.pod]
	expect: {
		phase: "succeeded"
		checks: _gone & {_name: "ours"}
		resources: (_kept & {_name: "theirs"}).objects
	}
}

"deletes the application's jobs and pods in the given namespace": test.#WorkflowStepExec & {
	definition: "clean-jobs"
	context: namespace:   "clean-jobs-given"
	parameter: namespace: "clean-jobs-given"
	resources: [_ours.job, _ours.pod, _theirs.job, _theirs.pod]
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Delete": [
			{$params: filter: {namespace: "clean-jobs-given", matchingLabels: {"workflow.oam.dev/name": "test-app"} @exact()}},
			{$params: filter: {namespace: "clean-jobs-given", matchingLabels: {"workflow.oam.dev/name": "test-app"} @exact()}},
		]
		checks: _gone & {_name: "ours"}
		resources: (_kept & {_name: "theirs"}).objects
	}
}

"deletes by the given label selector instead": test.#WorkflowStepExec & {
	definition: "clean-jobs"
	context: namespace: "clean-jobs-selector"
	parameter: {namespace: "clean-jobs-selector", labelselector: batch: "nightly"}
	resources: [_ours.job, _ours.pod, _theirs.job, _theirs.pod]
	expect: {
		phase: "succeeded"
		calls: "vela/kube": "#Delete": [
			{$params: filter: {
				matchingLabels: {batch: "nightly"} @exact()
			}},
			{$params: filter: {
				matchingLabels: {batch: "nightly"} @exact()
			}},
		]
		checks: _gone & {_name: "theirs"}
		resources: (_kept & {_name: "ours"}).objects
	}
}

// An environment stands for its namespace, and its cluster where it has one.
_project: context: project: environments: {prod: {namespace: "shop-web-prod", clusters: ["eu", "us"]}, dev: {namespace: "shop-web-dev", clusters: ["eu"]}}

"uses the environment's namespace and only cluster": test.#WorkflowStepExec & _project & {
	definition: "clean-jobs"
	parameter: {labelselector: a: "b", environment: "dev"}
	mocks: "vela/kube": "#Delete": $returns: {}
	expect: calls: "vela/kube": "#Delete": [{$params: {cluster: "eu", filter: namespace: "shop-web-dev"}}, {$params: cluster: "eu"}]
}

"cluster picks one of the environment's": test.#WorkflowStepExec & _project & {
	definition: "clean-jobs"
	parameter: {labelselector: a: "b", environment: "prod", cluster: "us"}
	mocks: "vela/kube": "#Delete": $returns: {}
	expect: calls: "vela/kube": "#Delete": [{$params: {cluster: "us", filter: namespace: "shop-web-prod"}}, {$params: cluster: "us"}]
}

"an environment on several clusters needs one named": test.#WorkflowStepExec & _project & {
	definition: "clean-jobs"
	parameter: {labelselector: a: "b", environment: "prod"}
	expect: {phase: "failed", message: =~"environment prod is on several clusters: set cluster"}
}

"a cluster the environment is not on is refused": test.#WorkflowStepExec & _project & {
	definition: "clean-jobs"
	parameter: {labelselector: a: "b", environment: "dev", cluster: "us"}
	expect: {phase: "failed", message: =~"environment dev is not on cluster us"}
}

"an environment the project does not have is refused": test.#WorkflowStepExec & _project & {
	definition: "clean-jobs"
	parameter: {labelselector: a: "b", environment: "qa"}
	expect: {phase: "failed", message: =~"the project has no environment qa"}
}
