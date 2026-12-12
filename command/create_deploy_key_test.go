package command

import (
	"encoding/json"
	"testing"
)

const keysDeployKeyJSON = `{"id":7,"key":"ssh-ed25519 AAAA","label":"ci","comment":"build","added_on":"2026-12-01T09:30:00Z","created_by":{"display_name":"Alex"}}`

func TestRunCreateDeployKey(t *testing.T) {
	tests := []struct {
		name  string
		opts  createDeployKeyOptions
		stdin string
		path  string
	}{
		{
			name: "key from flag, current repository",
			opts: createDeployKeyOptions{key: " ssh-ed25519 AAAA \n", label: "ci"},
			path: "/2.0/repositories/ws/repo/deploy-keys",
		},
		{
			name:  "key from stdin, given repository",
			opts:  createDeployKeyOptions{deployKeyScopeOptions: deployKeyScopeOptions{workspace: "other", slug: "mono"}, label: "ci"},
			stdin: "ssh-ed25519 AAAA\n",
			path:  "/2.0/repositories/other/mono/deploy-keys",
		},
		{
			name: "project of the current workspace",
			opts: createDeployKeyOptions{deployKeyScopeOptions: deployKeyScopeOptions{projectKey: "PROJ"}, key: "ssh-ed25519 AAAA", label: "ci"},
			path: "/2.0/workspaces/ws/projects/PROJ/deploy-keys",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createDeployKeyOpts)
			createDeployKeyOpts = tt.opts
			if tt.stdin != "" {
				keysPipeStdin(t, tt.stdin)
			}
			api := keysUseRepo(t)
			api.handleStatus("POST "+tt.path, 201, keysDeployKeyJSON)

			out, err := captureStdout(t, func() error { return runCreateDeployKey(nil, nil) })
			if err != nil {
				t.Fatalf("runCreateDeployKey() error = %v", err)
			}
			assertContains(t, out, "7\tci\tbuild\tadded 2026-12-01 09:30\tnever used\tby Alex")

			var body struct {
				Key   string `json:"key"`
				Label string `json:"label"`
			}
			req := api.lastRequestTo("POST " + tt.path)
			if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
				t.Fatalf("decode body %q: %v", req.Body, err)
			}
			if body.Key != "ssh-ed25519 AAAA" || body.Label != "ci" {
				t.Errorf("body = %s, want the trimmed key and the label", req.Body)
			}
			if req.Auth != "Bearer test-token" {
				t.Errorf("Authorization = %q", req.Auth)
			}
		})
	}
}

func TestRunCreateDeployKeyErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     createDeployKeyOptions
		apiError bool
	}{
		{name: "no key", opts: createDeployKeyOptions{label: "ci"}},
		{name: "no label", opts: createDeployKeyOptions{key: "ssh-ed25519 AAAA", label: " "}},
		{name: "slug and project key", opts: createDeployKeyOptions{deployKeyScopeOptions: deployKeyScopeOptions{slug: "repo", projectKey: "PROJ"}, key: "ssh-ed25519 AAAA", label: "ci"}},
		{name: "API error", opts: createDeployKeyOptions{key: "ssh-ed25519 AAAA", label: "ci"}, apiError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createDeployKeyOpts)
			createDeployKeyOpts = tt.opts
			keysPipeStdin(t, "")
			api := keysUseRepo(t)
			if tt.apiError {
				api.handleError("POST /2.0/repositories/ws/repo/deploy-keys")
			}
			if _, err := captureStdout(t, func() error { return runCreateDeployKey(nil, nil) }); err == nil {
				t.Error("runCreateDeployKey() error = nil, want error")
			}
		})
	}
}
