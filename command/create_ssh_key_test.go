package command

import (
	"encoding/json"
	"testing"
)

const keysSSHKeysPath = "/2.0/users/" + keysUserUUID + "/ssh-keys"

func TestRunCreateSSHKey(t *testing.T) {
	tests := []struct {
		name  string
		opts  createSSHKeyOptions
		stdin string
	}{
		{name: "key from flag", opts: createSSHKeyOptions{key: "ssh-ed25519 AAAA laptop", label: "laptop"}},
		{name: "key from stdin", opts: createSSHKeyOptions{label: "laptop"}, stdin: "ssh-ed25519 AAAA laptop\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createSSHKeyOpts)
			createSSHKeyOpts = tt.opts
			if tt.stdin != "" {
				keysPipeStdin(t, tt.stdin)
			}
			api := useFakeAPI(t)
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleStatus("POST "+keysSSHKeysPath, 201, `{"uuid":"{k1}","comment":"laptop","label":"laptop"}`)

			out, err := keysCaptureStdout(t, func() error { return runCreateSSHKey(nil, nil) })
			if err != nil {
				t.Fatalf("runCreateSSHKey() error = %v", err)
			}
			assertContains(t, out, "{k1} laptop [laptop]")

			var body struct {
				Key   string `json:"key"`
				Label string `json:"label"`
			}
			req := api.lastRequestTo("POST " + keysSSHKeysPath)
			if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
				t.Fatalf("decode body %q: %v", req.Body, err)
			}
			if body.Key != "ssh-ed25519 AAAA laptop" || body.Label != "laptop" {
				t.Errorf("body = %s", req.Body)
			}
		})
	}
}

func TestRunCreateSSHKeyErrors(t *testing.T) {
	tests := []struct {
		name  string
		opts  createSSHKeyOptions
		setup func(*fakeAPI)
	}{
		{name: "no key", opts: createSSHKeyOptions{label: "laptop"}},
		{name: "current user fails", opts: createSSHKeyOptions{key: "ssh-ed25519 AAAA"}, setup: func(api *fakeAPI) {
			api.handleError("GET " + keysUserPath)
		}},
		{name: "current user has no UUID", opts: createSSHKeyOptions{key: "ssh-ed25519 AAAA"}, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, `{"display_name":"Alex"}`)
		}},
		{name: "API error", opts: createSSHKeyOptions{key: "ssh-ed25519 AAAA"}, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleError("POST " + keysSSHKeysPath)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createSSHKeyOpts)
			createSSHKeyOpts = tt.opts
			keysPipeStdin(t, "")
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := keysCaptureStdout(t, func() error { return runCreateSSHKey(nil, nil) }); err == nil {
				t.Error("runCreateSSHKey() error = nil, want error")
			}
		})
	}
}
