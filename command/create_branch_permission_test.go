package command

import (
	"net/http"
	"testing"
)

const repoBranchRestrictionsPath = "/2.0/repositories/ws/repo/branch-restrictions"

func TestRunCreateBranchPermission(t *testing.T) {
	restore(t, &createBranchPermissionOpts)
	createBranchPermissionOpts = createBranchPermissionOptions{
		workspace: "ws",
		slug:      "repo",
		kind:      "require_approvals_to_merge",
		pattern:   "main",
		value:     2,
		users:     "{u1}, {u2}",
		groups:    "devs",
	}
	api := useFakeAPI(t)
	api.handleStatus("POST "+repoBranchRestrictionsPath, http.StatusCreated, `{"id":42}`)

	out, err := captureStdout(t, func() error { return runCreateBranchPermission(nil, nil) })
	if err != nil {
		t.Fatalf("runCreateBranchPermission() error = %v", err)
	}
	assertContains(t, out, "created successfully with id 42")

	req := api.lastRequestTo("POST " + repoBranchRestrictionsPath)
	if req.Auth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want the saved token", req.Auth)
	}
	body := repoDecodeBody(t, req)
	if body["kind"] != "require_approvals_to_merge" || body["branch_match_kind"] != "glob" || body["pattern"] != "main" || body["value"] != float64(2) {
		t.Errorf("body = %v", body)
	}
	if users, _ := body["users"].([]any); len(users) != 2 {
		t.Errorf("users = %v, want 2 users", body["users"])
	}
	if groups, _ := body["groups"].([]any); len(groups) != 1 || groups[0].(map[string]any)["slug"] != "devs" {
		t.Errorf("groups = %v, want [devs]", body["groups"])
	}
}

func TestRunCreateBranchPermissionFromGitRemote(t *testing.T) {
	restore(t, &createBranchPermissionOpts)
	createBranchPermissionOpts = createBranchPermissionOptions{kind: "push", branchType: "production"}
	newGitRepo(t, "git@bitbucket.org:ws/repo.git")
	api := useFakeAPI(t)
	api.handleStatus("POST "+repoBranchRestrictionsPath, http.StatusCreated, `{"id":1}`)

	if _, err := captureStdout(t, func() error { return runCreateBranchPermission(nil, nil) }); err != nil {
		t.Fatalf("runCreateBranchPermission() error = %v", err)
	}
	body := repoDecodeBody(t, api.lastRequestTo("POST "+repoBranchRestrictionsPath))
	if body["branch_match_kind"] != "branching_model" || body["branch_type"] != "production" {
		t.Errorf("body = %v", body)
	}
	if _, ok := body["value"]; ok {
		t.Errorf("value should be omitted when not given: %v", body)
	}
}

func TestRunCreateBranchPermissionErrors(t *testing.T) {
	valid := createBranchPermissionOptions{workspace: "ws", slug: "repo", kind: "push", pattern: "main"}
	tests := []struct {
		name   string
		opts   createBranchPermissionOptions
		status int
		body   string
		noGit  bool
	}{
		{name: "invalid options", opts: createBranchPermissionOptions{workspace: "ws", slug: "repo"}},
		{name: "not a git repository", opts: createBranchPermissionOptions{kind: "push", pattern: "main"}, noGit: true},
		{name: "API error", opts: valid, status: http.StatusBadRequest, body: `{"error":{}}`},
		{name: "invalid response", opts: valid, status: http.StatusCreated, body: `not json`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createBranchPermissionOpts)
			createBranchPermissionOpts = tt.opts
			if tt.noGit {
				repoNoGitRepo(t)
			}
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("POST "+repoBranchRestrictionsPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runCreateBranchPermission()", func() error { return runCreateBranchPermission(nil, nil) })
		})
	}
}
