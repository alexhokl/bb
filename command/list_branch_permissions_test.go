package command

import (
	"fmt"
	"net/http"
	"testing"
)

func TestRunListBranchPermissions(t *testing.T) {
	restore(t, &listBranchPermissionsOpts)
	listBranchPermissionsOpts = listBranchPermissionsOptions{workspace: "ws", slug: "repo", kind: "push", pattern: "main"}
	api := useFakeAPI(t)
	api.handle("GET "+repoBranchRestrictionsPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			_, _ = fmt.Fprint(w, `{"values":[{"id":2,"kind":"push","branch_match_kind":"branching_model","branch_type":"production","groups":[{"slug":"a"},{"slug":"b"}]}]}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"values":[{"id":1,"kind":"push","branch_match_kind":"glob","pattern":"main","value":3,"users":[{"uuid":"u"}]}],"next":%q}`,
			api.URL(repoBranchRestrictionsPath+"?page=2"))
	})

	out, err := captureStdout(t, func() error { return runListBranchPermissions(nil, nil) })
	if err != nil {
		t.Fatalf("runListBranchPermissions() error = %v", err)
	}
	assertContains(t, out, "ID", "PATTERN/TYPE", "main", "1 user", "production", "2 groups")
	requests := api.requestsTo("GET " + repoBranchRestrictionsPath)
	if len(requests) != 2 {
		t.Fatalf("requests = %d, want 2 pages", len(requests))
	}
	if requests[0].Query != "kind=push&pattern=main" {
		t.Errorf("query = %q, want kind=push&pattern=main", requests[0].Query)
	}
}

func TestRunListBranchPermissionsPatternOnly(t *testing.T) {
	restore(t, &listBranchPermissionsOpts)
	listBranchPermissionsOpts = listBranchPermissionsOptions{workspace: "ws", slug: "repo", pattern: "main"}
	api := useFakeAPI(t)
	api.handleJSON("GET "+repoBranchRestrictionsPath, `{"values":[]}`)

	out, err := captureStdout(t, func() error { return runListBranchPermissions(nil, nil) })
	if err != nil {
		t.Fatalf("runListBranchPermissions() error = %v", err)
	}
	assertContains(t, out, "There are no branch permission rules.")
	if q := api.lastRequestTo("GET " + repoBranchRestrictionsPath).Query; q != "pattern=main" {
		t.Errorf("query = %q, want pattern=main", q)
	}
}

func TestRunListBranchPermissionsErrors(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   string
		noGit  bool
	}{
		{name: "not a git repository", noGit: true},
		{name: "API error", status: http.StatusForbidden, body: `{"error":{}}`},
		{name: "invalid response", status: http.StatusOK, body: `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listBranchPermissionsOpts)
			listBranchPermissionsOpts = listBranchPermissionsOptions{workspace: "ws", slug: "repo"}
			if tt.noGit {
				listBranchPermissionsOpts = listBranchPermissionsOptions{}
				repoNoGitRepo(t)
			}
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("GET "+repoBranchRestrictionsPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runListBranchPermissions()", func() error { return runListBranchPermissions(nil, nil) })
		})
	}
}
