package command

import (
	"net/http"
	"testing"
)

func TestRunDeleteSSHKey(t *testing.T) {
	restore(t, &deleteSSHKeyOpts)
	deleteSSHKeyOpts = deleteSSHKeyOptions{id: "{k1}"}
	api := useFakeAPI(t)
	api.handleJSON("GET "+keysUserPath, keysUserJSON)
	api.handle("DELETE "+keysSSHKeysPath+"/{k1}", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	out, err := captureStdout(t, func() error { return runDeleteSSHKey(nil, nil) })
	if err != nil {
		t.Fatalf("runDeleteSSHKey() error = %v", err)
	}
	if out != "SSH key {k1} deleted\n" {
		t.Errorf("output = %q", out)
	}
	if len(api.requestsTo("DELETE "+keysSSHKeysPath+"/{k1}")) != 1 {
		t.Errorf("requests = %v, want the key deleted", api.keys())
	}
}

func TestRunDeleteSSHKeyErrors(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		setup func(*fakeAPI)
	}{
		{name: "no ID", id: " "},
		{name: "current user fails", id: "{k1}", setup: func(api *fakeAPI) {
			api.handleError("GET " + keysUserPath)
		}},
		{name: "API error", id: "{k1}", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleStatus("DELETE "+keysSSHKeysPath+"/{k1}", 404, `{"type":"error"}`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteSSHKeyOpts)
			deleteSSHKeyOpts = deleteSSHKeyOptions{id: tt.id}
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := captureStdout(t, func() error { return runDeleteSSHKey(nil, nil) }); err == nil {
				t.Error("runDeleteSSHKey() error = nil, want error")
			}
		})
	}
}
