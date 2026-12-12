package command

import (
	"testing"
)

func TestRunGetUser(t *testing.T) {
	restore(t, &getUserOpts)
	getUserOpts = getUserOptions{accountID: "{u-2}"}
	api := useFakeAPI(t)
	api.handleJSON("GET /2.0/users/{u-2}", `{"display_name":"Bob","username":"bob"}`)

	out, err := prCaptureOutput(t, func() error { return runGetUser(nil, nil) })
	if err != nil {
		t.Fatalf("runGetUser() error = %v", err)
	}
	if out != "Bob (bob)\n" {
		t.Errorf("output = %q", out)
	}
}

func TestRunGetUserErrors(t *testing.T) {
	tests := []struct {
		name    string
		account string
		apiErr  bool
	}{
		{name: "no account"},
		{name: "API error", account: "{u-2}", apiErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &getUserOpts)
			getUserOpts = getUserOptions{accountID: tt.account}
			api := useFakeAPI(t)
			if tt.apiErr {
				api.handleError("GET /2.0/users/{u-2}")
			}
			if _, err := prCaptureOutput(t, func() error { return runGetUser(nil, nil) }); err == nil {
				t.Error("runGetUser() error = nil, want error")
			}
		})
	}
}
