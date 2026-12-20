package naming

// #Name is a resource's name: its team, then its application.
#Name: {
	$params: {
		// +usage=The team that owns the resource
		team: string
		// +usage=The application the resource belongs to
		app: string
	}
	$returns: {
		// +usage=The name
		name: "\($params.team)-\($params.app)"
	}
}
