package scoring

import (
	"testing"
	"time"

	"github.com/Shigugu/go-findajob/internal/model"
)

// defaultCriteria reproduit les défauts de internal/config.loadScoring().
// Le package scoring ne peut pas importer config (cycle) : si vous changez
// un défaut dans config, changez-le ici aussi.
func defaultCriteria() Criteria {
	return Criteria{
		MinTJM: 550, TargetTJM: 650, TargetTJMPts: 3, UnpublishedTJMPts: 1,

		MainStack:      []string{"php", "symfony"},
		MainStackPts:   3,
		SecondStack:    []string{" go ", "microservice"},
		SecondStackPts: 2,

		Keywords:    []string{"event sourcing", "clean architecture", "event driven", "micro service"},
		KeywordsPts: 1,

		Locations:   []string{"paris"},
		Remotes:     []string{"full", "hybrid"},
		LocationPts: 2,

		StartBefore: time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC),
		StartPts:    2,

		DurationMin: 6, DurationMax: 12, DurationPts: 2,
		KeepMin: 4,
	}
}

// TestScoreScenarios montre le calcul point par point sur des offres types.
func TestScoreScenarios(t *testing.T) {
	c := defaultCriteria()

	cases := []struct {
		name      string
		offer     model.Offer
		wantScore int
		wantKeep  bool
		detail    string
	}{
		{
			name:      "TJM trop bas : éliminé quelle que soit la stack",
			offer:     model.Offer{Title: "Développeur PHP Symfony", TJMMax: 500},
			wantScore: 0, wantKeep: false,
			detail: "TJM 500 < MinTJM 550 → élimination immédiate, score 0",
		},
		{
			name:      "TJM publié sous la cible : aucun point TJM",
			offer:     model.Offer{Title: "Data engineer", TJMMax: 400},
			wantScore: 0, wantKeep: false,
			detail: "TJM publié 400 : ni bonus cible (>= 650) ni bonus non publié (== 0) → 0",
		},
		{
			name:      "TJM non publié : bonus réduit mais pas éliminé",
			offer:     model.Offer{Title: "Data engineer", TJMMax: 0},
			wantScore: 1, wantKeep: false,
			detail: "TJM == 0 → +1 (UnpublishedTJMPts), sous le seuil 4 → refusée",
		},
		{
			name:      "Stack principale seule atteint pile le seuil",
			offer:     model.Offer{Title: "Développeur PHP", TJMMax: 0},
			wantScore: 4, wantKeep: true,
			detail: "php (+3) + TJM non publié (+1) = 4 = KeepMin → gardée",
		},
		{
			name:      "Stack secondaire : ' go ' avec espaces ne matche pas 'pagode'",
			offer:     model.Offer{Title: "Gestionnaire de pagodes", TJMMax: 700},
			wantScore: 3, wantKeep: false,
			detail: "pas de ' go ' (espaces requis) → TJM cible seul (+3) = 3 → refusée",
		},
		{
			name:      "Stack secondaire matchée au milieu d'une phrase",
			offer:     model.Offer{Title: "Devops", Description: "architecture microservice ", TJMMax: 700},
			wantScore: 5, wantKeep: true,
			detail: "microservice (+2) + TJM cible (+3) = 5 → gardée",
		},
		{
			name: "Offre complète : tous les bonus cumulés",
			offer: model.Offer{
				Title: "Développeur Symfony", Location: "Paris 15e", Remote: "hybrid",
				TJMMax: 700, StartDate: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
				DurationMonths: 9, Description: "nous faisons de l'event sourcing",
			},
			wantScore: 13, wantKeep: true,
			detail: "symfony (+3) + hybrid (+2) + TJM 700 (+3) + démarrage (+2) + durée 9 mois (+2) + event sourcing (+1) = 13",
		},
		{
			name:      "Remote : correspondance exacte, 'full remote' ne matche pas 'full'",
			offer:     model.Offer{Title: "Ingénieur", Location: "Lyon", Remote: "full remote", TJMMax: 0},
			wantScore: 1, wantKeep: false,
			detail: "Remote 'full remote' != 'full' (égalité exacte), lieu sans 'paris' → TJM non publié seul (+1)",
		},
		{
			name:      "Location : sous-chaîne, 'Paris 15e' matche 'paris'",
			offer:     model.Offer{Title: "Ingénieur", Location: "Paris 15e", TJMMax: 0},
			wantScore: 3, wantKeep: false,
			detail: "paris (+2) + TJM non publié (+1) = 3 → refusée",
		},
		{
			name:      "Différenciants : bonus par mot-clé trouvé",
			offer:     model.Offer{Title: "Lead dev", Description: "event sourcing et clean architecture", TJMMax: 700},
			wantScore: 5, wantKeep: true,
			detail: "TJM cible (+3) + event sourcing (+1) + clean architecture (+1) = 5",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			score, keep := c.Score(tc.offer)
			if score != tc.wantScore || keep != tc.wantKeep {
				t.Errorf("score = %d, keep = %v ; attendu %d, %v\n%s",
					score, keep, tc.wantScore, tc.wantKeep, tc.detail)
			}
		})
	}
}

