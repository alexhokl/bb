package command

import (
	"strings"
	"testing"
)

func TestRunGetPipelineSSHKey(t *testing.T) {
	tests := []struct {
		name string
		opts getPipelineSSHKeyOptions
		path string
	}{
		{name: "current repository", path: keysPipelineConfigPath + "/ssh/key_pair"},
		{name: "given repository", opts: getPipelineSSHKeyOptions{workspace: "other", slug: "mono"}, path: "/2.0/repositories/other/mono/pipelines_config/ssh/key_pair"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineSSHKeyOpts)
			getPipelineSSHKeyOpts = tt.opts
			api := keysUseRepo(t)
			api.handleJSON("GET "+tt.path, `{"public_key":"ssh-rsa AAAA pipelines"}`)

			out, err := captureStdout(t, func() error { return runGetPipelineSSHKey(nil, nil) })
			if err != nil {
				t.Fatalf("runGetPipelineSSHKey() error = %v", err)
			}
			if out != "ssh-rsa AAAA pipelines\n" {
				t.Errorf("output = %q, want the public key alone", out)
			}
		})
	}
}

func TestRunGetPipelineSSHKeyErrors(t *testing.T) {
	path := "GET " + keysPipelineConfigPath + "/ssh/key_pair"
	tests := []struct {
		name    string
		setup   func(*fakeAPI)
		wantMsg string
	}{
		{name: "no key pair", setup: func(api *fakeAPI) { api.handleStatus(path, 404, `{"type":"error"}`) }, wantMsg: "has no Pipelines SSH key pair"},
		{name: "empty public key", setup: func(api *fakeAPI) { api.handleJSON(path, `{}`) }, wantMsg: "has no Pipelines SSH public key"},
		{name: "API error", setup: func(api *fakeAPI) { api.handleError(path) }, wantMsg: "failed to get Pipelines SSH key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getPipelineSSHKeyOpts)
			getPipelineSSHKeyOpts = getPipelineSSHKeyOptions{}
			api := keysUseRepo(t)
			tt.setup(api)
			_, err := captureStdout(t, func() error { return runGetPipelineSSHKey(nil, nil) })
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("runGetPipelineSSHKey() error = %v, want it to contain %q", err, tt.wantMsg)
			}
		})
	}
}

func TestRunGetPipelineSSHKeyOutsideRepository(t *testing.T) {
	restore(t, &getPipelineSSHKeyOpts)
	getPipelineSSHKeyOpts = getPipelineSSHKeyOptions{slug: "mono"}
	t.Chdir(t.TempDir())
	useFakeAPI(t)
	if err := runGetPipelineSSHKey(nil, nil); err == nil {
		t.Error("runGetPipelineSSHKey() without workspace outside a repository: error = nil, want error")
	}
}
