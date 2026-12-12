package command

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/alexhokl/bb/swagger"
)

const repoUserPermissionsQueryPath = "/2.0/user/workspaces/ws/permissions/repositories"

func TestRunGetRepositoryPermission(t *testing.T) {
	tests := []struct {
		name     string
		opts     getRepositoryPermissionOptions
		gitDir   bool
		response string
		want     string
	}{
		{
			name:     "explicit repository",
			opts:     getRepositoryPermissionOptions{workspace: "ws", slug: "repo"},
			response: `{"values":[{"permission":"admin","repository":{"full_name":"ws/repo"}}]}`,
			want:     "admin\tws/repo\n",
		},
		{
			name:     "repository of the git remote, no access",
			gitDir:   true,
			response: `{"values":[]}`,
			want:     "none\tws/repo (no access)\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getRepositoryPermissionOpts)
			getRepositoryPermissionOpts = tt.opts
			if tt.gitDir {
				newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			}
			api := useFakeAPI(t)
			api.handleJSON("GET "+repoUserPermissionsQueryPath, tt.response)

			out, err := captureStdout(t, func() error { return runGetRepositoryPermission(nil, nil) })
			if err != nil {
				t.Fatalf("runGetRepositoryPermission() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
			req := api.lastRequestTo("GET " + repoUserPermissionsQueryPath)
			query, err := url.ParseQuery(req.Query)
			if err != nil {
				t.Fatal(err)
			}
			if got := query.Get("q"); got != `repository.full_name="ws/repo"` {
				t.Errorf("q = %q", got)
			}
			if req.Auth != "Bearer test-token" {
				t.Errorf("Authorization = %q, want the saved token", req.Auth)
			}
		})
	}
}

func TestRunGetRepositoryPermissionErrors(t *testing.T) {
	tests := []struct {
		name   string
		noGit  bool
		status int
		body   string
	}{
		{name: "not a git repository", noGit: true},
		{name: "API error", status: http.StatusUnauthorized, body: `{"error":{}}`},
		{name: "invalid response", status: http.StatusOK, body: `{`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getRepositoryPermissionOpts)
			getRepositoryPermissionOpts = getRepositoryPermissionOptions{workspace: "ws", slug: "repo"}
			if tt.noGit {
				getRepositoryPermissionOpts = getRepositoryPermissionOptions{}
				repoNoGitRepo(t)
			}
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("GET "+repoUserPermissionsQueryPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runGetRepositoryPermission()", func() error { return runGetRepositoryPermission(nil, nil) })
		})
	}
}

func TestRepositoryPermissionQuery(t *testing.T) {
	got := repositoryPermissionQuery("gravitysupplychain", "looker")
	want := `repository.full_name="gravitysupplychain/looker"`
	if got != want {
		t.Errorf("repositoryPermissionQuery() = %q, want %q", got, want)
	}
}

func TestFormatRepositoryPermission(t *testing.T) {
	tests := []struct {
		name        string
		permissions []swagger.RepositoryPermission
		want        string
	}{
		{
			name:        "no access",
			permissions: nil,
			want:        "none\tws/repo (no access)",
		},
		{
			name: "write access",
			permissions: []swagger.RepositoryPermission{
				{Permission: "write", Repository: &swagger.Repository{FullName: "ws/repo"}},
			},
			want: "write\tws/repo",
		},
		{
			name: "other repository only",
			permissions: []swagger.RepositoryPermission{
				{Permission: "admin", Repository: &swagger.Repository{FullName: "ws/other"}},
			},
			want: "none\tws/repo (no access)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatRepositoryPermission("ws", "repo", tt.permissions)
			if got != tt.want {
				t.Errorf("formatRepositoryPermission() = %q, want %q", got, tt.want)
			}
		})
	}
}
