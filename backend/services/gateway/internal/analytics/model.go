package analytics

// Point types match the React dashboard in frontend/src/shared/types/analytics.ts.
type ActivityPoint struct {
	Period string `json:"period"`
	Users  int64  `json:"users"`
}

type TechnologyPoint struct {
	Period     string `json:"period"`
	Technology string `json:"technology"`
	Count      int64  `json:"count"`
}

type ResolvedPoint struct {
	Technology string  `json:"technology"`
	Percentage float64 `json:"percentage"`
}

type TopicPoint struct {
	Topic string `json:"topic"`
	Tag   string `json:"tag"`
	Count int64  `json:"count"`
}
