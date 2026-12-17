package deliver

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"html"
	"log"
	"mime/quotedprintable"
	"net/smtp"
	"sort"
	"strings"

	"github.com/Shigugu/go-findajob/internal/model"
)

type Scored struct {
	Offer model.Offer
	Score int
}

type Mailer struct {
	Host, User, Pass, From, To string // SMTP Infomaniak : mail.infomaniak.com:587 STARTTLS
	Max                        int    // nb max d'offres envoyées ; <= 0 => 10
}

func (m *Mailer) SendTop5(scored []Scored) error {
	if len(scored) == 0 {
		return fmt.Errorf("Pas d'offre retenue, pas d'envoi de mail")
	}
	limit := m.Max
	if limit <= 0 {
		limit = 10
	}
	top := topN(scored, limit)

	msg, err := buildMessage(top, m.From, m.To)
	if err != nil {
		return err
	}

	auth := smtp.PlainAuth("", m.User, m.Pass, m.Host)
	log.Printf("smtp: envoi vers %s:587 (de %s à %s, %d offres)", m.Host, m.From, m.To, len(top))
	return smtp.SendMail(m.Host+":587", auth, m.From, []string{m.To}, []byte(msg))
}

// topN trie par score décroissant et limite à n offres.
func topN(scored []Scored, n int) []Scored {
	sort.Slice(scored, func(i, j int) bool { return scored[i].Score > scored[j].Score })
	if len(scored) > n {
		return scored[:n]
	}
	return scored
}

func buildMessage(top []Scored, from, to string) (string, error) {
	boundary, err := randomBoundary()
	if err != nil {
		return "", fmt.Errorf("boundary multipart: %w", err)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Subject: [missions] Top %d du jour\r\n", len(top))
	b.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=%q\r\n", boundary)
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\n\r\n", from, to)

	// Partie texte brut, en quoted-printable : les URLs longues dépassent la
	// limite de 998 octets par ligne (RFC 5321) et le serveur SMTP les coupe
	// sinon, ce qui casse le lien. L'encodage QP insère des soft breaks (=\r\n)
	// que les clients mail retirent à l'affichage.
	fmt.Fprintf(&b, "--%s\r\n", boundary)
	b.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\n")
	b.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	if err := writeQP(&b, plainBody(top)); err != nil {
		return "", err
	}

	// Partie HTML : chaque titre est un lien <a href>, l'URL reste intacte
	// dans l'attribut même si le texte affiché passe à la ligne.
	fmt.Fprintf(&b, "\r\n--%s\r\n", boundary)
	b.WriteString("Content-Type: text/html; charset=\"utf-8\"\r\n")
	b.WriteString("Content-Transfer-Encoding: quoted-printable\r\n\r\n")
	if err := writeQP(&b, htmlBody(top)); err != nil {
		return "", err
	}
	fmt.Fprintf(&b, "\r\n--%s--\r\n", boundary)
	return b.String(), nil
}

func plainBody(top []Scored) string {
	var body strings.Builder
	for i, s := range top {
		fmt.Fprintf(&body, "%d. %s — %s (score %d)\n   %s\n",
			i+1, s.Offer.Title, s.Offer.Company, s.Score, s.Offer.URL)
	}
	return body.String()
}

func htmlBody(top []Scored) string {
	var body strings.Builder
	body.WriteString("<html><body>\n")
	for i, s := range top {
		title := html.EscapeString(s.Offer.Title)
		if title == "" {
			title = html.EscapeString(s.Offer.URL)
		}
		fmt.Fprintf(&body, "<p>%d. <a href=\"%s\">%s</a> — %s (score %d)</p>\n",
			i+1, html.EscapeString(s.Offer.URL), title, html.EscapeString(s.Offer.Company), s.Score)
	}
	body.WriteString("</body></html>\n")
	return body.String()
}

func writeQP(w *strings.Builder, body string) error {
	qp := quotedprintable.NewWriter(w)
	if _, err := qp.Write([]byte(strings.ReplaceAll(body, "\n", "\r\n"))); err != nil {
		return fmt.Errorf("encodage quoted-printable: %w", err)
	}
	if err := qp.Close(); err != nil {
		return fmt.Errorf("clôture quoted-printable: %w", err)
	}
	return nil
}

func randomBoundary() (string, error) {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf[:]), nil
}
