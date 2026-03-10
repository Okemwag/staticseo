package worker

// Pipeline stages
const (
	StageDiscoverURLs     = "DISCOVER_URLS"
	StageCrawl            = "CRAWL"
	StageClusterTemplates = "CLUSTER_TEMPLATES"
	StageRenderMeasure    = "RENDER_AND_MEASURE"
	StageStructuredData   = "STRUCTURED_DATA_VALIDATE"
	StageAnalyzeFindings  = "ANALYZE_FINDINGS"
	StageGenerateReport   = "GENERATE_REPORT"
	StageDeltaCompare     = "DELTA_COMPARE"
)

// StageStatus represents the status of a pipeline stage
type StageStatus struct {
	Stage    string
	Status   string // pending, running, completed, failed
	Message  string
	Progress int // 0-100
}
