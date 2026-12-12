package command

import (
	"testing"
)

func TestRunListUsers(t *testing.T) {
	restore(t, &listUsersOpts)
	listUsersOpts = listUsersOptions{workspace: "ws"}
	api := useFakeAPI(t)
	api.handleJSON("GET /2.0/workspaces/ws/members", `{"values":[
		{"type":"workspace_membership","user":{"display_name":"Alex","username":"alex"}},
		{"type":"workspace_membership"},
		{"type":"workspace_membership","user":{"display_name":"Bob","username":"bob","uuid":"{u-2}"}}]}`)

	out, err := prCaptureOutput(t, func() error { return runListUsers(nil, nil) })
	if err != nil {
		t.Fatalf("runListUsers() error = %v", err)
	}
	if out != "Alex (alex)\nBob (bob) {u-2}\n" {
		t.Errorf("output = %q", out)
	}
}

func TestRunListUsersErrors(t *testing.T) {
	tests := []struct {
		name      string
		workspace string
		apiErr    bool
	}{
		{name: "no workspace"},
		{name: "API error", workspace: "ws", apiErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listUsersOpts)
			listUsersOpts = listUsersOptions{workspace: tt.workspace}
			api := useFakeAPI(t)
			if tt.apiErr {
				api.handleError("GET /2.0/workspaces/ws/members")
			}
			if _, err := prCaptureOutput(t, func() error { return runListUsers(nil, nil) }); err == nil {
				t.Error("runListUsers() error = nil, want error")
			}
		})
	}
}
