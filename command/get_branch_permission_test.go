package command

import (
	"net/http"
	"testing"
)

func TestRunGetBranchPermission(t *testing.T) {
	restore(t, &getBranchPermissionOpts)
	getBranchPermissionOpts = getBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42}
	api := useFakeAPI(t)
	api.handleJSON("GET "+repoBranchRestrictionsPath+"/42", `{"id":42,"kind":"push","branch_match_kind":"glob","pattern":"main","branch_type":"x","value":2,
		"users":[{"uuid":"{u1}"}],"groups":[{"slug":"devs"}]}`)

	out, err := captureStdout(t, func() error { return runGetBranchPermission(nil, nil) })
	if err != nil {
		t.Fatalf("runGetBranchPermission() error = %v", err)
	}
	assertContains(t, out, "id\t42", "kind\tpush", "branch_match_kind\tglob", "branch_type\tx", "pattern\tmain", "value\t2", "user\t{u1}", "group\tdevs")
}

func TestRunGetBranchPermissionErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   getBranchPermissionOptions
		status int
		body   string
		noGit  bool
	}{
		{name: "no ID", opts: getBranchPermissionOptions{workspace: "ws", slug: "repo"}},
		{name: "not a git repository", opts: getBranchPermissionOptions{id: 42}, noGit: true},
		{name: "not found", opts: getBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42}, status: http.StatusNotFound, body: `{"error":{}}`},
		{name: "invalid response", opts: getBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42}, status: http.StatusOK, body: `[`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getBranchPermissionOpts)
			getBranchPermissionOpts = tt.opts
			if tt.noGit {
				repoNoGitRepo(t)
			}
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("GET "+repoBranchRestrictionsPath+"/42", tt.status, tt.body)
			}
			repoRunExpectError(t, "runGetBranchPermission()", func() error { return runGetBranchPermission(nil, nil) })
		})
	}
}
