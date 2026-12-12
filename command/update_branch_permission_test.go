package command

import (
	"net/http"
	"testing"
)

func TestRunUpdateBranchPermission(t *testing.T) {
	tests := []struct {
		name    string
		opts    updateBranchPermissionOptions
		want    map[string]any
		notWant []string
	}{
		{
			name: "pattern",
			opts: updateBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42, kind: "push", pattern: "release/*", value: 1, users: "{u1}", groups: "devs"},
			want: map[string]any{"kind": "push", "branch_match_kind": "glob", "pattern": "release/*", "value": float64(1)},
		},
		{
			name:    "branch type",
			opts:    updateBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42, branchType: "development"},
			want:    map[string]any{"branch_match_kind": "branching_model", "branch_type": "development"},
			notWant: []string{"kind", "pattern", "value", "users", "groups"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updateBranchPermissionOpts)
			updateBranchPermissionOpts = tt.opts
			api := useFakeAPI(t)
			api.handleJSON("PUT "+repoBranchRestrictionsPath+"/42", `{"id":42}`)

			out, err := captureStdout(t, func() error { return runUpdateBranchPermission(nil, nil) })
			if err != nil {
				t.Fatalf("runUpdateBranchPermission() error = %v", err)
			}
			assertContains(t, out, "Branch permission rule 42 updated successfully")
			body := repoDecodeBody(t, api.lastRequestTo("PUT "+repoBranchRestrictionsPath+"/42"))
			for k, v := range tt.want {
				if body[k] != v {
					t.Errorf("body[%s] = %v, want %v", k, body[k], v)
				}
			}
			for _, k := range tt.notWant {
				if _, ok := body[k]; ok {
					t.Errorf("body has %s, want it left out: %v", k, body)
				}
			}
		})
	}
}

func TestRunUpdateBranchPermissionErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   updateBranchPermissionOptions
		status int
		body   string
		noGit  bool
	}{
		{name: "no ID", opts: updateBranchPermissionOptions{workspace: "ws", slug: "repo"}},
		{name: "not a git repository", opts: updateBranchPermissionOptions{id: 42}, noGit: true},
		{name: "API error", opts: updateBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42}, status: http.StatusBadRequest, body: `{"error":{}}`},
		{name: "invalid response", opts: updateBranchPermissionOptions{workspace: "ws", slug: "repo", id: 42}, status: http.StatusOK, body: `nope`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updateBranchPermissionOpts)
			updateBranchPermissionOpts = tt.opts
			if tt.noGit {
				repoNoGitRepo(t)
			}
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("PUT "+repoBranchRestrictionsPath+"/42", tt.status, tt.body)
			}
			repoRunExpectError(t, "runUpdateBranchPermission()", func() error { return runUpdateBranchPermission(nil, nil) })
		})
	}
}
