package connector

import (
	"context"
	"encoding/xml"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"golang.org/x/net/html"

	"github.com/Shigugu/go-findajob/internal/model"
)

type FreeWork struct {
	SitemapURL string // ex. https://www.free-work.com/sitemap.xml  → à confirmer
	Client     *http.Client

	// Keywords : critères d'URL, ex. "developpeur+php" = tous les termes
	// doivent apparaître dans l'URL. Vide = tout accepter.
	Keywords []string

	// Exclude : mêmes règles que Keywords, mais l'URL est rejetée dès qu'un
	// mot-clé correspond. Vide = rien d'exclu.
	Exclude []string

	// IsSeen renvoie true si l'URL a déjà été traitée (seen.json) ;
	// la fiche n'est alors pas re-téléchargée. Nil = tout télécharger.
	IsSeen func(key string) bool
}

type urlSet struct {
	XMLName xml.Name     `xml:"urlset"`
	URLs    []sitemapURL `xml:"url"`
}

type sitemapURL struct {
	Loc     string `xml:"loc"`
	LastMod string `xml:"lastmod"`
}

func (f *FreeWork) Name() string { return "free-work" }

func (f *FreeWork) Fetch(ctx context.Context) ([]model.Offer, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, f.SitemapURL, nil)
	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("freework sitemap: %w", err)
	}
	defer resp.Body.Close()

	var set urlSet
	if err := xml.NewDecoder(resp.Body).Decode(&set); err != nil {
		return nil, fmt.Errorf("freework decode sitemap: %w", err)
	}

	var out []model.Offer
	var candidates int
	for _, u := range set.URLs {
		// Garde-fou : on ne lit que les fiches d'annonces, et on limite le volume.
		if !strings.Contains(u.Loc, "/job-mission/") {
			continue
		}
		candidates++
		if matchesAny(u.Loc, f.Exclude) {
			continue // exclu : pas de requête
		}
		if len(f.Keywords) > 0 && !matchesAny(u.Loc, f.Keywords) {
			continue // hors critères : pas de requête
		}
		if f.IsSeen != nil && f.IsSeen(u.Loc) {
			continue // déjà vue : pas de re-téléchargement
		}
		offer, err := f.fetchOffer(ctx, u.Loc, u.LastMod)
		if err != nil {
			continue // une fiche qui échoue ne doit pas tuer le run
		}
		out = append(out, offer)
	}
	log.Printf("freework: %d fiches candidates, %d correspondant aux critères et nouvelles", candidates, len(out))
	return out, nil
}

// matchesAny renvoie true si l'URL contient tous les termes d'au moins un
// mot-clé. Les termes d'un mot-clé sont séparés par '+', ex. "developpeur+php".
// Liste vide : aucune correspondance (l'appelant décide ce que cela signifie).
func matchesAny(url string, keywords []string) bool {
	if len(keywords) == 0 {
		return false
	}
	lower := strings.ToLower(url)
	for _, kw := range keywords {
		all := true
		for _, term := range strings.Split(strings.ToLower(kw), "+") {
			if term != "" && !strings.Contains(lower, term) {
				all = false
				break
			}
		}
		if all {
			return true
		}
	}
	return false
}

func (f *FreeWork) fetchOffer(ctx context.Context, url, lastMod string) (model.Offer, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	req.Header.Set("User-Agent", "go-findajob-bot/1.0")
	// sending your email address in a FROM header is a courtesy measure, so that you can be contacted by your crawling targets
	// req.Header.Set("From", "<your_email_address>")
	resp, err := f.Client.Do(req)
	if err != nil {
		return model.Offer{}, err
	}
	defer resp.Body.Close()

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return model.Offer{}, err
	}

	o := model.Offer{
		Source:     f.Name(),
		ExternalID: url, // l'URL est la clé stable sur Free-work
		URL:        url,
	}
	if t, _ := time.Parse(time.RFC3339, lastMod); !t.IsZero() {
		o.PublishedAt = t
	}
	// TODO : extraire title/company/stack/TJM via textContent(doc, selector).
	// Écrire un helper textContent(n *html.Node, match func) string.
	o.Title = textContent(doc, byH1)
	return o, nil
}

// --- helpers HTML minimaux (à compléter) ---

func byH1(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == "h1" }

func textContent(n *html.Node, match func(*html.Node) bool) string {
	if n.Type == html.ElementNode && match(n) {
		var sb strings.Builder
		walk(n, &sb)
		return strings.TrimSpace(sb.String())
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if s := textContent(c, match); s != "" {
			return s
		}
	}
	return ""
}

func walk(n *html.Node, sb *strings.Builder) {
	if n.Type == html.TextNode {
		sb.WriteString(n.Data)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walk(c, sb)
	}
}

var _ Fetcher = (*FreeWork)(nil)
