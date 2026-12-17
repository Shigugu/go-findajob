package connector

import (
	"context"

	"github.com/Shigugu/go-findajob/internal/model"
)

// Fetcher est implémenté par chaque source (sitemap, IMAP, API...).
// Un nouveau connecteur = une méthode Fetch, rien d'autre à toucher.
type Fetcher interface {
	Name() string
	Fetch(ctx context.Context) ([]model.Offer, error)
}
