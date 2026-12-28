package services

import "time"

const clusterDBSizeProbeTimeout = 2 * time.Second

type clusterDBSizeResult struct {
	keys int64
	err  error
}

func summarizeClusterDBSizes(results []clusterDBSizeResult, iterationErr error) (int64, bool) {
	if iterationErr != nil || len(results) == 0 {
		return -1, false
	}

	var total int64
	for _, result := range results {
		if result.err != nil {
			return -1, false
		}
		total += result.keys
	}
	return total, true
}
