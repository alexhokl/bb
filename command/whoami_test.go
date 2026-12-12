package command

import (
	"testing"
)

func TestRunWhoami(t *testing.T) {
	api := useFakeAPI(t)
	api.handleJSON("GET /2.0/user", `{"display_name":"Alex Ho","username":"alex","uuid":"{u-1}"}`)

	out, err := prCaptureOutput(t, func() error { return runWhoami(nil, nil) })
	if err != nil {
		t.Fatalf("runWhoami() error = %v", err)
	}
	if out != "Alex Ho (alex) {u-1}\n" {
		t.Errorf("output = %q", out)
	}
	if got := api.lastRequestTo("GET /2.0/user").Auth; got != "Bearer test-token" {
		t.Errorf("Authorization = %q", got)
	}
}

func TestRunWhoamiError(t *testing.T) {
	api := useFakeAPI(t)
	api.handleError("GET /2.0/user")
	if _, err := prCaptureOutput(t, func() error { return runWhoami(nil, nil) }); err == nil {
		t.Error("runWhoami() error = nil, want error")
	}
}

func TestRunCommandsNotLoggedInWithoutToken(t *testing.T) {
	// newAPIClient never fails for a missing token (an empty token is sent),
	// so a command without a token reaches the API, which rejects it.
	api := useFakeAPI(t)
	resetViper(t)
	api.handleStatus("GET /2.0/user", 401, `{"type":"error","error":{"message":"Unauthorized"}}`)
	if _, err := prCaptureOutput(t, func() error { return runWhoami(nil, nil) }); err == nil {
		t.Error("runWhoami() error = nil, want error")
	}
	if got := api.lastRequestTo("GET /2.0/user").Auth; got != "Bearer" {
		t.Errorf("Authorization = %q, want a bearer header without token", got)
	}
}
