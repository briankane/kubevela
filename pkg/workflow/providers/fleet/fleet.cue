// fleet.cue

// How a cluster stands.
#Cluster: {
	name:      string
	namespace: string
	labels: [string]: string
	// Connected, Disconnected or Unknown.
	connection: string
	// Since when it has given no answer. Empty while it does.
	unansweredSince: string
	// The ClusterBlueprint it follows. revision is empty unless its blueprintRef names one.
	blueprint: {
		name:     string
		revision: string
	}
	// The revision it is to be on, and the one it was last sent.
	assignedRevision:   string
	dispatchedRevision: string
	// Of what its blueprint puts on it.
	health: {
		status:  string
		message: string
	}
	planes: [...{
		name:     string
		revision: string
		phase:    string
		message:  string
		outputs: [string]: string
	}]
	// The ClusterPool it is a member of, and its number there.
	pool:   string
	index?: int
}

// How clusters of a rollout stand.
#RolloutClusters: {
	names: [...string]
	clusters: [...{
		name: string
		// The step that has it. Empty until one does.
		step: string
		// The revisions it moves between.
		from: string
		to:   string
		// Times, such as 2006-01-02T15:04:05Z. Empty until then.
		movedAt:      string
		healthySince: string
		// Whether it was put back on the revision it was on.
		putBack: bool
		// Waiting, Moving, Moved, Failed or PassedOver.
		status:  string
		message: string
	}]
	...
}

// How a rollout stands.
#Rollout: {
	#RolloutClusters
	name:      string
	namespace: string
	blueprint: string
	// The ClusterBlueprintRevision it moves clusters to. Empty until it starts.
	revision: string
	// Those that it is for where its steps start others, each with the revision settled as it started. Empty where it says none.
	blueprints: [...{
		name:     string
		revision: string
	}]
	// Pending, Progressing, Paused, Succeeded, Failed or RolledBack. Empty until KubeVela has seen it.
	phase:   string
	message: string
	...
}

// How a pool stands.
#Pool: {
	name:      string
	namespace: string
	// Whether load decides replicas.
	autoscaling: bool
	// How many members there should be, how many there are but for those leaving, and how many of them are ready.
	replicas: int
	current:  int
	ready:    int
	// Whether every member it should have is there and ready, and none is still to be replaced for a changed template.
	settled: bool
	message: string
	members: [...{
		name:   string
		index?: int
		// Creating, Joining, Ready, NotReady or Leaving.
		phase:   string
		message: string
	}]
	...
}

// Reads a SpokeCluster: how it is connected, what it is to run and what it runs, and how healthy that is. Not how it is reached.
#GetCluster: {
	#provider: "fleet"
	#do:       "get-cluster"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
	}

	$returns?: {
		// The rest is empty where this is false.
		found: bool
		#Cluster
	}
}

// Says whether a cluster has data that would go with it: volume claims that are bound, but for those marked as disposable.
#ClusterData: {
	#provider: "fleet"
	#do:       "cluster-data"

	$params: {
		// The SpokeCluster, and its namespace: the running workflow's, if left out.
		name:       string
		namespace?: string
		// The namespaces on it to look in. All of them, if left out.
		namespaces?: [...string]
	}

	$returns?: {
		found: bool
		// False only where the cluster was asked and has none. It is true for one that doesn't answer or isn't there.
		data: bool
		claims: [...{
			name:      string
			namespace: string
		}]
		// The claims, or why nobody can tell.
		message: string
	}
}

// Reads the SpokeClusters of a namespace, by name. It fails rather than leave any out: there may be 500.
#ListClusters: {
	#provider: "fleet"
	#do:       "list-clusters"

	$params: {
		// The running workflow's, if left out.
		namespace?: string
		// All of them, if left out.
		labels?: [string]: string
	}

	$returns?: clusters: [...#Cluster]
}

// Reads a ClusterBlueprint and what was published of it.
#GetBlueprint: {
	#provider: "fleet"
	#do:       "get-blueprint"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
	}

	$returns?: {
		// The rest is empty where this is false.
		found:     bool
		name:      string
		namespace: string
		// The name of the ClusterBlueprintRevision that clusters are given when nothing names another.
		latestRevision: string
		// The highest version first.
		revisions: [...{
			name:    string
			version: string
		}]
	}
}

// The ClusterRollout that the step is of. In a step of a ClusterRollout only.
#CurrentRollout: {
	#provider: "fleet"
	#do:       "current-rollout"

	$params: {}

	$returns?: #Rollout
}

