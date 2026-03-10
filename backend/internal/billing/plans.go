package billing

// Plan represents a subscription plan
type Plan struct {
	ID                string
	Name              string
	MonthlyPriceUSD   int // cents
	YearlyPriceUSD    int // cents
	SiteLimit         int
	CrawlLimit        int
	ScheduleFrequency string
	Features          []string
}

var Plans = map[string]Plan{
	"starter": {
		ID:                "starter",
		Name:              "Starter",
		MonthlyPriceUSD:   2900,  // $29/mo
		YearlyPriceUSD:    29000, // $290/yr ($24.16/mo)
		SiteLimit:         1,
		CrawlLimit:        500,
		ScheduleFrequency: "monthly",
		Features: []string{
			"1 website",
			"500 URLs crawled per audit",
			"Monthly audits",
			"PDF reports",
			"Email notifications",
		},
	},
	"growth": {
		ID:                "growth",
		Name:              "Growth",
		MonthlyPriceUSD:   9900,  // $99/mo
		YearlyPriceUSD:    99000, // $990/yr ($82.50/mo)
		SiteLimit:         5,
		CrawlLimit:        5000,
		ScheduleFrequency: "monthly",
		Features: []string{
			"5 websites",
			"5,000 URLs crawled per audit",
			"Monthly audits",
			"PDF reports",
			"Email notifications",
			"Delta comparisons",
			"Priority support",
		},
	},
	"pro": {
		ID:                "pro",
		Name:              "Pro",
		MonthlyPriceUSD:   29900,  // $299/mo
		YearlyPriceUSD:    299000, // $2,990/yr ($249.16/mo)
		SiteLimit:         20,
		CrawlLimit:        25000,
		ScheduleFrequency: "weekly",
		Features: []string{
			"20 websites",
			"25,000 URLs crawled per audit",
			"Weekly audits",
			"PDF reports",
			"Email notifications",
			"Delta comparisons",
			"API access",
			"White-label reports",
			"Dedicated support",
		},
	},
	"one_time": {
		ID:                "one_time",
		Name:              "One-Time Audit",
		MonthlyPriceUSD:   4900, // $49 one-time
		YearlyPriceUSD:    4900,
		SiteLimit:         1,
		CrawlLimit:        500,
		ScheduleFrequency: "",
		Features: []string{
			"1 website",
			"500 URLs crawled",
			"One-time audit",
			"PDF report",
		},
	},
}

// GetPlan retrieves a plan by ID
func GetPlan(id string) (Plan, bool) {
	plan, exists := Plans[id]
	return plan, exists
}
