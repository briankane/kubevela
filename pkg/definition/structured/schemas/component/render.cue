output: _def.workload.resource
outputs: {
	for k, o in _def.outputs {
		if o.when == _|_ {(k): o.resource}
		if o.when != _|_ if o.when {(k): o.resource}
	}
}
