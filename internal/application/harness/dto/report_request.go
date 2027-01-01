package dto

// ReportRequest selects a plugin's report. Empty concepts select all of them.
type ReportRequest struct {
	Plugin   string
	Concepts []string
}
