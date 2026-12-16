package model

import "time"

type Offer struct {
	Source         string    `json:"source"`
	ExternalID     string    `json:"external_id"` // clé de dédup stable
	Title          string    `json:"title"`
	Company        string    `json:"company"`
	Stack          []string  `json:"stack"`
	TJMMin         int       `json:"tjm_min"`
	TJMMax         int       `json:"tjm_max"`
	Location       string    `json:"location"`
	Remote         string    `json:"remote"` // "onsite" | "hybrid" | "full" | "unknown"
	StartDate      time.Time `json:"start_date"`
	DurationMonths int       `json:"duration_months"`
	URL            string    `json:"url"`
	PublishedAt    time.Time `json:"published_at"`
	Description    string    `json:"description"`
}
