// vela/notify sends a message through a Config in the Application's own
// namespace, read as the Application's identity. The Config's url, and a
// webhook's headers, are read in Go and never reach CUE.
package notify

#Slack: {
	#do:       "slack"
	#provider: "notify"

	// +usage=Returns nothing
	$returns?: {...}

	$params: {
		// +usage=A Config whose url property is a Slack incoming webhook
		config: string
		// +usage=The message, in Slack's mrkdwn
		text: string
		// +usage=Slack Block Kit blocks, shown in place of text where Slack can
		blocks?: [...{...}]
	}
}

#Webhook: {
	#do:       "webhook"
	#provider: "notify"

	// +usage=Returns nothing
	$returns?: {...}

	$params: {
		// +usage=A Config whose url property is the endpoint, with optional headers
		config: string
		// +usage=The JSON object to POST
		body: {...}
	}
}
