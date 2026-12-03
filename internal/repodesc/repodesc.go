// Package repodesc keeps what each repository is, in a few sentences: the
// description the user wrote, or one a provider wrote for them, shown in
// the repository's detail. A forge's own description is the forge's and
// stays where it is; this one is unagit's, kept on this machine in
// descriptions.json beside the indexes - state, not configuration, as a
// provider writes it without being asked each time.
//
// Nothing here draws anything or asks a server. A Provider is what writes
// a description: the unibox integration is one (unibox repo describe
// --ai), and more can stand beside it.
package repodesc

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/tobola/unagit/internal/index"
)

// Description is what a repository is. By is the provider that wrote it,
// "" when the user did; a provider's text edited by hand and saved is the
// user's from then on, so no provider writes over it unasked.
type Description struct {
	Text string    `json:"text"`
	By   string    `json:"by,omitempty"`
	At   time.Time `json:"at"`
}

// Manual reports whether the user wrote it.
func (d Description) Manual() bool { return d.By == "" }

// Repo is a repository as a provider is told it: which server and path,
// and where it is - its address to clone, its page, its clone on disk.
type Repo struct {
	Instance string
	Path     string
	URL      string
	WebURL   string
	Dir      string
}

// Key is the repository's key in the store.
func (r Repo) Key() string { return Key(r.Instance, r.Path) }

// Key names a repository in the store: a path alone cannot tell two
// servers apart.
func Key(instance, path string) string { return instance + " " + path }

// Provider writes a repository's description. ID is what the store
// records as By, Name what the user is shown; Describe may take minutes
// and tells what it does through progress.
type Provider interface {
	ID() string
	Name() string
	Describe(ctx context.Context, r Repo, progress func(string)) (string, error)
}

// file is descriptions.json.
type file struct {
	Descriptions map[string]Description `json:"descriptions"`
}

// Store is the descriptions, read once and written whole on each change.
type Store struct {
	path string
	mu   sync.Mutex
	all  map[string]Description
}

// Open reads the store at path; a missing file is an empty store.
func Open(path string) (*Store, error) {
	f, err := index.Load[file](path)
	if err != nil {
		return &Store{path: path, all: map[string]Description{}}, err
	}
	if f.Descriptions == nil {
		f.Descriptions = map[string]Description{}
	}
	return &Store{path: path, all: f.Descriptions}, nil
}

// Get is a repository's description, if it has one.
func (s *Store) Get(key string) (Description, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	d, ok := s.all[key]
	return d, ok
}

// Set writes a repository's description; an empty text takes it away.
func (s *Store) Set(key string, d Description) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	d.Text = strings.TrimSpace(d.Text)
	if d.Text == "" {
		delete(s.all, key)
	} else {
		if d.At.IsZero() {
			d.At = time.Now()
		}
		s.all[key] = d
	}
	return index.Save(s.path, file{Descriptions: s.all})
}
