package scoring

import (
	"strings"
	"time"

	"github.com/Shigugu/go-findajob/internal/model"
)

// Criteria rassemble tous les paramètres du scoring. Ils sont chargés
// depuis l'environnement (variables SCORE_*, voir internal/config).
type Criteria struct {
	MinTJM            int // TJM publié en dessous : offre éliminée
	TargetTJM         int // TJM >= cible : bonus
	TargetTJMPts      int
	UnpublishedTJMPts int // TJM non publié : bonus réduit, pas éliminé

	MainStack      []string // mots-clés stack principale (sous-chaîne, insensible à la casse)
	MainStackPts   int
	SecondStack    []string // stack secondaire
	SecondStackPts int

	Keywords    []string // différenciants : bonus par mot-clé trouvé
	KeywordsPts int

	Locations   []string // lieu contenant l'un de ces termes
	Remotes     []string // valeur exacte du champ Remote
	LocationPts int

	StartBefore time.Time // démarrage avant cette date : bonus
	StartPts    int

	DurationMin int
	DurationMax int
	DurationPts int
	KeepMin     int // seuil plancher pour garder l'offre
}

// Score attribue des points selon les critères et indique si l'offre est gardée.
func (c Criteria) Score(o model.Offer) (score int, keep bool) {
	// Éliminatoires durs.
	if o.TJMMax > 0 && o.TJMMax < c.MinTJM {
		return 0, false
	}

	// Stack.
	joined := strings.ToLower(strings.Join(o.Stack, " ") + " " + o.Title + " " + o.Description)
	if containsAny(joined, c.MainStack) {
		score += c.MainStackPts
	}
	if containsAny(joined, c.SecondStack) {
		score += c.SecondStackPts
	}

	// TJM.
	switch {
	case o.TJMMax >= c.TargetTJM:
		score += c.TargetTJMPts
	case o.TJMMax == 0: // TJM non publié → à vérifier, pas éliminé
		score += c.UnpublishedTJMPts
	}

	// Lieu / remote.
	remote := false
	for _, r := range c.Remotes {
		if r != "" && o.Remote == r {
			remote = true
			break
		}
	}
	if containsAny(strings.ToLower(o.Location), c.Locations) || remote {
		score += c.LocationPts
	}

	// Démarrage.
	if !o.StartDate.IsZero() && o.StartDate.Before(c.StartBefore) {
		score += c.StartPts
	}

	// Durée.
	if o.DurationMonths >= c.DurationMin && o.DurationMonths <= c.DurationMax {
		score += c.DurationPts
	}

	// Différenciants profil : bonus par mot-clé trouvé.
	for _, kw := range c.Keywords {
		if kw != "" && strings.Contains(joined, strings.ToLower(kw)) {
			score += c.KeywordsPts
		}
	}

	return score, score >= c.KeepMin
}

func containsAny(hay string, needles []string) bool {
	for _, n := range needles {
		if n != "" && strings.Contains(hay, strings.ToLower(n)) {
			return true
		}
	}
	return false
}
