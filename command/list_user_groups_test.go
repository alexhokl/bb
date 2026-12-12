package command

import (
	"net/http"
	"testing"
)

func TestListUserGroupOptions_Validate(t *testing.T) {
	if err := (&listUserGroupOptions{workspace: "ws"}).validate(); err != nil {
		t.Errorf("validate() error = %v", err)
	}
	if err := (&listUserGroupOptions{}).validate(); err == nil {
		t.Error("validate() without workspace: error = nil, want error")
	}
}

func TestRunListUserGroups(t *testing.T) {
	tests := []struct {
		name     string
		response string
		want     []string
	}{
		{
			name:     "groups",
			response: `[{"name":"Developers","slug":"devs"},{"name":"Admins","slug":"admins"}]`,
			want:     []string{"Developers (devs)", "Admins (admins)"},
		},
		{
			name:     "no groups",
			response: `[]`,
			want:     []string{"There are no user groups in this workspace."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listUserGroupOpts)
			listUserGroupOpts = listUserGroupOptions{workspace: "ws"}
			api := useFakeAPI(t)
			api.handleJSON("GET "+repoGroupsPath, tt.response)

			out, err := repoCaptureStdout(t, func() error { return runListUserGroups(nil, nil) })
			if err != nil {
				t.Fatalf("runListUserGroups() error = %v", err)
			}
			assertContains(t, out, tt.want...)
			if got := api.lastRequestTo("GET " + repoGroupsPath).Auth; got != "Bearer test-token" {
				t.Errorf("Authorization = %q, want the saved token", got)
			}
		})
	}
}

func TestRunListUserGroupsErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   listUserGroupOptions
		status int
		body   string
	}{
		{name: "no workspace", opts: listUserGroupOptions{}},
		{name: "API error", opts: listUserGroupOptions{workspace: "ws"}, status: http.StatusForbidden, body: `{}`},
		{name: "invalid response", opts: listUserGroupOptions{workspace: "ws"}, status: http.StatusOK, body: `{"not":"a list"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listUserGroupOpts)
			listUserGroupOpts = tt.opts
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("GET "+repoGroupsPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runListUserGroups()", func() error { return runListUserGroups(nil, nil) })
		})
	}
}
