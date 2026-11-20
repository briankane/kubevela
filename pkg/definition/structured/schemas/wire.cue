_def: params: {for k, v in parameter {(k): value: v}}
parameter: {
	for k, p in _def.params {
		if p.default != _|_ {(k): *p.default | p.type}
		if p.default == _|_ if p.required {(k): p.type}
		if p.default == _|_ if !p.required {(k)?: p.type}
	}
}
