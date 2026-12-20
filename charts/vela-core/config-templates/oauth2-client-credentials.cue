// An OAuth2 client for vela/http: the controller runs the client-credentials
// grant and sends the access token, minting a new one shortly before it expires.
metadata: {
	name:        "oauth2-client-credentials"
	alias:       "OAuth2 client credentials"
	description: "An OAuth2 client whose access token vela/http sends with the requests that name this Config."
	scope:       "namespace"
	sensitive:   true
}

template: {
	parameter: {
		// +usage=The token endpoint
		tokenURL: string & =~"^https?://"
		// +usage=The client ID
		clientID: string & =~"."
		// +usage=The client secret
		clientSecret: string
		// +usage=The scopes to ask for
		scopes?: [...string]
	}
}
