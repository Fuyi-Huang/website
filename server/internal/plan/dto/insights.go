package dto

type YearStat struct {
	Year  string `json:"year"`
	Trips int    `json:"trips"`
	Days  int    `json:"days"`
}

type TagStat struct {
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

type ContinentStat struct {
	Name    string `json:"name"`
	Visited int    `json:"visited"`
	Planned int    `json:"planned"`
}

type BadgeStatus struct {
	Title    string `json:"title"`
	Desc     string `json:"desc"`
	Unlocked bool   `json:"unlocked"`
}

type InsightsResponse struct {
	CityCount        int             `json:"cityCount"`
	CountryCount     int             `json:"countryCount"`
	ContinentCount   int             `json:"continentCount"`
	TotalDays        int             `json:"totalDays"`
	TotalSpent       int             `json:"totalSpent"`
	PlanCount        int             `json:"planCount"`
	AnnualGoalCities int             `json:"annualGoalCities"`
	ByYear           []YearStat      `json:"byYear"`
	TopTags          []TagStat       `json:"topTags"`
	ContinentCounts  []ContinentStat `json:"continentCounts"`
	Badges           []BadgeStatus   `json:"badges"`
}
