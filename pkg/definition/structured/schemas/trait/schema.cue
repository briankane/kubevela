#Definition: {
	#Common
	podDisruptive?:   bool
	stage?:           "PreDispatch" | "DefaultDispatch" | "PostDispatch"
	appliesTo?:       [...string]
	conflictsWith?:   [...string]
	workloadRefPath?: string
	patch?: {...}
	patchOutputs?: [string]: {...}
	errors?: [...string]
}
