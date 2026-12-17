package connector

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"regexp"
	"strings"

	"github.com/emersion/go-imap"
	"github.com/emersion/go-imap/client"
	"github.com/emersion/go-imap/utf7"
	"github.com/emersion/go-message/mail"

	"github.com/Shigugu/go-findajob/internal/model"
)

type IMAP struct {
	Host     string // mail.infomaniak.com
	Port     int    // 993
	Username string // adresse complète
	Password string // mot de passe d'appareil (Manager), pas le mot de passe principal
	Mailbox  string // ex. "Recherche boulot" (dossier dédié aux alertes)
}

func (c *IMAP) Name() string { return "imap-alerts" }

func (c *IMAP) Fetch(ctx context.Context) ([]model.Offer, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	addr := fmt.Sprintf("%s:%d", c.Host, c.Port)
	log.Printf("imap: connexion à %s (utilisateur %s)", addr, c.Username)
	cl, err := client.DialTLS(addr, &tls.Config{ServerName: c.Host})
	if err != nil {
		return nil, fmt.Errorf("imap dial: %w", err)
	}
	defer cl.Logout()

	if err := cl.Login(c.Username, c.Password); err != nil {
		return nil, fmt.Errorf("imap login: %w", err)
	}

	// Les noms de dossiers IMAP sont encodés en UTF-7 modifié (RFC 3501 §5.1.3).
	// Un nom ASCII comme "Recherche boulot" passe tel quel, mais les accents
	// d'un dossier comme "Offres été" doivent être encodés.
	mailbox, err := utf7.Encoding.NewEncoder().String(c.Mailbox)
	if err != nil {
		return nil, fmt.Errorf("imap encode mailbox %q: %w", c.Mailbox, err)
	}

	mbox, err := cl.Select(mailbox, true) // true = lecture seule
	if err != nil {
		return nil, fmt.Errorf("imap select %q: %w", c.Mailbox, err)
	}
	if mbox.Messages == 0 {
		return nil, nil
	}

	// Tous les messages du dossier, du premier au dernier.
	seqset := new(imap.SeqSet)
	seqset.AddRange(1, mbox.Messages)

	// Peek : ne marque pas les messages comme lus (\Seen).
	section := &imap.BodySectionName{Peek: true}

	messages := make(chan *imap.Message, 10)
	fetchDone := make(chan error, 1)
	go func() {
		fetchDone <- cl.Fetch(seqset, []imap.FetchItem{section.FetchItem()}, messages)
	}()

	var out []model.Offer
	for {
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		case err := <-fetchDone:
			if err != nil {
				return nil, fmt.Errorf("imap fetch: %w", err)
			}
			return out, nil
		case msg, ok := <-messages:
			if !ok {
				continue // Fetch est terminé, fetchDone sera servi au prochain tour
			}
			if msg == nil {
				continue
			}
			if o := parseAlert(c.Name(), section, msg.SeqNum, msg); o != nil {
				out = append(out, *o)
			}
		}
	}
}

// parseAlert extrait une offre d'un message d'alerte (Free-work, Collective.work...)
// en parsant les en-têtes et le corps MIME avec go-message.
func parseAlert(source string, section *imap.BodySectionName, seq uint32, msg *imap.Message) *model.Offer {
	lit := msg.GetBody(section)
	if lit == nil {
		return nil
	}
	r, err := mail.CreateReader(lit)
	if err != nil {
		return nil
	}

	o := &model.Offer{Source: source}
	if id := strings.TrimSpace(r.Header.Get("Message-Id")); id != "" {
		o.ExternalID = id // clé de dédup stable
	} else {
		o.ExternalID = fmt.Sprintf("imap-%d", seq)
	}
	if subject, err := r.Header.Subject(); err == nil {
		o.Title = subject
	}
	if froms, err := r.Header.AddressList("From"); err == nil && len(froms) > 0 {
		o.Company = froms[0].Name
		if o.Company == "" {
			o.Company = froms[0].Address
		}
	}
	if d, err := r.Header.Date(); err == nil {
		o.PublishedAt = d
	}

	// Corps : on récupère le texte brut et le premier lien trouvé,
	// en privilégiant text/plain mais avec repli sur text/html.
	var plain, htmlBody string
	for {
		p, err := r.NextPart()
		if err != nil {
			break
		}
		h, ok := p.Header.(*mail.InlineHeader)
		if !ok {
			continue // pièce jointe : on ignore
		}
		body, err := io.ReadAll(p.Body)
		if err != nil {
			continue
		}
		ct, _, _ := h.ContentType()
		switch ct {
		case "text/html":
			htmlBody = string(body)
		default: // text/plain, ou vide sur une partie simple
			if plain == "" {
				plain = string(body)
			}
		}
		if o.URL == "" {
			o.URL = firstURL(string(body))
		}
	}
	if o.URL == "" && htmlBody != "" {
		o.URL = firstURL(htmlBody)
	}
	o.Description = plain
	if o.Description == "" {
		o.Description = stripHTML(htmlBody)
	}
	o.Description = strings.TrimSpace(o.Description)
	return o
}

var (
	reURL  = regexp.MustCompile(`https?://[^\s<>"']+[^\s<>"'.,;)]`)
	reTags = regexp.MustCompile(`<[^>]*>`)
	reWS   = regexp.MustCompile(`\s+`)
)

func firstURL(s string) string {
	if u := reURL.FindString(s); u != "" {
		return u
	}
	return ""
}

func stripHTML(s string) string {
	s = reTags.ReplaceAllString(s, " ")
	s = reWS.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

var _ Fetcher = (*IMAP)(nil)
