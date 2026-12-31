parameter: {
	// +usage=The major version
	// +ui:label=PostgreSQL Version
	version: *18 | 15 | 16 | 17
	// +usage=One server is enough to develop against. With three, two standbys follow it and one takes over if it fails
	// +ui:label=Servers
	// +ui:optionLabel=1:One
	// +ui:optionLabel=3:Three, for production
	servers: *1 | 3
	// +usage=The disk for each server. It can grow later if the storage class allows it, and never shrink
	// +ui:label=Disk
	// +ui:type=Memory
	disk: *"10Gi" | =~"^[0-9]+(\\.[0-9]+)?([KMGTPE]i|[kMGTPE])?$"
	// +usage=Memory for each server, in MiB. PostgreSQL's own cache is set to a quarter of it
	// +ui:label=Memory (MiB)
	memory: *512 | int & >=256
	// +usage=CPU each server is guaranteed, in cores (0.5) or millicores (500m)
	// +ui:label=CPU
	// +ui:type=CPU
	// +ui:advanced
	cpu: *"250m" | =~"^[0-9]+(\\.[0-9]+)?m?$"
	// +usage=The database to create. It can't be changed later
	// +ui:label=Database
	database: *"app" | =~"^[a-z_][a-z0-9_]*$"
	// +usage=The user that owns it, which the application signs in as. Its password is made for you. It can't be changed later
	// +ui:label=User
	owner: *"app" | =~"^[a-z_][a-z0-9_]*$"
	// +usage=Storage class of the disks. Default: the cluster's own
	// +ui:label=Storage Class
	// +ui:advanced
	storageClass?: string
}
