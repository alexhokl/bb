package command

import (
	"net/http"
	"testing"
)

func TestDeleteUserGroupOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    deleteUserGroupOptions
		wantErr bool
	}{
		{name: "valid", opts: deleteUserGroupOptions{workspace: "ws", slug: "devs"}},
		{name: "no workspace", opts: deleteUserGroupOptions{slug: "devs"}, wantErr: true},
		{name: "no slug", opts: deleteUserGroupOptions{workspace: "ws"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunDeleteUserGroup(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNoContent} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			restore(t, &deleteUserGroupOpts)
			deleteUserGroupOpts = deleteUserGroupOptions{workspace: "ws", slug: "devs"}
			api := useFakeAPI(t)
			api.handleStatus("DELETE "+repoGroupsPath+"devs/", status, "")

			out, err := captureStdout(t, func() error { return runDeleteUserGroup(nil, nil) })
			if err != nil {
				t.Fatalf("runDeleteUserGroup() error = %v", err)
			}
			assertContains(t, out, "User group deleted successfully")
			if got := api.lastRequestTo("DELETE " + repoGroupsPath + "devs/").Auth; got != "Bearer test-token" {
				t.Errorf("Authorization = %q, want the saved token", got)
			}
		})
	}
}

func TestRunDeleteUserGroupErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   deleteUserGroupOptions
		status int
	}{
		{name: "invalid options", opts: deleteUserGroupOptions{workspace: "ws"}},
		{name: "not found", opts: deleteUserGroupOptions{workspace: "ws", slug: "devs"}, status: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &deleteUserGroupOpts)
			deleteUserGroupOpts = tt.opts
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("DELETE "+repoGroupsPath+"devs/", tt.status, `not found`)
			}
			repoRunExpectError(t, "runDeleteUserGroup()", func() error { return runDeleteUserGroup(nil, nil) })
		})
	}
}
