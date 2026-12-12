package command

import "testing"

func TestRunListGpgKeys(t *testing.T) {
	api := useFakeAPI(t)
	api.handleJSON("GET "+keysUserPath, keysUserJSON)
	api.handleJSON("GET "+keysGpgKeysPath,
		`{"values":[{"fingerprint":"AAAA","key_id":"1111","name":"laptop"}],"next":"`+api.URL("/2.0/gpg-keys-page-2")+`"}`)
	api.handleJSON("GET /2.0/gpg-keys-page-2", `{"values":[{"fingerprint":"BBBB"}]}`)

	out, err := keysCaptureStdout(t, func() error { return runListGpgKeys(nil, nil) })
	if err != nil {
		t.Fatalf("runListGpgKeys() error = %v", err)
	}
	if want := "AAAA 1111 [laptop]\nBBBB\n"; out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
}

func TestRunListGpgKeysErrors(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*fakeAPI)
	}{
		{name: "not logged in", setup: func(api *fakeAPI) {
			api.handleStatus("GET "+keysUserPath, 401, `{"type":"error"}`)
		}},
		{name: "API error", setup: func(api *fakeAPI) {
			api.handleJSON("GET "+keysUserPath, keysUserJSON)
			api.handleError("GET " + keysGpgKeysPath)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := useFakeAPI(t)
			tt.setup(api)
			if _, err := keysCaptureStdout(t, func() error { return runListGpgKeys(nil, nil) }); err == nil {
				t.Error("runListGpgKeys() error = nil, want error")
			}
		})
	}
}
