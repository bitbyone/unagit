package unibox

import (
	"context"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/tobola/unagit/internal/index"
)

// CatalogRepo is a repository of unibox's catalog: one name and address,
// with the envs whose tasks are given it. One named for every env is one
// row, not one an env.
type CatalogRepo struct {
	IndexedRepo
	Envs []string
}

// Yours reports whether the person named it, rather than the team.
func (r CatalogRepo) Yours() bool { return strings.HasPrefix(r.From, "yours") }

// Everywhere reports whether it is named for every env.
func (r CatalogRepo) Everywhere() bool { return r.From == "yours-all" }

// Catalog reads every env's repositories, side by side, and gives each
// name and address once with the envs that have it. An env whose index
// cannot be read is said in errs by its name; the rest stands.
func (c *Client) Catalog(envs []string) ([]CatalogRepo, map[string]string) {
	lists := make([][]IndexedRepo, len(envs))
	failed := make([]error, len(envs))
	var wg sync.WaitGroup
	for i, env := range envs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lists[i], failed[i] = c.Repos(env)
		}()
	}
	wg.Wait()
	var errs map[string]string
	byKey := map[string]*CatalogRepo{}
	var order []string
	for i, env := range envs {
		if failed[i] != nil {
			if errs == nil {
				errs = map[string]string{}
			}
			errs[env] = failed[i].Error()
			continue
		}
		for _, r := range lists[i] {
			key := r.Name + "\x00" + r.URL
			if have, ok := byKey[key]; ok {
				have.Envs = append(have.Envs, env)
				continue
			}
			byKey[key] = &CatalogRepo{IndexedRepo: r, Envs: []string{env}}
			order = append(order, key)
		}
	}
	out := make([]CatalogRepo, 0, len(order))
	for _, key := range order {
		out = append(out, *byKey[key])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, errs
}

// Added is what repo add said: the name the repository has and whether
// it was not there before.
type Added struct {
	Repo  string `json:"repo"`
	URL   string `json:"url"`
	Added bool   `json:"added"`
}

// AddRepo names an address for every env, or finds it named already.
func (c *Client) AddRepo(ctx context.Context, address string) (Added, error) {
	var out Added
	err := c.JSON(ctx, &out, "repo", "add", address, "-g")
	return out, err
}

// RemoveRepo forgets a repository named for every env.
func (c *Client) RemoveRepo(ctx context.Context, name string) error {
	_, err := c.Do(ctx, "repo", "rm", name, "-g")
	return err
}

// DescribeRepo has unibox's agent read a repository - by its name or
// address - and write what it is, which unibox keeps where the repository
// is named and says here. It takes minutes, in a sandbox.
func (c *Client) DescribeRepo(ctx context.Context, repo string) (string, error) {
	var out struct {
		Description string `json:"description"`
	}
	err := c.JSON(ctx, &out, "repo", "describe", repo, "--ai")
	return out.Description, err
}

// SetRepoDescription writes the person's description of a repository
// where it is named; "" takes it back.
func (c *Client) SetRepoDescription(ctx context.Context, repo, text string) error {
	if strings.TrimSpace(text) == "" {
		text = "-"
	}
	_, err := c.Do(ctx, "repo", "describe", repo, text)
	return err
}

// SameAddress reports whether two forge addresses are one repository,
// whichever way each is written: https or ssh, with .git or without, a
// user before the host or none.
func SameAddress(a, b string) bool {
	ka, kb := AddressKey(a), AddressKey(b)
	return ka != "" && ka == kb
}

// AddressKey is an address as host/path, lower case; "" for a directory.
func AddressKey(address string) string {
	address = strings.TrimSpace(address)
	if address == "" || strings.HasPrefix(address, "/") || strings.HasPrefix(address, "~") || strings.HasPrefix(address, ".") || filepath.IsAbs(address) {
		return ""
	}
	host, path := "", ""
	if u, err := url.Parse(address); err == nil && u.Host != "" {
		host, path = u.Hostname(), u.Path
	} else if at, rest, ok := strings.Cut(address, ":"); ok {
		// scp's form: git@host:group/repo.git
		host, path = at, rest
		if i := strings.LastIndex(host, "@"); i >= 0 {
			host = host[i+1:]
		}
	} else {
		return ""
	}
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	if host == "" || path == "" {
		return ""
	}
	return strings.ToLower(host + "/" + path)
}

// The states of a repository unagit put into the catalog.
const (
	// SyncPending waits for its turn: to be named, then described.
	SyncPending = "pending"
	// SyncDescribing is being described now.
	SyncDescribing = "describing"
	// SyncDone is named and described.
	SyncDone = "done"
	// SyncFailed could not be named or described, twice.
	SyncFailed = "failed"
)

// Synced is a repository of unagit's list that unagit named in the
// catalog: the name unibox gave it, how far it went, and why it stopped
// where it failed.
type Synced struct {
	URL   string    `json:"url"`
	Name  string    `json:"name,omitempty"`
	State string    `json:"state"`
	Error string    `json:"error,omitempty"`
	At    time.Time `json:"at"`
	// Added says unagit named it; one the catalog had already is not
	// forgotten when it leaves unagit's list.
	Added bool `json:"added,omitempty"`
	// Checkout is the clone unagit told unibox is the repository's
	// checkout, which its tasks mount.
	Checkout string `json:"checkout,omitempty"`
}

// SyncState is what unagit did to the catalog: the repositories it
// named, by unagit's key, and the list they were taken from, so only a
// change to that list starts it again.
type SyncState struct {
	Repos map[string]Synced `json:"repos,omitempty"`
	// Listed are the keys of the repositories the last pass took.
	Listed []string `json:"listed,omitempty"`
}

// LoadSync reads what unagit did to the catalog; a missing file is
// nothing done.
func LoadSync(path string) (SyncState, error) {
	s, err := index.Load[SyncState](path)
	if s.Repos == nil {
		s.Repos = map[string]Synced{}
	}
	return s, err
}

// SaveSync writes it whole.
func SaveSync(path string, s SyncState) error { return index.Save(path, s) }
