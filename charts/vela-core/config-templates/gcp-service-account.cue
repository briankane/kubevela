import "encoding/json"

// A GCP service account for vela/http: the controller exchanges a JWT signed
// with its key for an access token, minting a new one shortly before it expires.
metadata: {
	name:        "gcp-service-account"
	alias:       "GCP service account"
	description: "A GCP service account key whose access token vela/http sends with the requests that name this Config."
	scope:       "namespace"
	sensitive:   true
}

template: {
	parameter: {
		// +usage=The service account's JSON key file
		key: string & json.Valid
		// +usage=The scopes to ask for; cloud-platform when unset
		scopes?: [...string]
	}
}
