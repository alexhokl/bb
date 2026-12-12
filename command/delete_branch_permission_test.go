package command

import (
	"net/http"
	"testing"
)

func TestRunDeleteBranchPermission(t *testing.T) {
	restore(t, &deleteBranchPermissionOpts)
	deleteBranchPermissionOpts = deleteBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42}
	api := useFakeAPI(t)
	api.handleStatus("DELETE "+repoBranchRestrictionsPath+"/42", http.StatusNoContent, "")

	out, err := captureStdout(t, func() error { return runDeleteBranchPermission(nil, nil) })
	if err != nil {
		t.Fatalf("runDeleteBranchPermission() error = %v", err)
	}
	assertContains(t, out, "Branch permission rule deleted successfully")
}

func TestRunDeleteBranchPermissionErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   deleteBranchPermissionOptions
		status int
		noGit  bool
	}{
		{name: "no ID", opts: deleteBranchPermissionOptions{workspace: "ws", slug: "repo"}},
		{name: "not a git repository", opts: deleteBranchPermissionOptions{id: 42}, noGit: true},
		{name: "not found", opts: deleteBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42}, status: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteBranchPermissionOpts)
			deleteBranchPermissionOpts = tt.opts
			if tt.noGit {
				repoNoGitRepo(t)
			}
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("DELETE "+repoBranchRestrictionsPath+"/42", tt.status, `{"error":{}}`)
			}
			repoRunExpectError(t, "runDeleteBranchPermission()", func() error { return runDeleteBranchPermission(nil, nil) })
		})
	}
}
