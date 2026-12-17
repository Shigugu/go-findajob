package config

import (
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Shigugu/go-findajob/internal/deliver"
	"github.com/Shigugu/go-findajob/internal/scoring"
)

type Config struct {
	FreeWorkSitemap                        string
	FreeWorkKeywords                       []string
	FreeWorkExclude                        []string
	IMAPHost                               string
	IMAPPort                               int
	IMAPUser                               string
	IMAPPass                               string
	IMAPBox                                string
	SeenFile                               string
	SMTPHost, SMTPUser, SMTPPass, from, to string
	mailMax                                int
	Scoring                                scoring.Criteria
}

func Load() Config {
	loadDotEnv(".env")

	return Config{
		FreeWorkSitemap: env("FREEWORK_SITEMAP", "https://www.free-work.com/sitemap-job-postings-fr--tech.xml"),
		// Mot-clé = termes séparés par '+' (tous requis) ; mots-clés séparés par ','.
		FreeWorkKeywords: strings.Split(env("FREEWORK_KEYWORDS",
			"developpeur+php,developpeur+symfony,developpeur+backend"), ","),
		// Exclusions : mêmes règles ; une URL correspondant à l'un des
		// mots-clés est ignorée.
		FreeWorkExclude: strings.Split(env("FREEWORK_EXCLUDE",
			"nodejs,java,typescript"), ","),
		IMAPHost: env("IMAP_HOST", "mail.infomaniak.com"),
		IMAPPort: envInt("IMAP_PORT", 993),
		IMAPUser: env("IMAP_USER", ""),
		IMAPPass: env("IMAP_PASS", ""), // mot de passe d'appareil Manager
		IMAPBox:  env("IMAP_BOX", "Recherche boulot"),
		SeenFile: env("SEEN_FILE", "seen.json"),
		SMTPHost: env("SMTP_HOST", "mail.infomaniak.com"),
		SMTPUser: env("SMTP_USER", ""),
		SMTPPass: env("SMTP_PASS", ""),
		from:     env("MAIL_FROM", ""),
		to:       env("MAIL_TO", ""),
		mailMax:  envInt("MAIL_MAX", 10),
		Scoring:  loadScoring(),
	}
}

func (c Config) Mailer() *deliver.Mailer {
	return &deliver.Mailer{
		Host: c.SMTPHost, User: c.SMTPUser, Pass: c.SMTPPass,
		From: c.from, To: c.to,
		Max: c.mailMax,
	}
}

// loadDotEnv lit un fichier .env (clé=valeur) et définit les variables
// absentes de l'environnement : les variables déjà exportées gardent la
// priorité. Fichier absent ou ligne invalide : ignorés silencieusement.
func loadDotEnv(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		return // pas de .env : on utilise l'environnement tel quel
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
			v = v[1 : len(v)-1]
		}
		if _, exists := os.LookupEnv(k); !exists {
			os.Setenv(k, v)
		}
	}
}

// loadScoring lit les variables SCORE_* ; les valeurs par défaut reproduisent
// les critères historiques du scoring.
func loadScoring() scoring.Criteria {
	// SCORE_START_BEFORE vide (ou absent) : StartBefore reste à zéro et le
	// bonus de démarrage est désactivé, sans erreur. Une valeur non vide
	// mais invalide est signalée.
	var startBefore time.Time
	if v := env("SCORE_START_BEFORE", ""); v != "" {
		t, err := time.Parse("2006-01-02", v)
		if err != nil {
			log.Printf("config: SCORE_START_BEFORE invalide : %v", err)
		} else {
			startBefore = t
		}
	}
	return scoring.Criteria{
		MinTJM:            envInt("SCORE_MIN_TJM", 550),
		TargetTJM:         envInt("SCORE_TARGET_TJM", 650),
		TargetTJMPts:      envInt("SCORE_TARGET_TJM_PTS", 3),
		UnpublishedTJMPts: envInt("SCORE_UNPUBLISHED_TJM_PTS", 1),

		MainStack:      list("SCORE_STACK_MAIN", "php,symfony"),
		MainStackPts:   envInt("SCORE_STACK_MAIN_PTS", 3),
		SecondStack:    list("SCORE_STACK_SECOND", " go ,microservice"),
		SecondStackPts: envInt("SCORE_STACK_SECOND_PTS", 2),

		Keywords:    list("SCORE_KEYWORDS", "event sourcing,clean architecture,event-driven"),
		KeywordsPts: envInt("SCORE_KEYWORDS_PTS", 1),

		Locations:   list("SCORE_LOCATIONS", "paris"),
		Remotes:     list("SCORE_REMOTES", "full,hybrid"),
		LocationPts: envInt("SCORE_LOCATION_PTS", 2),

		StartBefore: startBefore,
		StartPts:    envInt("SCORE_START_PTS", 2),

		DurationMin: envInt("SCORE_DURATION_MIN", 6),
		DurationMax: envInt("SCORE_DURATION_MAX", 12),
		DurationPts: envInt("SCORE_DURATION_PTS", 2),

		KeepMin: envInt("SCORE_KEEP_MIN", 4),
	}
}

// list lit une variable en liste séparée par des virgules.
func list(k, def string) []string { return strings.Split(env(k, def), ",") }

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func envInt(k string, def int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}
