// AWS keys for vela/http: every request naming this Config is signed with
// Signature V4, after assuming roleARN where it is set.
metadata: {
	name:        "aws-sigv4"
	alias:       "AWS Signature V4"
	description: "AWS keys vela/http signs the requests that name this Config with, optionally assuming a role first."
	scope:       "namespace"
	sensitive:   true
}

template: {
	parameter: {
		// +usage=The region requests are signed for, such as eu-west-1
		region: string & =~"^[a-z0-9-]+$"
		// +usage=The service requests are signed for, such as s3 or sqs
		service: string & =~"^[a-z0-9-]+$"
		// +usage=The access key ID
		accessKeyID: string & =~"."
		// +usage=The secret access key
		secretAccessKey: string & =~"."
		// +usage=A session token, for temporary keys
		sessionToken?: string
		// +usage=A role to assume with these keys; requests are then signed as the role
		roleARN?: string & =~"^arn:aws[a-z-]*:iam::[0-9]{12}:role/.+"
		// +usage=The external ID the role's trust policy asks for
		externalID?: string
	}
}
