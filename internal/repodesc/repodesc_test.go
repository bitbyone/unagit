package repodesc

import (
	"path/filepath"
	"testing"
)

func TestADescriptionIsKeptAndTakenAway(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "descriptions.json")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	key := Key("gitlab", "team/api")
	if err := s.Set(key, Description{Text: "  The payments API. \n", By: "unibox"}); err != nil {
		t.Fatal(err)
	}
	again, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	d, ok := again.Get(key)
	if !ok || d.Text != "The payments API." || d.By != "unibox" || d.Manual() || d.At.IsZero() {
		t.Fatalf("read back %+v, %v", d, ok)
	}
	if _, ok := again.Get(Key("github", "team/api")); ok {
		t.Fatal("another server's repository of the same path has a description")
	}
	if err := again.Set(key, Description{Text: " "}); err != nil {
		t.Fatal(err)
	}
	if _, ok := again.Get(key); ok {
		t.Fatal("an empty text kept the description")
	}
}
