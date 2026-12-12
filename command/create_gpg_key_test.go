package command

import (
	"encoding/json"
	"testing"
)

const keysGpgKeysPath = "/2.0/users/" + keysUserUUID + "/gpg-keys"

const keysArmoredKey = "-----BEGIN PGP PUBLIC KEY BLOCK-----\nabc\n-----END PGP PUBLIC KEY BLOCK-----"

func TestRunCreateGpgKey(t *testing.T) {
	tests := []struct {
		name  string
		opts  createGpgKeyOptions
		stdin string
	}{
		{name: "key from flag", opts: createGpgKeyOptions{key: keysArmoredKey, name: "laptop"}},
		{name: "key from stdin", opts: createGpgKeyOptions{name: "laptop"}, stdin: keysArmoredKey + "\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createGpgKeyOpts)
			createGpgKeyOpts = tt.opts
			if tt.stdin != "" {
				keysPipeStdin(t, tt.stdin)
			}
			api := useFakeAPI(t)
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleStatus("POST "+keysGpgKeysPath, 201, `{"fingerprint":"ABCD1234","key_id":"1234","name":"laptop"}`)

			out, err := keysCaptureStdout(t, func() error { return runCreateGpgKey(nil, nil) })
			if err != nil {
				t.Fatalf("runCreateGpgKey() error = %v", err)
			}
			if out != "ABCD1234 1234 [laptop]\n" {
				t.Errorf("output = %q", out)
			}

			var body struct {
				Key  string `json:"key"`
				Name string `json:"name"`
			}
			req := api.lastRequestTo("POST " + keysGpgKeysPath)
			if err := json.Unmarshal([]byte(req.Body), &body); err != nil {
				t.Fatalf("decode body %q: %v", req.Body, err)
			}
			if body.Key != keysArmoredKey || body.Name != "laptop" {
				t.Errorf("body = %s", req.Body)
			}
			if req.Auth != "Bearer test-token" {
				t.Errorf("Authorization = %q", req.Auth)
			}
		})
	}
}

func TestRunCreateGpgKeyErrors(t *testing.T) {
	tests := []struct {
		name  string
		opts  createGpgKeyOptions
		setup func(*fakeAPI)
	}{
		{name: "no key", opts: createGpgKeyOptions{name: "laptop"}},
		{name: "no name", opts: createGpgKeyOptions{key: keysArmoredKey}},
		{name: "current user fails", opts: createGpgKeyOptions{key: keysArmoredKey, name: "laptop"}, setup: func(api *fakeAPI) {
			api.handleError("GET " + keysUserPath)
		}},
		{name: "API error", opts: createGpgKeyOptions{key: keysArmoredKey, name: "laptop"}, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleStatus("POST "+keysGpgKeysPath, 400, `{"type":"error","error":{"message":"invalid key"}}`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createGpgKeyOpts)
			createGpgKeyOpts = tt.opts
			keysPipeStdin(t, "")
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := keysCaptureStdout(t, func() error { return runCreateGpgKey(nil, nil) }); err == nil {
				t.Error("runCreateGpgKey() error = nil, want error")
			}
		})
	}
}
