package domain

func StatusCounts(samples []Sample) map[SampleStatus]int {
	counts := make(map[SampleStatus]int)
	for _, sample := range samples {
		counts[sample.Status]++
	}
	return counts
}
