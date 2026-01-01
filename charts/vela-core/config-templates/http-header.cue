// A key vela/http sends in a header the API names, such as X-API-Key: a
// request naming this Config carries "<header>: <value>". The value is never
// readable back.
metadata: {
	name:        "http-header"
	alias:       "HTTP header key"
	description: "A key vela/http sends in the named header with the requests that name this Config."
	scope:       "system"
	sensitive:   true
}

template: {
	parameter: {
		// +usage=The header the API reads the key from, such as X-API-Key
		header: string & =~"^[A-Za-z0-9!#$%&'*+.^_`|~-]+$"
		// +usage=The key, sent as the header's value
		value: string & =~"."
	}
}
