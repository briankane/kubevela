// parameter comes from the definition as written, _spec, and the values come
// back into _def: generating parameter from _def would read its own output.
_def: _spec & {params: [K=string]: {if parameter[K] != _|_ {value: parameter[K]}}}
parameter: {
	for k, p in _spec.params {
		if p.default != _|_ {(k): *p.default | p.type}
		if p.default == _|_ if p.required {(k): p.type}
		if p.default == _|_ if !p.required {(k)?: p.type}
	}
}
