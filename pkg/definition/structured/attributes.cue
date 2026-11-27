// The attributes each SDK has a helper for. The SDK generator writes one
// helper per entry in every language, named as Go spells `helper`; the
// decompiler writes an attribute matching its entry as that helper, and any
// other as the generic Attribute(text, v).
//
// A helper takes its args in order, then the value the attribute is on:
// StepOrder(1, task) is `task @step(1)`.

#Attribute: {
	doc:    string
	helper: string
	args: [...#Arg]
}

#Arg: {
	name: string
	// int and string are typed values; raw is the attribute's whole body as
	// written, and is its only arg.
	type: "int" | "string" | "raw"
	// key writes the arg as key=value.
	key?: string
	// An optional arg is left out when empty.
	optional: *false | bool
}

attributes: [string]: #Attribute
attributes: {
	// The workflow engine.
	step: {
		doc:    "orders a workflow step's tasks: the engine runs them by n"
		helper: "StepOrder"
		args: [{name: "n", type: "int"}]
	}

	// CUE's own.
	go: {
		doc:    "names the Go identifier a field maps to"
		helper: "GoName"
		args: [{name: "name", type: "string"}]
	}
	protobuf: {
		doc:    "gives a field's protobuf tag, type and options"
		helper: "Protobuf"
		args: [{name: "spec", type: "raw"}]
	}
	json: {
		doc:    "gives a field's JSON name and options"
		helper: "JSONTag"
		args: [{name: "spec", type: "raw"}]
	}
	yaml: {
		doc:    "gives a field's YAML name and options"
		helper: "YAMLTag"
		args: [{name: "spec", type: "raw"}]
	}
	deprecated: {
		doc:    "marks a field deprecated, with an optional note"
		helper: "Deprecated"
		args: [{name: "note", type: "string", optional: true}]
	}

	// vela def test.
	exact: {
		doc:    "passes only with no fields beyond those given"
		helper: "Exact"
		args: []
	}
	contains: {
		doc:    "matches each element to a different element, anywhere in the list"
		helper: "Contains"
		args: []
	}
	not: {
		doc:    "passes unless the field is present and matches"
		helper: "NotPresent"
		args: []
	}
	before: {
		doc:    "runs a provider call once before the file's cases"
		helper: "Before"
		args: []
	}
	after: {
		doc:    "runs a provider call once after the file's cases"
		helper: "After"
		args: []
	}
	beforeEach: {
		doc:    "runs a provider call before each case"
		helper: "BeforeEach"
		args: []
	}
	afterEach: {
		doc:    "runs a provider call after each case"
		helper: "AfterEach"
		args: []
	}
	label: {
		doc:    "labels a case for filtering, such as slow, env:prod"
		helper: "Label"
		args: [{name: "labels", type: "raw"}]
	}
	pending: {
		doc:    "parks a case: it loads but does not run"
		helper: "Pending"
		args: [{name: "reason", type: "string"}]
	}
	upgrade: {
		doc:    "marks a case that needs KubeVela's CUE upgrader: retried with its default rewrites, plus the named rule"
		helper: "Upgrade"
		args: [{name: "rule", type: "string", optional: true}, {name: "reason", type: "string", key: "reason"}]
	}
}
