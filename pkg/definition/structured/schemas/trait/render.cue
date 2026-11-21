if _def.patch != _|_ {patch: _def.patch}
if _def.patchOutputs != _|_ {patchOutputs: _def.patchOutputs}
if _def.errors != _|_ {errs: _def.errors}
outputs: {
	if _def.outputs != _|_ for k, o in _def.outputs {
		if o.when == _|_ {(k): o.resource}
		if o.when != _|_ if o.when {(k): o.resource}
	}
}