// TestScoreBorners vérifie que les bornes des critères sont celles attendues
// (largement incluses, date de démarrage exclue, TJM plancher exclusif).
func TestScoreBorners(t *testing.T) {
	c := defaultCriteria()
	base := model.Offer{Title: "Dev", TJMMax: 700, Remote: "full"} // 3 + 2 = 5 sans durée ni démarrage

	// Durée : bornes 6 et 12 incluses.
	for _, m := range []int{5, 6, 9, 12, 13} {
		o := base
		o.DurationMonths = m
		score, _ := c.Score(o)
		want := 5
		if m >= 6 && m <= 12 {
			want = 7
		}
		if score != want {
			t.Errorf("durée %d mois : score = %d, want %d", m, score, want)
		}
	}

	// Démarrage : strictement avant la date limite, la date limite elle-même non.
	o := base
	o.StartDate = time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)
	if s, _ := c.Score(o); s != 7 {
		t.Errorf("démarrage 31/01 : score = %d, want 7 (+2)", s)
	}
	o.StartDate = time.Date(2027, 2, 1, 0, 0, 0, 0, time.UTC)
	if s, _ := c.Score(o); s != 5 {
		t.Errorf("démarrage le jour de la limite : score = %d, want 5 (Before est strict)", s)
	}

	// TJM : MinTJM exclusif (égalité acceptée), TargetTJM inclusif.
	// Attention à ne pas confondre « éliminé » (score 0, TJM < MinTJM) et
	// « refusé » (score positif mais sous KeepMin).
	o.TJMMax = 550
	if s, _ := c.Score(o); s == 0 {
		t.Error("TJM == MinTJM ne doit pas éliminer (score 0)")
	}
	o.TJMMax = 650
	if s, _ := c.Score(o); s != 5 { // 2 (remote full) + 3 (TJM cible atteinte)
		t.Errorf("TJM == TargetTJM : score = %d, want 5", s)
	}
}

// TestCriteriaCombinations montre la même offre évaluée avec deux jeux de
// critères différents : c'est le contenu des variables SCORE_* qui décide.
func TestCriteriaCombinations(t *testing.T) {
	// Offre Go à Lyon, TJM 400 : éliminée d'office avec les critères PHP par
	// défaut, car TJM 400 < MinTJM 550 — l'élimination prime sur tout bonus.
	offer := model.Offer{Title: "Ingénieur Go", Location: "Lyon", TJMMax: 400}

	php := defaultCriteria()
	if s, keep := php.Score(offer); keep || s != 0 {
		t.Errorf("critères PHP : score = %d keep = %v ; attendu 0 false (TJM 400 < MinTJM 550)", s, keep)
	}

	// Même offre, critères Go plus permissifs (plancher TJM abaissé, stack
	// secondaire retirée pour isoler l'effet de MainStack) : gardée.
	goCriteria := defaultCriteria()
	goCriteria.MinTJM = 300
	goCriteria.MainStack = []string{"go"}
	goCriteria.SecondStack = nil
	goCriteria.KeepMin = 2
	if s, keep := goCriteria.Score(offer); !keep || s != 3 {
		t.Errorf("critères Go : score = %d keep = %v ; attendu 3 true (stack 'go' +3, TJM 400 sous la cible : 0)", s, keep)
	}

	// Le seuil de garde décide seul dans les cas limites : score 3, gardé
	// avec KeepMin 3, refusé avec KeepMin 4.
	goCriteria.KeepMin = 3
	if _, keep := goCriteria.Score(offer); !keep {
		t.Error("KeepMin 3 : score 3 doit être gardé")
	}
	goCriteria.KeepMin = 4
	if _, keep := goCriteria.Score(offer); keep {
		t.Error("KeepMin 4 : score 3 doit être refusé")
	}
}
