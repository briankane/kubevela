import "vela/test"

_base: "https://things.example.com"

"creates, reads, corrects drift and deletes": test.#CompositionRun & {
	definition: "thing"
	context: name: "t1"
	parameter: {base: _base, size: "s"}
	steps: [{
		mocks: "vela/http": "#Do": [
			{$params: method: "GET", times: 1, $returns: {statusCode: 404, body: ""}},
			{$params: method: "PUT", $returns: {statusCode: 201, body: #"{"size":"s","key":"k-9f3a2b"}"#}},
			{$params: method: "GET", $returns: {statusCode: 200, body: #"{"size":"s"}"#}},
		]
		expect: {
			settled: true
			healthy: true
			outputs: url: "\(_base)/things/t1"
			records: [{kind: "thing", id: name: "t1"}]
			secrets: "t1-key": key: "k-9f3a2b"
			calls: "vela/http": "#Put": [{$params: url: "\(_base)/things/t1"}]
		}
	}, {
		// Nothing is due: no read, no calls.
		expect: {settled: true, calls: "vela/http"?: _|_}
	}, {
		// Someone resized it: a plan shows the correction, and only plans it.
		command: "plan"
		after:   "10m"
		mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 200, body: #"{"size":"m"}"#}}
		expect: {
			plan: changes: [{path: "t1", action: "update", fields: ["size"], calls: [{method: "PUT"}]}]
			calls: "vela/http": "#Put": [{$returns: header: "X-Vela-Planned": ["true"]}]
		}
	}, {
		// The read falls due and finds the drift.
		mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 200, body: #"{"size":"m"}"#}}
		expect: {drift: ["size"], message: "1 fields drifted", calls: "vela/http": "#Put"?: _|_}
	}, {
		// The next reconcile corrects it.
		mocks: "vela/http": "#Do": [
			{$params: method: "GET", times: 1, $returns: {statusCode: 200, body: #"{"size":"m"}"#}},
			{$params: method: "PUT", $returns: {statusCode: 200, body: #"{"size":"s"}"#}},
			{$params: method: "GET", $returns: {statusCode: 200, body: #"{"size":"s"}"#}},
		]
		expect: {settled: true, healthy: true, drift: [], calls: "vela/http": "#Put": [{$params: request: body: #"{"size":"s"}"#}]}
	}, {
		command: "delete"
		mocks: "vela/http": "#Do": {$params: method: "DELETE", $returns: {statusCode: 204, body: ""}}
		expect: {
			deleted: true
			secrets: {} @exact()
			calls: "vela/http": "#Delete": [_]
		}
	}]
}

"observes without changing": test.#CompositionRun & {
	definition: "thing"
	context: name: "t2"
	parameter: {base: _base, size: "s"}
	drift: mode: "observe"
	mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 200, body: #"{"size":"l"}"#}}
	steps: [{
		expect: {healthy: true, drift: ["size"], calls: "vela/http": "#Put"?: _|_}
	}, {
		command: "delete"
		expect: orphaned: t2: =~"the drift policy keeps what it made"
	}]
}

"adopts only what is there": test.#CompositionRun & {
	definition: "thing"
	context: name: "t3"
	parameter: {base: _base, size: "s"}
	drift: adopt: [{kind: "thing", id: name: "t3"}]
	steps: [{
		mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 404, body: ""}}
		expect: {settled: false, errors: [#"thing {"name":"t3"} is not there to adopt: nothing is created"#], records: [], calls: "vela/http": "#Put"?: _|_}
	}, {
		mocks: "vela/http": "#Do": {$params: method: "GET", $returns: {statusCode: 200, body: #"{"size":"s"}"#}}
		expect: {settled: true, records: [{kind: "thing", id: name: "t3"}], calls: "vela/http": "#Put"?: _|_}
	}]
}
