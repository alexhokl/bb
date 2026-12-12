package command

import (
	"net/http"
	"testing"
)

func TestRunDeleteGpgKey(t *testing.T) {
	restore(t, &deleteGpgKeyOpts)
	deleteGpgKeyOpts = deleteGpgKeyOptions{fingerprint: "ABCD1234"}
	api := useFakeAPI(t)
	api.handleJSON("GET "+keysUserPath, keysUserJSON)
	api.handle("DELETE "+keysGpgKeysPath+"/ABCD1234", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	out, err := captureStdout(t, func() error { return runDeleteGpgKey(nil, nil) })
	if err != nil {
		t.Fatalf("runDeleteGpgKey() error = %v", err)
	}
	if out != "GPG key ABCD1234 deleted\n" {
		t.Errorf("output = %q", out)
	}
}

func TestRunDeleteGpgKeyErrors(t *testing.T) {
	tests := []struct {
		name        string
		fingerprint string
		setup       func(*fakeAPI)
	}{
		{name: "no fingerprint", fingerprint: ""},
		{name: "current user fails", fingerprint: "ABCD1234", setup: func(api *fakeAPI) {
			api.handleError("GET " + keysUserPath)
		}},
		{name: "API error", fingerprint: "ABCD1234", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleStatus("DELETE "+keysGpgKeysPath+"/ABCD1234", 404, `{"type":"error"}`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteGpgKeyOpts)
			deleteGpgKeyOpts = deleteGpgKeyOptions{fingerprint: tt.fingerprint}
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := captureStdout(t, func() error { return runDeleteGpgKey(nil, nil) }); err == nil {
				t.Error("runDeleteGpgKey() error = nil, want error")
			}
		})
	}
}
