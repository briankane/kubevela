package composition

// #Diff names the fields of desired whose value live does not hold. Only what
// desired sets is compared, recursing into objects, so fields the server fills
// in never count as drift. Lists compare whole.
#Diff: {
	#do:       "diff"
	#provider: "composition"

	$params: {
		desired: {...}
		live: _
	}
	$returns?: {
		fields: [...string]
	}
}

// #Record keeps an object the composition manages outside the cluster, so a
// later apply, read or delete finds it through context.records. The engine
// stores what a resolved #Record holds; the call itself changes nothing.
#Record: {
	#do:       "record"
	#provider: "composition"

	$params: {
		kind: string
		id: {...}
		fields: {...}
	}
	$returns?: {...}
}
