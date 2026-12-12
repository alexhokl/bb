package command

import (
	"net/http"
	"testing"
)

const repoProjectGroupPermissionPath = "/2.0/workspaces/ws/projects/PROJ/permissions-config/groups/devs"

func TestUpdateProjectCmdWithoutAction(t *testing.T) {
	out, _ := captureStdout(t, func() error {
		updateProjectCmd.Run(updateProjectCmd, nil)
		return nil
	})
	assertContains(t, out, "Please specify the action")
}

func TestUpdateProjectAddPermissionOptions_Validate(t *testing.T) {
	valid := updateProjectAddPermissionOptions{workspace: "ws", projectKey: "PROJ", groupSlug: "devs", permission: "write"}
	tests := []struct {
		name    string
		modify  func(*updateProjectAddPermissionOptions)
		wantErr bool
	}{
		{name: "valid", modify: func(*updateProjectAddPermissionOptions) {}},
		{name: "create-repo", modify: func(o *updateProjectAddPermissionOptions) { o.permission = "create-repo" }},
		{name: "no workspace", modify: func(o *updateProjectAddPermissionOptions) { o.workspace = "" }, wantErr: true},
		{name: "no project key", modify: func(o *updateProjectAddPermissionOptions) { o.projectKey = "" }, wantErr: true},
		{name: "no group", modify: func(o *updateProjectAddPermissionOptions) { o.groupSlug = "" }, wantErr: true},
		{name: "invalid permission", modify: func(o *updateProjectAddPermissionOptions) { o.permission = "owner" }, wantErr: true},
		{name: "no permission", modify: func(o *updateProjectAddPermissionOptions) { o.permission = "" }, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := valid
			tt.modify(&opts)
			if err := opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunUpdateProjectAddPermission(t *testing.T) {
	restore(t, &updateProjectAddPermissionOpts)
	updateProjectAddPermissionOpts = updateProjectAddPermissionOptions{workspace: "ws", projectKey: "PROJ", groupSlug: "devs", permission: "write"}
	api := useFakeAPI(t)
	api.handleJSON("PUT "+repoProjectGroupPermissionPath, `{"permission":"write","group":{"name":"Developers","slug":"devs"}}`)

	out, err := captureStdout(t, func() error { return runUpdateProjectAddPermission(nil, nil) })
	if err != nil {
		t.Fatalf("runUpdateProjectAddPermission() error = %v", err)
	}
	assertContains(t, out, "Permission granted: Developers -> write (devs)")
	req := api.lastRequestTo("PUT " + repoProjectGroupPermissionPath)
	if body := repoDecodeBody(t, req); body["permission"] != "write" || len(body) != 1 {
		t.Errorf("body = %v, want only the permission", body)
	}
	if req.Auth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want the saved token", req.Auth)
	}
}

func TestRunUpdateProjectAddPermissionErrors(t *testing.T) {
	valid := updateProjectAddPermissionOptions{workspace: "ws", projectKey: "PROJ", groupSlug: "devs", permission: "read"}
	tests := []struct {
		name   string
		opts   updateProjectAddPermissionOptions
		status int
		body   string
	}{
		{name: "invalid options", opts: updateProjectAddPermissionOptions{workspace: "ws"}},
		{name: "API error", opts: valid, status: http.StatusNotFound, body: `{"error":{}}`},
		{name: "invalid response", opts: valid, status: http.StatusOK, body: `<html>`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updateProjectAddPermissionOpts)
			updateProjectAddPermissionOpts = tt.opts
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("PUT "+repoProjectGroupPermissionPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runUpdateProjectAddPermission()", func() error { return runUpdateProjectAddPermission(nil, nil) })
		})
	}
}

func TestUpdateProjectRemovePermissionOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    updateProjectRemovePermissionOptions
		wantErr bool
	}{
		{name: "valid", opts: updateProjectRemovePermissionOptions{workspace: "ws", projectKey: "PROJ", groupSlug: "devs"}},
		{name: "no workspace", opts: updateProjectRemovePermissionOptions{projectKey: "PROJ", groupSlug: "devs"}, wantErr: true},
		{name: "no project key", opts: updateProjectRemovePermissionOptions{workspace: "ws", groupSlug: "devs"}, wantErr: true},
		{name: "no group", opts: updateProjectRemovePermissionOptions{workspace: "ws", projectKey: "PROJ"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunUpdateProjectRemovePermission(t *testing.T) {
	restore(t, &updateProjectRemovePermissionOpts)
	updateProjectRemovePermissionOpts = updateProjectRemovePermissionOptions{workspace: "ws", projectKey: "PROJ", groupSlug: "devs"}
	api := useFakeAPI(t)
	api.handleStatus("DELETE "+repoProjectGroupPermissionPath, http.StatusNoContent, "")

	out, err := captureStdout(t, func() error { return runUpdateProjectRemovePermission(nil, nil) })
	if err != nil {
		t.Fatalf("runUpdateProjectRemovePermission() error = %v", err)
	}
	assertContains(t, out, "Permission removed: devs from project PROJ")
}

func TestRunUpdateProjectRemovePermissionErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   updateProjectRemovePermissionOptions
		status int
	}{
		{name: "invalid options", opts: updateProjectRemovePermissionOptions{workspace: "ws"}},
		{name: "API error", opts: updateProjectRemovePermissionOptions{workspace: "ws", projectKey: "PROJ", groupSlug: "devs"}, status: http.StatusNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &updateProjectRemovePermissionOpts)
			updateProjectRemovePermissionOpts = tt.opts
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("DELETE "+repoProjectGroupPermissionPath, tt.status, `{"error":{}}`)
			}
			repoRunExpectError(t, "runUpdateProjectRemovePermission()", func() error { return runUpdateProjectRemovePermission(nil, nil) })
		})
	}
}
