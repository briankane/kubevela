// clusterrollout.cue

// Moves clusters of the running ClusterRollout to its revision, and waits until each is healthy. It fails when one is not in
// time. In a step of a ClusterRollout only. The step has the clusters it picked first for as long as it runs. A cluster is in
// the first step that picks it.
#RollClusters: {
	#provider: "clusterrollout"
	#do:       "roll-clusters"

	$params: {
		// The labels of the clusters to move. Every cluster no step before it has, if left out.
		matchLabels?: [string]: string
		// How many to move at most.
		maxClusters?: int & >0
		// How many are on their way at a time. All of them, if left out.
		batchSize?: int & >0
		// How long each has to be healthy, such as 10m.
		timeout: string
	}
}

// Puts back every cluster that the running ClusterRollout moved, and waits until each that is connected is healthy again. In a
// step of a ClusterRollout only.
#UndoRollout: {
	#provider: "clusterrollout"
	#do:       "undo-rollout"

	$params: {
		timeout: string
	}
}
