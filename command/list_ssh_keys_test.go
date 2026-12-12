package command

import (
	"strings"
	"testing"
)

func TestRunListSSHKeysFollowsPagination(t *testing.T) {
	api := useFakeAPI(t)
	api.handleJSON("GET "+keysUserPath, keysUserJSON)
	api.handleJSON("GET "+keysSSHKeysPath,
		`{"values":[{"uuid":"{k1}","comment":"laptop","label":"work","last_used":"2026-12-01T09:30:00Z"}],"next":"`+api.URL("/2.0/ssh-keys-page-2")+`"}`)
	api.handleJSON("GET /2.0/ssh-keys-page-2",
		`{"values":[{"uuid":"{k2}"}],"next":"`+api.URL("/2.0/ssh-keys-page-3")+`"}`)
	api.handleJSON("GET /2.0/ssh-keys-page-3", `{"values":[{"uuid":"{k3}","comment":"desktop"}]}`)

	out, err := keysCaptureStdout(t, func() error { return runListSSHKeys(nil, nil) })
	if err != nil {
		t.Fatalf("runListSSHKeys() error = %v", err)
	}
	want := "{k1} laptop [work] (last used 2026-12-01 09:30)\n{k2}\n{k3} desktop\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
	for _, page := range []string{"GET /2.0/ssh-keys-page-2", "GET /2.0/ssh-keys-page-3"} {
		if got := api.lastRequestTo(page).Auth; got != "Bearer test-token" {
			t.Errorf("%s Authorization = %q, want the saved token", page, got)
		}
	}
}

func TestRunListSSHKeysErrors(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*fakeAPI)
		wantMsg string
	}{
		{name: "current user fails", setup: func(api *fakeAPI) {
			api.handleError("GET " + keysUserPath)
		}, wantMsg: "current user"},
		{name: "first page fails", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleError("GET " + keysSSHKeysPath)
		}},
		{name: "next page fails", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleJSON("GET "+keysSSHKeysPath, `{"values":[],"next":"`+api.URL("/2.0/ssh-keys-page-2")+`"}`)
			api.handleError("GET /2.0/ssh-keys-page-2")
		}, wantMsg: "status 500"},
		{name: "next page is not JSON", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleJSON("GET "+keysSSHKeysPath, `{"values":[],"next":"`+api.URL("/2.0/ssh-keys-page-2")+`"}`)
			api.handleJSON("GET /2.0/ssh-keys-page-2", `not json`)
		}, wantMsg: "failed to parse response"},
		{name: "next page URL is invalid", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleJSON("GET "+keysSSHKeysPath, `{"values":[],"next":"http://[::1"}`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := useFakeAPI(t)
			tt.setup(api)
			_, err := keysCaptureStdout(t, func() error { return runListSSHKeys(nil, nil) })
			if err == nil {
				t.Fatal("runListSSHKeys() error = nil, want error")
			}
			if !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("error = %v, want it to contain %q", err, tt.wantMsg)
			}
		})
	}
}
