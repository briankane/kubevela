import "vela/test"

// test.#Seed and kube._Read, rewritten to take their parameters at the top
// level as well as in $params.
_Seed: {
	#do:       "seed"
	#provider: "test"
	objects: [...{...}]
	$params: objects: [...{...}]
	$returns?: {...}
	let O = objects
	let P = $params
	$params: objects: O
	objects: P.objects
}

_Read: {
	#do:       "read"
	#provider: "kube"
	value: {...}
	$params: value: {...}
	$returns?: {...}
	let V = value
	let P = $params
	$params: value: V
	value: P.value
}

seed: {
	first: _Seed & {objects: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "first", namespace: "platform"}, data: tier: "gold"}]}
	read: _Read & {value: {apiVersion: "v1", kind: "ConfigMap", metadata: {name: "first", namespace: "platform"}}}
	copy: _Seed & {$params: objects: [{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "copy", namespace: "platform"}, data: read.$returns.value.data}]}
	local: _Seed & {objects: [{apiVersion: "v1", kind: "ConfigMap", metadata: name: "local"}]}
	// No namespace: the runner fills the case's into $params.value.
	where: _Read & {value: {apiVersion: "v1", kind: "ConfigMap", metadata: name: "local"}}
	note: _Seed & {objects: [{apiVersion: "v1", kind: "ConfigMap", metadata: name: "note", data: ns: where.$returns.value.metadata.namespace}]}
} @beforeEach()

ns: test.#Seed & {$params: objects: [{apiVersion: "v1", kind: "Namespace", metadata: name: "platform"}]} @before()

"top-level and $params forms both run, and chain": test.#WorkflowStepExec & {
	definition: "../steps/publish"
	context: namespace: "platform"
	parameter: {name: "mine", data: {}}
	expect: resources: [
		{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "first", namespace: "platform"}, data: tier: "gold"},
		{apiVersion: "v1", kind: "ConfigMap", metadata: {name: "copy", namespace: "platform"}, data: tier: "gold"},
		{apiVersion: "v1", kind: "ConfigMap", metadata: name: "local"},
		{apiVersion: "v1", kind: "ConfigMap", metadata: name: "note", data: ns: "platform"},
	]
}
