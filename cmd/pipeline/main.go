package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Shigugu/go-findajob/internal/config"
	"github.com/Shigugu/go-findajob/internal/connector"
	"github.com/Shigugu/go-findajob/internal/deliver"
	"github.com/Shigugu/go-findajob/internal/model"
	"github.com/Shigugu/go-findajob/internal/store"
)

func main() {
	log.SetOutput(os.Stdout) // logs sur stdout

	cfg := config.Load()

	st, err := store.New(cfg.SeenFile)
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	fetchers := []connector.Fetcher{
		&connector.FreeWork{
			SitemapURL: cfg.FreeWorkSitemap,
			Client:     httpClient(),
			Keywords:   cfg.FreeWorkKeywords,
			Exclude:    cfg.FreeWorkExclude,
			IsSeen:     st.Has,
		},
		&connector.IMAP{
			Host:     cfg.IMAPHost,
			Port:     cfg.IMAPPort,
			Username: cfg.IMAPUser,
			Password: cfg.IMAPPass,
			Mailbox:  cfg.IMAPBox,
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	var scored []deliver.Scored
	scoring := cfg.Scoring
	for _, f := range fetchers {
		offers, err := f.Fetch(ctx)
		if err != nil {
			log.Printf("connector %s: %v", f.Name(), err) // on continue les autres
			continue
		}
		for _, o := range offers {
			fresh, err := st.MarkSeen(dedupKey(o))
			if err != nil || !fresh {
				continue // déjà vue
			}
			if s, keep := scoring.Score(o); keep {
				scored = append(scored, deliver.Scored{Offer: o, Score: s})
			}
		}
	}

	if err := cfg.Mailer().SendTop5(scored); err != nil {
		log.Printf("deliver: %v", err)
	}
	log.Printf("done: %d offres retenues", len(scored))
}

func dedupKey(o model.Offer) string { return o.ExternalID }

// loggingTransport journalise chaque requête HTTP sortante (aller et retour).
type loggingTransport struct{ base http.RoundTripper }

func (t loggingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.base
	if base == nil {
		base = http.DefaultTransport
	}
	start := time.Now()
	log.Printf("http -> %s %s", req.Method, req.URL)
	resp, err := base.RoundTrip(req)
	if err != nil {
		log.Printf("http <- %s %s : erreur après %s : %v",
			req.Method, req.URL, time.Since(start).Round(time.Millisecond), err)
		return nil, err
	}
	log.Printf("http <- %s %s : %s en %s",
		req.Method, req.URL, resp.Status, time.Since(start).Round(time.Millisecond))
	return resp, nil
}

func httpClient() *http.Client {
	return &http.Client{Timeout: 20 * time.Second, Transport: loggingTransport{}}
}
