package command

import "testing"

func TestRunListDeployKeys(t *testing.T) {
	tests := []struct {
		name string
		opts deployKeyScopeOptions
		path string
		page string
		want string
	}{
		{
			name: "keys of the current repository",
			path: "/2.0/repositories/ws/repo/deploy-keys",
			page: `{"values":[` + keysDeployKeyJSON + `,{"id":8,"label":"looker"}]}`,
			want: "7\tci\tbuild\tadded 2026-12-01 09:30\tnever used\tby Alex\n8\tlooker\t-\tadded -\tnever used\tby -\n",
		},
		{
			name: "no keys of a project",
			opts: deployKeyScopeOptions{workspace: "other", projectKey: "PROJ"},
			path: "/2.0/workspaces/other/projects/PROJ/deploy-keys",
			page: `{"values":[]}`,
			want: "There are no access keys on project other/PROJ.\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listDeployKeysOpts)
			listDeployKeysOpts = tt.opts
			api := keysUseRepo(t)
			api.handleJSON("GET "+tt.path, tt.page)

			out, err := captureStdout(t, func() error { return runListDeployKeys(nil, nil) })
			if err != nil {
				t.Fatalf("runListDeployKeys() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestRunListDeployKeysErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     deployKeyScopeOptions
		apiError bool
	}{
		{name: "slug and project key", opts: deployKeyScopeOptions{slug: "repo", projectKey: "PROJ"}},
		{name: "API error", apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listDeployKeysOpts)
			listDeployKeysOpts = tt.opts
			api := keysUseRepo(t)
			if tt.apiError {
				api.handleError("GET /2.0/repositories/ws/repo/deploy-keys")
			}
			if _, err := captureStdout(t, func() error { return runListDeployKeys(nil, nil) }); err == nil {
				t.Error("runListDeployKeys() error = nil, want error")
			}
		})
	}
}
