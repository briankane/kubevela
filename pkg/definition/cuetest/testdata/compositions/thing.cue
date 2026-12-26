import (
	"encoding/json"
	"vela/composition"
	"vela/http"
)

thing: {
	type:        "component"
	description: "A thing on the things API."
	attributes: {
		type: "composition"
		workload: type: "autodetects.core.oam.dev"
		status: {
			healthPolicy: "isHealth: context.observed.exists"
			customStatus: #"""
				message: [if len(context.observed.drift) == 1 {"1 field drifted"}, if len(context.observed.drift) > 1 {"\(len(context.observed.drift)) fields drifted"}, ""][0]
				"""#
		}
	}
}

template: {
	parameter: {
		base: string
		size: *"s" | "m" | "l"
	}

	_url: "\(parameter.base)/things/\(context.name)"

	#apply: composition.#Resource & {
		kind:    "thing"
		known:   true
		changes: !context.observeOnly
		desired: {size: parameter.size}
		#get: {
			_r: http.#Get & {$params: url: _url}
			$params: {method: "GET", url: _url}
			status:   _r.$returns.statusCode
			response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
		}
		#create: {
			_r: http.#Put & {$params: {url: _url, request: body: json.Marshal(desired)}}
			$params: {method: "PUT", url: _url}
			status:   _r.$returns.statusCode
			response: [if status < 300 {json.Unmarshal(_r.$returns.body)}, {}][0]
			$returns: body: _r.$returns.body
		}
		#update: #create
		state: _
		id: {name: context.name}
		secret: {name: "\(context.name)-key", data: [if state.key != _|_ {{key: state.key}}, {}][0]}
		outputs: {url: _url}
	}

	#read: composition.#Observe & {
		known:   true
		desired: {size: parameter.size}
		#get: {
			_r: http.#Get & {$params: url: _url}
			$params: {method: "GET", url: _url}
			status:   _r.$returns.statusCode
			response: [if status == 200 {json.Unmarshal(_r.$returns.body)}, {}][0]
		}
		keep: {}
		outputs: {}
	}

	#delete: {
		_recorded: len([for r in context.records if r.kind == "thing" {r}]) > 0
		del: {if _recorded {http.#Delete & {$params: url: _url}}}
		errs: [if _recorded if del.$returns.statusCode >= 300 && del.$returns.statusCode != 404 {"DELETE returned \(del.$returns.statusCode)"}]
	}
}
