package composition

// #Diff names the fields of desired whose value live does not hold. Only what
// desired sets is compared, recursing into objects, so fields the server fills
// in never count as drift. Values compare by meaning: numbers whatever their
// spelling, strings holding JSON by what they encode, and lists in order
// unless sets names them. Paths the drift policy ignores are never compared.
#Diff: {
	#do:       "diff"
	#provider: "composition"

	$params: {
		desired: {...}
		live: _
		// sets are dotted paths of lists whose order means nothing.
		sets?: [...string]
		// unread are fields sent that the read never returns, never
		// compared with live; sent is the hash of them last sent.
		unread?: {...}
		sent?: string
	}
	$returns?: {
		fields: [...string]
		// unreadHash is the hash of unread; unsent is set when unread holds
		// fields and differs from what was last sent.
		unreadHash: string
		unsent:     bool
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
		// sent is the hash of the fields last sent that the read never
		// returns, given back in context.records.
		sent?: string
		// secret is written before the record is kept, and its values
		// may then appear in no record, output or dispatched object.
		secret?: #SecretData
		// replaces is a record dropped as this one is kept, such as the
		// operation that made the object; with no id, every record of the
		// kind, as when the object they named is gone and made again.
		replaces?: {
			kind: string
			id?: {...}
		}
	}
	$returns?: {...}
}

