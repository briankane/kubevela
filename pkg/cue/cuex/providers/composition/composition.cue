package composition

// #Diff names the fields of desired whose value live does not hold. Only what
// desired sets is compared, recursing into objects, so fields the server fills
// in never count as drift. Lists compare whole.
#Diff: {
	#do:       "diff"
	#provider: "composition"

	$params: {
		desired: {...}
		live: _
	}
	$returns?: {
		fields: [...string]
	}
}

// #Record keeps an object the composition manages outside the cluster, so a
// later apply, read or delete finds it through context.records. The engine
// writes it the moment the call is made.
#Record: {
	#do:       "record"
	#provider: "composition"

	$params: {
		kind: string
		id: {...}
		fields: {...}
		// at is where the object is read from, and desired what this
		// placement asked it to be: placements recording one object with
		// different desired values conflict.
		at?: string
		desired?: {...}
		// secret is written before the record is kept, and its values
		// may then appear in no record, output or dispatched object.
		secret?: #SecretData
	}
	$returns?: {...}
}

// #SecretData is a Secret's name and its string values.
#SecretData: {
	name: string
	data: [string]: string
}

// #WriteSecret writes values the composition must keep but never record,
// such as a password an API returns once, to a Secret in the placement's
// namespace and cluster. The Secret is written straight to the cluster,
// never through the ResourceTracker, and deleted with the part. Every value
// written is sensitive from then on: a record, output or dispatched object
// holding one is refused.
#WriteSecret: {
	#do:       "write-secret"
	#provider: "composition"

	$params: #SecretData
	$returns?: {...}
}

// #Claim asks whether this placement may change the object of kind read at
// at into desired. Another placement of the same part that recorded the same
// object first, wanting something else, keeps it: ok is false, and this
// placement is held with a conflict rather than changing it back and forth.
#Claim: {
	#do:       "claim"
	#provider: "composition"

	$params: {
		kind: string
		at:   string
		desired: {...}
	}
	$returns?: {
		ok: bool
	}
}

// #Resource converges one object behind an API. It is found through #get
// once known (by its record, or by name before it has one), created with
// #create when missing, updated with #update where desired differs from what
// is live, and recorded with the id and outputs the caller writes in terms of
// state. The calls are definitions, so nothing runs until #Resource places it.
//
// A caller refers to state by declaring it in its own literal:
//
//	composition.#Resource & {state: _, id: {name: state.name}}
#Resource: {
	kind:  string
	known: bool
	desired: {...}
	#get:    _
	#create: _
	#update: _
	// hasUpdate is false where the API has no update; drift is then never
	// corrected, only reported by #Observe.
	hasUpdate: *true | bool
	id: {...}
	outputs: {...}
	// secret names the Secret the object's sensitive fields are written
	// to, in terms of state; empty data writes nothing.
	secret?: #SecretData

	current: {if known {#get}}
	_status: [if known {current.status}, 404][0]
	// at is where the object is read from, which names it before it has a
	// record.
	_at: [if known {current.$params.url}, ""][0]
	created: {if _status == 404 {#create}}
	ok: [if _status == 404 {created.status < 300}, _status == 200][0]
	live: [
		if ok if _status == 404 {created.response},
		if ok if _status == 200 {current.response},
		{...},
	][0]
	// An object that is already there may be another placement's.
	claim: {if _status == 200 if _at != "" {#Claim & {$params: {"kind": kind, at: _at, "desired": desired}}}}
	claimed: [if _status == 200 if _at != "" {claim.$returns.ok}, true][0]
	// Labels quoted where they share a name with what they read: an unquoted
	// desired: desired would refer to itself.
	diff: {if ok if hasUpdate if claimed {#Diff & {$params: {"desired": desired, "live": live}}}}
	_changed: [if ok if hasUpdate if claimed {len(diff.$returns.fields) > 0}, false][0]
	updated: {if _changed {#update}}
	_updatedOK: [if _changed {updated.status < 300}, true][0]
	state: [if _changed if _updatedOK {updated.response}, live][0]
	_secret: [if secret != _|_ if len(secret.data) > 0 {secret}, null][0]
	record: {if ok if _updatedOK if claimed {#Record & {$params: {
		"kind": kind, "id": id, fields: outputs, at: _at, "desired": desired
		if _secret != null {"secret": _secret}
	}}}}
	errs: [
		if _status != 200 && _status != 404 {"\(current.$params.method) \(current.$params.url) returned \(_status)"},
		if _status == 404 if !ok {"\(created.$params.method) \(created.$params.url) returned \(created.status): \(created.$returns.body)"},
		if !_updatedOK {"\(updated.$params.method) \(updated.$params.url) returned \(updated.status): \(updated.$returns.body)"},
	]
}

// #Observe reads one object and reports which desired fields it no longer
// holds. It changes nothing. The engine runs it on interval once the
// component is healthy (the controller's --composition-read-interval when
// left out, never under a minute), and on every reconcile until then; between runs the
// status rules read what it kept, as context.observed: {observedAt, exists,
// drift, keep}. keep names the few fields of live worth storing, so the
// response itself never is. outputs, when set, replace #apply's from then
// on, so a value the server fills in later (a host once available) reaches
// whoever reads the component.
#Observe: {
	known: bool
	desired: {...}
	#get: _
	interval?: string
	keep: {...}
	outputs: {...}
	// secret, in terms of live, keeps the Secret #apply wrote current
	// when the read returns its fields; empty data writes nothing.
	secret?: #SecretData

	current: {if known {#get}}
	exists: [if known {current.status == 200}, false][0]
	live: [if exists {current.response}, {...}][0]
	diff: {if exists {#Diff & {$params: {"desired": desired, "live": live}}}}
	drift: [if exists {diff.$returns.fields}, []][0]
	wrote: {if exists if secret != _|_ if len(secret.data) > 0 {#WriteSecret & {$params: secret}}}
}

// #Remove deletes one object, only when it was recorded: something found by
// name and never recorded is not this composition's to delete. A failing
// delete holds the Application; with timeout and onTimeout: "orphan" the
// engine gives up after timeout, drops the record and leaves the object.
#Remove: {
	recorded: bool
	#remove: _
	timeout?:   string
	onTimeout?: "orphan"

	removed: {if recorded {#remove}}
	errs: [
		if recorded if removed.status >= 300 && removed.status != 404 {"\(removed.$params.method) \(removed.$params.url) returned \(removed.status)"},
	]
}

// #Component runs another component as part of this one: a component that
// renders objects is rendered and dispatched; a composition has its #apply
// run, its records kept under this component's. A component this one stops
// asking for is removed, its #delete run, in the reverse of the order they
// were made. outputs is there once the component has settled; healthy once
// its status rules say so; failed when they say it will not recover.
#Component: {
	#do:       "component"
	#provider: "composition"

	$params: {
		name: string
		type: string
		properties: {...}
		// outputs names what a plain component passes on, each read from its
		// live objects as an Application component's outputs are.
		outputs?: [...{name: string, valueFrom: string}]
	}
	$returns: {
		settled?: bool
		healthy?: bool
		failed?:  bool
		outputs?: {...}
		errs?: [...string]
	}
	outputs: $returns.outputs
	healthy: $returns.healthy
	failed:  $returns.failed
}

// #Wait holds the composition unsettled until continue is true, as the
// workflow's #ConditionalWait holds a step: #apply is run again next
// reconcile, and what it has already done is not done twice.
#Wait: {
	#do:       "wait"
	#provider: "composition"

	$params: {
		continue: bool
		message?: string
	}
	$returns: {...}
}
