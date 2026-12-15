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

type CountPoint struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type SharePoint struct {
	Label      string  `json:"label"`
	Percentage float64 `json:"percentage"`
}

type TagCatalogPoint struct {
	Tag       string  `json:"tag"`
	Questions int64   `json:"questions"`
	Accepted  float64 `json:"accepted"`
}

type YearlyTagPoint struct {
	Period    string  `json:"period"`
	Rank      int32   `json:"rank"`
	Tag       string  `json:"tag"`
	Questions int64   `json:"questions"`
	Accepted  float64 `json:"accepted"`
}

type YearLedgerPoint struct {
	Period           string `json:"period"`
	Authors          int64  `json:"authors"`
	Mentions         int64  `json:"mentions"`
	Tags             int64  `json:"tags"`
	LeadingTag       string `json:"leadingTag"`
	LeadingQuestions int64  `json:"leadingQuestions"`
}

type ResolvedYearPoint struct {
	Period     string  `json:"period"`
	Questions  int64   `json:"questions"`
	Percentage float64 `json:"percentage"`
}
