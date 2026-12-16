package store

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

// Store persiste les clés de déduplication dans un simple fichier JSON
// (map clé -> première fois vue). Un seul process y accède à la fois.
type Store struct {
	path string

	mu   sync.Mutex
	seen map[string]time.Time
}

func New(path string) (*Store, error) {
	s := &Store{path: path, seen: map[string]time.Time{}}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil // première exécution
		}
		return nil, err
	}
	if err := json.Unmarshal(b, &s.seen); err != nil {
		return nil, err
	}
	return s, nil
}

// Has renvoie true si la clé a déjà été vue, sans l'enregistrer.
func (s *Store) Has(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.seen[key]
	return ok
}

// MarkSeen enregistre la clé et renvoie false si elle existait déjà (donc offre vue).
func (s *Store) MarkSeen(key string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.seen[key]; ok {
		return false, nil
	}
	s.seen[key] = time.Now().UTC()

	if err := s.save(); err != nil {
		delete(s.seen, key) // ne pas garder en mémoire une clé non persistée
		return false, err
	}
	return true, nil
}

// save écrit via un fichier temporaire puis rename : jamais de fichier à moitié écrit.
func (s *Store) save() error {
	b, err := json.Marshal(s.seen)
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Close() error { return nil }
