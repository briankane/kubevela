// A username and password for vela/http, sent as HTTP basic auth.
metadata: {
	name:        "http-basic"
	alias:       "HTTP basic auth"
	description: "A username and password vela/http sends as basic auth with the requests that name this Config."
	scope:       "namespace"
	sensitive:   true
}

template: {
	parameter: {
		// +usage=The username
		username: string & =~"."
		// +usage=The password
		password: string
	}
}