// #Forget drops a record, as when an operation it named ended without making
// anything: nothing is deleted.
#Forget: {
	#do:       "forget"
	#provider: "composition"

	$params: {
		kind: string
		id: {...}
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
//
// A create answered 202 is still running: its Location is recorded as an
// operation (kind "<kind>/operation") and the part waits. While operation
// names it and the object is not yet known, #poll reads it; the caller
// writes pollDone, pollFailed and pollResult in terms of polled, and once
// done the object, pollResult, is recorded in the operation's place.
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
	// changes is false when the drift policy only observes: what is there is
	// found and recorded, never created or updated. The http provider
	// refuses changing calls then whatever the template says.
	changes: *true | bool
	// sets are dotted paths of desired lists whose order means nothing.
	sets: *[] | [...string]
	// unread are fields #update sends that #get never returns: never
	// compared with live, they are sent again when they differ from sent,
	// the hash of them last sent, from the record. followCreate is set when
	// the create carried only some of them, so an update follows it.
	unread: *{} | {...}
	sent:   *"" | string
	followCreate: *false | bool
	id: {...}
	outputs: {...}
	// secret names the Secret the object's sensitive fields are written
	// to, in terms of state; empty data writes nothing.
	secret?: #SecretData
	// operation is the URL of a create still running, from its record.
	operation: *"" | string
	#poll:     _
	pollDone:   *false | bool
	pollFailed: *false | bool
	pollResult: *{} | {...}

	_opKind:  "\(kind)/operation"
	_polling: operation != "" && !known
	poll: {if _polling {#poll}}
	_pollOK: [if _polling {poll.status == 200}, false][0]
	polled: [if _pollOK {poll.response}, {...}][0]
	// Read only once the poll answered: the caller's pollDone and
	// pollFailed refer to fields of polled that are not there before.
	_done: [if _pollOK {pollDone}, false][0]
	_pollFailed: [if _pollOK {pollFailed}, false][0]

	current: {if known {#get}}
	_readNotJSON: [if known {(_#NotJSON & {call: current}).out}, false][0]
	// An answer that is not JSON reads as neither found nor absent.
	_status: [if _readNotJSON {0}, if known {current.status}, 404][0]
	// at is where the object is read from, which names it before it has a
	// record.
	_at: [if known {current.$params.url}, ""][0]
	// gone is whether the recorded object was not there, so the one made
	// now takes its record's place.
	_gone: known && _status == 404
	created: {if _status == 404 if !_polling if changes {#create}}
	// A comparison kept out of the comprehension: CUE reads one there as a
	// struct while created is not yet concrete.
	_createdStatus: [if _status == 404 if !_polling if changes {created.status}, 0][0]
	_createdNotJSON: [if _status == 404 if !_polling if changes {(_#NotJSON & {call: created}).out}, false][0]
	_accepted: _createdStatus == 202
	_location: [
		if _accepted if created.$returns.header.Location != _|_ {created.$returns.header.Location[0]},
		"",
	][0]
	accepted: {if _accepted if _location != "" {#Record & {$params: {
		"kind": _opKind, id: {url: _location}, fields: {}
		if _gone {replaces: {"kind": kind}}
	}}}}
	ok: [
		if _polling {_done},
		if _status == 404 if !changes {false},
		if _status == 404 {_createdStatus < 300 && !_accepted && !_createdNotJSON},
		_status == 200,
	][0]
	live: [
		if ok if _polling {pollResult},
		if ok if _status == 404 {created.response},
		if ok if _status == 200 {current.response},
		{...},
	][0]
	_running: [if _pollOK {!_done && !_pollFailed}, false][0]
	running: {if _accepted || _running {#Wait & {$params: {continue: false, message: "\(kind) is being created"}}}}
	forgot: {if _pollFailed {#Forget & {$params: {"kind": _opKind, id: {url: operation}}}}}
	// An object that is already there may be another placement's.
	claim: {if _status == 200 if _at != "" {#Claim & {$params: {"kind": kind, at: _at, "desired": desired}}}}
	claimed: [if _status == 200 if _at != "" {claim.$returns.ok}, true][0]
	// Labels quoted where they share a name with what they read: an unquoted
	// desired: desired would refer to itself.
	diff: {if ok if hasUpdate if claimed if changes {#Diff & {$params: {"desired": desired, "live": live, "sets": sets, "unread": unread, "sent": sent}}}}
	_diffed: ok && hasUpdate && claimed && changes
	_created: _createdStatus > 0 && _createdStatus < 300 && !_accepted && !_createdNotJSON
	_unsent: [
		if _diffed if _created {followCreate},
		if _diffed {diff.$returns.unsent},
		false,
	][0]
	_changed: [if _diffed {len(diff.$returns.fields) > 0 || _unsent}, false][0]
	updated: {if _changed {#update}}
	_updatedOK: [if _changed {updated.status < 300 && !(_#NotJSON & {call: updated}).out}, true][0]
	state: [if _changed if _updatedOK {updated.response}, live][0]
	_secret: [if secret != _|_ if len(secret.data) > 0 {secret}, null][0]
	// What a create or update carried is what was last sent.
	_sentNow: [
		if _diffed if _created || _changed {diff.$returns.unreadHash},
		sent,
	][0]
	record: {if ok if _updatedOK if claimed {#Record & {$params: {
		"kind": kind, "id": id, fields: outputs, at: _at, "desired": desired
		if _sentNow != "" {"sent": _sentNow}
		if _secret != null {"secret": _secret}
		if operation != "" {replaces: {"kind": _opKind, id: {url: operation}}}
		if operation == "" if _gone {replaces: {"kind": kind}}
	}}}}
	errs: [
		if _status != 200 && _status != 404 {(_#Refused & {call: current}).out},
		if _status == 404 if !changes {"\(kind) is not there, and the drift policy only observes: nothing is created"},
		if _status == 404 if !_polling if changes if !ok if !_accepted {(_#Refused & {call: created}).out},
		if _accepted if _location == "" {"\(created.$params.method) \(created.$params.url) returned 202 with no Location to follow"},
		if _polling if !_pollOK {(_#Refused & {call: poll}).out},
		if _pollFailed {"creating \(kind) failed: \(operation) reports it will not complete"},
		if !_updatedOK {(_#Refused & {call: updated}).out},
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
	// sets are dotted paths of desired lists whose order means nothing.
	sets: *[] | [...string]
	// secret, in terms of live, keeps the Secret #apply wrote current
	// when the read returns its fields; empty data writes nothing.
	secret?: #SecretData

	current: {if known {#get}}
	exists: [if known {current.status == 200}, false][0]
	// errs is a read that found neither the object nor its absence, which
	// says nothing about whether it is there.
	errs: [if known if current.status != 200 if current.status != 404 {(_#Refused & {call: current}).out}]
	live: [if exists {current.response}, {...}][0]
	diff: {if exists {#Diff & {$params: {"desired": desired, "live": live, "sets": sets}}}}
	drift: [if exists {diff.$returns.fields}, []][0]
	wrote: {if exists if secret != _|_ if len(secret.data) > 0 {#WriteSecret & {$params: secret}}}
}

// _#Refused names a call that failed and what its server said: the call's
// reason where it gives one, as generated calls do, else the body as sent.
_#Refused: {
	call: _
	_said: [
		if call.reason != _|_ {call.reason},
		if call.$returns.body != _|_ {call.$returns.body},
		"",
	][0]
	_how: [if (_#NotJSON & {"call": call}).out {", not JSON"}, ""][0]
	out: [
		if _said == "" {"\(call.$params.method) \(call.$params.url) returned \(call.status)"},
		"\(call.$params.method) \(call.$params.url) returned \(call.status)\(_how): \(_said)",
	][0]
}

// _#NotJSON is whether a call succeeded with an answer that is not JSON,
// which generated calls say; such an answer is a failure.
_#NotJSON: {
	call: _
	out: [if call.notJSON != _|_ {call.notJSON}, false][0]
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
		if recorded if removed.status >= 300 && removed.status != 404 {(_#Refused & {call: removed}).out},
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
		// hubOnly runs the component once at the hub, in the Application's
		// namespace, shared by every placement of this composition. It
		// changes only once every placement asks for it with the same
		// properties, and its #delete runs when the last of them stops.
		hubOnly: *false | bool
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