// Takes clusters of the running ClusterRollout for the step, and moves none of them. A cluster is in the first step that takes
// it. Asked again, a step gets those it has already. In a step of a ClusterRollout only.
#SelectClusters: {
	#provider: "fleet"
	#do:       "select-clusters"

	$params: {
		// The labels of the clusters to take. Every cluster no step before it has, if left out.
		matchLabels?: [string]: string
		// How many to take at most.
		maxClusters?: int & >0
	}

	$returns?: #RolloutClusters
}

// Moves clusters of the running ClusterRollout to its revision, and does not wait for them to be healthy. One whose blueprint
// requires another cluster that is not ready is moved once it is. It fails when one is not of the rollout. In a step of a
// ClusterRollout only.
#MoveClusters: {
	#provider: "fleet"
	#do:       "move-clusters"

	$params: {
		// Their names, such as #SelectClusters returns.
		clusters: [...string]
		// How long each may wait for the clusters it requires. 10m, if left out.
		timeout?: string
	}

	$returns?: #RolloutClusters
}

// Has the step wait until each cluster that the running ClusterRollout moved is healthy. It fails when one is not in time. In a
// step of a ClusterRollout only.
#WaitClusters: {
	#provider: "fleet"
	#do:       "wait-clusters"

	$params: {
		// Their names. Every cluster the rollout moved, if left out.
		clusters?: [...string]
		// How long each has to be healthy, such as 10m, from when it was moved.
		timeout: string
		// How long each has to stay healthy, such as 5m.
		healthyFor?: string
	}

	$returns?: #RolloutClusters
}

// Selects clusters of the running ClusterRollout, moves them to its revision and has the step wait until each is healthy, a few
// at a time if asked. It fails when one is not in time. #SelectClusters, #MoveClusters and #WaitClusters in one. In a step of a
// ClusterRollout only.
#RollClusters: {
	#provider: "fleet"
	#do:       "roll-clusters"

	$params: {
		// The labels of the clusters to move. Every cluster no step before it has, if left out.
		matchLabels?: [string]: string
		// How many to move at most.
		maxClusters?: int & >0
		// How many are on their way at a time. All of them, if left out.
		batchSize?: int & >0
		// How long each has to be healthy, such as 10m, from when it was moved.
		timeout: string
		// How long each has to stay healthy, such as 5m.
		healthyFor?: string
	}

	$returns?: #RolloutClusters
}

// Puts back clusters that the running ClusterRollout moved, and has the step wait until each that is connected is healthy again.
// Where it starts others, it undoes those, the last started first, and its clusters cannot be named.
// In a step of a ClusterRollout only.
#UndoRollout: {
	#provider: "fleet"
	#do:       "undo-rollout"

	$params: {
		// Their names. Every cluster the rollout moved, if left out.
		clusters?: [...string]
		// How long each has to be healthy again, such as 10m.
		timeout: string
	}

	$returns?: #RolloutClusters
}

// Creates a ClusterRollout, once for as long as the step runs, and does not wait for it. It moves the clusters that whoever the
// step runs for may update. In a step of a ClusterRollout with no targetBlueprint, that one starts it as its own. Where it
// has targetBlueprints and this is of none of them, nothing is started, and name is returned empty.
#StartRollout: {
	#provider: "fleet"
	#do:       "start-rollout"

	$params: {
		// Of the ClusterRollout. If left out, it is made of the workflow's name and the run of the step, so a step that starts
		// more than one has to name them. In a step of a ClusterRollout it is made of what is asked too, so none has to be named.
		name?: string
		// The running workflow's, if left out.
		namespace?: string
		// The ClusterBlueprint whose clusters move.
		blueprint: string
		// The ClusterBlueprintRevision they move to. The newest published, if left out.
		revision?: string
		// The ClusterRolloutStrategy it goes by. Every cluster at once, if left out.
		strategy?: string
		// The labels of the clusters to move. All that follow the blueprint, if left out.
		matchLabels?: [string]: string
		// Whether it may take a cluster out of the versions that other clusters require of it.
		breakRequirements?: bool
	}

	$returns?: {
		name:      string
		namespace: string
	}
}

// Reads a ClusterRollout and how its clusters stand.
#GetRollout: {
	#provider: "fleet"
	#do:       "get-rollout"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
	}

	$returns?: {
		// The rest is empty where this is false.
		found: bool
		// Whether it has ended.
		over: bool
		#Rollout
	}
}

