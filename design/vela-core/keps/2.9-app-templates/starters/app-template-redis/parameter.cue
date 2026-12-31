parameter: {
	// +usage=A cache drops the keys used least when it is full, and starts empty after a restart. A store keeps its data on disk, and refuses writes when it is full. It can't be changed later
	// +ui:label=Use It As
	// +ui:optionLabel=cache:A cache
	// +ui:optionLabel=store:A store that keeps its data
	use: *"cache" | "store"
	// +usage=Memory for the server, in MiB. Keys may fill three quarters of it, and the rest is for connections and saving
	// +ui:label=Memory (MiB)
	memory: *256 | int & >=64
	// +usage=The disk for a store, at least twice its memory
	// +ui:label=Disk
	// +ui:type=Memory
	// +ui:showWhen=use == "store"
	disk: *"2Gi" | =~"^[0-9]+(\\.[0-9]+)?([KMGTPE]i|[kMGTPE])?$"
	// +usage=What uninstalling does with a store's data. Kept, a new install of the same name takes it up again
	// +ui:label=When Uninstalled
	// +ui:optionLabel=keep:Keep the data
	// +ui:optionLabel=delete:Delete the data
	// +ui:showWhen=use == "store"
	whenUninstalled: *"keep" | "delete"
	// +usage=Other namespaces whose applications may connect. Its own always may
	// +ui:label=Share With Namespaces
	// +ui:advanced
	shareWith?: [...=~"^[a-z0-9]([-a-z0-9]*[a-z0-9])?$"]
	// +usage=Storage class of a store's disk. Default: the cluster's own
	// +ui:label=Storage Class
	// +ui:showWhen=use == "store"
	// +ui:advanced
	storageClass?: string
}
