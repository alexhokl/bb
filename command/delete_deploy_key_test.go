package command

import (
	"net/http"
	"testing"
)

func TestRunDeleteDeployKey(t *testing.T) {
	tests := []struct {
		name string
		opts deleteDeployKeyOptions
		path string
		want string
	}{
		{
			name: "current repository",
			opts: deleteDeployKeyOptions{id: 7},
			path: "/2.0/repositories/ws/repo/deploy-keys/7",
			want: "Access key 7 deleted from repository ws/repo\n",
		},
		{
			name: "project",
			opts: deleteDeployKeyOptions{deployKeyScopeOptions: deployKeyScopeOptions{workspace: "other", projectKey: "PROJ"}, id: 8},
			path: "/2.0/workspaces/other/projects/PROJ/deploy-keys/8",
			want: "Access key 8 deleted from project other/PROJ\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteDeployKeyOpts)
			deleteDeployKeyOpts = tt.opts
			api := keysUseRepo(t)
			api.handle("DELETE "+tt.path, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			})

			out, err := captureStdout(t, func() error { return runDeleteDeployKey(nil, nil) })
			if err != nil {
				t.Fatalf("runDeleteDeployKey() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
			if len(api.requestsTo("DELETE "+tt.path)) != 1 {
				t.Errorf("requests = %v, want one DELETE %s", api.keys(), tt.path)
			}
		})
	}
}

func TestRunDeleteDeployKeyErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     deleteDeployKeyOptions
		apiError bool
	}{
		{name: "invalid ID", opts: deleteDeployKeyOptions{id: 0}},
		{name: "slug and project key", opts: deleteDeployKeyOptions{deployKeyScopeOptions: deployKeyScopeOptions{slug: "repo", projectKey: "PROJ"}, id: 7}},
		{name: "API error", opts: deleteDeployKeyOptions{id: 7}, apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteDeployKeyOpts)
			deleteDeployKeyOpts = tt.opts
			api := keysUseRepo(t)
			if tt.apiError {
				api.handleError("DELETE /2.0/repositories/ws/repo/deploy-keys/7")
			}
			if _, err := captureStdout(t, func() error { return runDeleteDeployKey(nil, nil) }); err == nil {
				t.Error("runDeleteDeployKey() error = nil, want error")
			}
		})
	}
}