// Has the step wait until a ClusterRollout has ended. It fails where the rollout failed or was rolled back, or there is none.
// The empty name that #StartRollout returns where it starts nothing is nothing to wait for.
#WaitRollout: {
	#provider: "fleet"
	#do:       "wait-rollout"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
	}

	$returns?: {
		found: bool
		over:  bool
		#Rollout
	}
}

// Creates a ClusterRollout and has the step wait until it has ended. It fails where the rollout failed or was rolled back.
// #StartRollout and #WaitRollout in one. In a step of a ClusterRollout with no targetBlueprint, that one starts it as its own.
// Where it has targetBlueprints and this is of none of them, nothing is started, and found is false.
#RunRollout: {
	#provider: "fleet"
	#do:       "run-rollout"

	$params: {
		// Of the ClusterRollout. If left out, it is made of the workflow's name and the run of the step, so a step that starts
		// more than one has to name them. In a step of a ClusterRollout it is made of what is asked too, so none has to be named.
		name?: string
		// The running workflow's, if left out.
		namespace?: string
		// The ClusterBlueprint whose clusters move.
		blueprint: string
		// The ClusterBlueprintRevision they move to. The newest published, if left out.
		revision?: string
		// The ClusterRolloutStrategy it goes by. Every cluster at once, if left out.
		strategy?: string
		// The labels of the clusters to move. All that follow the blueprint, if left out.
		matchLabels?: [string]: string
		// Whether it may take a cluster out of the versions that other clusters require of it.
		breakRequirements?: bool
	}

	$returns?: {
		found: bool
		over:  bool
		#Rollout
	}
}

// Reads a ClusterPool and its members.
#GetPool: {
	#provider: "fleet"
	#do:       "get-pool"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
	}

	$returns?: {
		// The rest is empty where this is false.
		found: bool
		#Pool
	}
}

// Reads the ClusterPools of a namespace, by name. It fails rather than leave any out: there may be 500.
#ListPools: {
	#provider: "fleet"
	#do:       "list-pools"

	$params: {
		// The running workflow's, if left out.
		namespace?: string
		// All of them, if left out.
		labels?: [string]: string
	}

	$returns?: pools: [...#Pool]
}

// Changes how many members a ClusterPool has, and does not wait for them. It fails where the pool is sized by its load.
#ScalePool: {
	#provider: "fleet"
	#do:       "scale-pool"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
		replicas:   int & >=0
	}

	$returns?: {
		found: bool
		#Pool
	}
}

// Has the step wait until every member that a ClusterPool should have is there and ready. It fails where there is no such pool.
#WaitPool: {
	#provider: "fleet"
	#do:       "wait-pool"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
	}

	$returns?: {
		found: bool
		#Pool
	}
}

// Changes how many members a ClusterPool has, and has the step wait until they are there and ready. #ScalePool and #WaitPool in
// one.
#ScalePoolAndWait: {
	#provider: "fleet"
	#do:       "scale-pool-and-wait"

	$params: {
		name: string
		// The running workflow's, if left out.
		namespace?: string
		replicas:   int & >=0
	}

	$returns?: {
		found: bool
		#Pool
	}
}

// Has one member of a ClusterPool go, once Applications have left it, and another take its place. It does not wait for that. A
// step replaces one member for what it asks, however often it runs again.
#ReplaceMember: {
	#provider: "fleet"
	#do:       "replace-member"

	$params: {
		// Of the ClusterPool.
		name: string
		// The running workflow's, if left out.
		namespace?: string
		// The member by its name, or else by its number. Give one of the two.
		member?: string
		index?:  int & >=0
	}

	$returns?: {
		found: bool
		#Pool

		// The name of the member that goes.
		member: string
		// Whether nothing is left of it.
		gone: bool
	}
}

// Has one member of a ClusterPool go and another take its place, and has the step wait until the member is gone and every
// member that the pool should have is ready. #ReplaceMember and #WaitPool in one.
#ReplaceMemberAndWait: {
	#provider: "fleet"
	#do:       "replace-member-and-wait"

	$params: {
		// Of the ClusterPool.
		name: string
		// The running workflow's, if left out.
		namespace?: string
		// The member by its name, or else by its number. Give one of the two.
		member?: string
		index?:  int & >=0
	}

	$returns?: {
		found: bool
		#Pool

		// The name of the member that goes.
		member: string
		// Whether nothing is left of it.
		gone: bool
	}
}
