package repository

const (
	resourcesForOnePoint = 1000
)

// CalculateRatingResourcesScore calculates user score based on resources spent.
func (r *Repository) CalculateRatingResourcesScore(spentResources uint64) (scoreResourcesPoints uint64) {
	return uint64(float64(spentResources) / resourcesForOnePoint)
}
