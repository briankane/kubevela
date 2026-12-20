// A bearer token for vela/http: a request naming this Config is sent with
// "Authorization: Bearer <token>". The token is never readable back.
metadata: {
	name:        "http-bearer"
	alias:       "HTTP bearer token"
	description: "A bearer token vela/http sends with the requests that name this Config."
	scope:       "namespace"
	sensitive:   true
}

template: {
	parameter: {
		// +usage=The token, sent as Authorization: Bearer <token>
		token: string & =~"."
	}
}
