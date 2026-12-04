package gitlab

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/tobola/unagit/internal/forge"
)

// TestTheUsersOwnNamespaceIsAGroup: GitLab lists no personal namespace
// among the groups, so the user's own comes first, its projects read as
// the user's and its merge requests asked of each project.
func TestTheUsersOwnNamespaceIsAGroup(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v4/groups":
			fmt.Fprint(w, `[{"id":7,"name":"team","path":"team","full_path":"team"}]`)
		case "/api/v4/user":
			fmt.Fprint(w, `{"username":"tobola","name":"Jan"}`)
		case "/api/v4/users/tobola/projects":
			fmt.Fprint(w, `[{"id":31,"path_with_namespace":"tobola/notes"},{"id":32,"path_with_namespace":"tobola/dotfiles"}]`)
		case "/api/v4/projects/31/merge_requests":
			fmt.Fprint(w, `[{"id":901,"iid":1,"title":"Tidy","references":{"full":"tobola/notes!1"}}]`)
		case "/api/v4/projects/32/merge_requests":
			fmt.Fprint(w, `[]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := New(srv.URL, "t")
	ctx := context.Background()
	groups, err := c.Groups(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) != 2 || !groups[0].Personal() || groups[0].FullPath != "tobola" || groups[0].WebURL != srv.URL+"/tobola" || groups[1].FullPath != "team" {
		t.Fatalf("groups = %+v", groups)
	}
	projects, err := c.GroupProjects(ctx, groups[0], true)
	if err != nil || len(projects) != 2 || projects[0].PathWithNamespace != "tobola/notes" {
		t.Fatalf("projects = %+v, %v", projects, err)
	}
	mrs, err := c.GroupMergeRequests(ctx, forge.Group{ID: forge.PersonalGroupID, FullPath: "tobola"}, true)
	if err != nil || len(mrs) != 1 || mrs[0].Title != "Tidy" || mrs[0].ProjectPath != "tobola/notes" {
		t.Fatalf("merge requests = %+v, %v", mrs, err)
	}
}
