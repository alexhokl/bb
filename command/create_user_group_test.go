package command

import (
	"net/http"
	"net/url"
	"testing"
)

const repoGroupsPath = "/1.0/groups/ws/"

func TestCreateUserGroupOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    createUserGroupOptions
		wantErr bool
	}{
		{name: "valid", opts: createUserGroupOptions{workspace: "ws", name: "Developers"}},
		{name: "no workspace", opts: createUserGroupOptions{name: "Developers"}, wantErr: true},
		{name: "no name", opts: createUserGroupOptions{workspace: "ws"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunCreateUserGroup(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusCreated} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			restore(t, &createUserGroupOpts)
			createUserGroupOpts = createUserGroupOptions{workspace: "ws", name: "Dev Team"}
			api := useFakeAPI(t)
			api.handleStatus("POST "+repoGroupsPath, status, `{"name":"Dev Team","slug":"dev-team"}`)

			out, err := repoCaptureStdout(t, func() error { return runCreateUserGroup(nil, nil) })
			if err != nil {
				t.Fatalf("runCreateUserGroup() error = %v", err)
			}
			assertContains(t, out, "User group created successfully", "Dev Team (dev-team)")

			req := api.lastRequestTo("POST " + repoGroupsPath)
			form, err := url.ParseQuery(req.Body)
			if err != nil {
				t.Fatal(err)
			}
			if form.Get("name") != "Dev Team" {
				t.Errorf("form = %v, want name=Dev Team", form)
			}
			if req.Auth != "Bearer test-token" {
				t.Errorf("Authorization = %q, want the saved token", req.Auth)
			}
		})
	}
}

func TestRunCreateUserGroupErrors(t *testing.T) {
	valid := createUserGroupOptions{workspace: "ws", name: "Dev Team"}
	tests := []struct {
		name   string
		opts   createUserGroupOptions
		status int
		body   string
	}{
		{name: "invalid options", opts: createUserGroupOptions{workspace: "ws"}},
		{name: "API error", opts: valid, status: http.StatusBadRequest, body: `exists`},
		{name: "invalid response", opts: valid, status: http.StatusOK, body: `[`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createUserGroupOpts)
			createUserGroupOpts = tt.opts
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("POST "+repoGroupsPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runCreateUserGroup()", func() error { return runCreateUserGroup(nil, nil) })
		})
	}
}
