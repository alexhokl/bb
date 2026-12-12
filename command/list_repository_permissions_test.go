package command

import (
	"fmt"
	"net/http"
	"testing"
)

const (
	repoGroupPermissionsPath = "/2.0/repositories/ws/repo/permissions-config/groups"
	repoUserPermissionsPath  = "/2.0/repositories/ws/repo/permissions-config/users"
)

// repoPagedHandler answers the first page with first plus a next link to
// page 2, and page 2 with second.
func repoPagedHandler(api *fakeAPI, path, first, second string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			_, _ = fmt.Fprint(w, second)
			return
		}
		_, _ = fmt.Fprintf(w, `{"values":%s,"next":%q}`, first, api.URL(path+"?page=2"))
	}
}

func TestListRepositoryPermissionsOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    listRepositoryPermissionsOptions
		wantErr bool
	}{
		{name: "valid", opts: listRepositoryPermissionsOptions{workspace: "ws", slug: "repo"}},
		{name: "no workspace", opts: listRepositoryPermissionsOptions{slug: "repo"}, wantErr: true},
		{name: "no slug", opts: listRepositoryPermissionsOptions{workspace: "ws"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunListRepositoryPermissions(t *testing.T) {
	restore(t, &listRepositoryPermissionsOpts)
	listRepositoryPermissionsOpts = listRepositoryPermissionsOptions{workspace: "ws", slug: "repo"}
	api := useFakeAPI(t)
	api.handle("GET "+repoGroupPermissionsPath, repoPagedHandler(api, repoGroupPermissionsPath,
		`[{"permission":"write","group":{"slug":"devs"}},{"permission":"read"}]`,
		`{"values":[{"permission":"admin","group":{"slug":"admins"}}]}`))
	api.handle("GET "+repoUserPermissionsPath, repoPagedHandler(api, repoUserPermissionsPath,
		`[{"permission":"admin","user":{"nickname":"alex"}}]`,
		`{"values":[{"permission":"read","user":{"nickname":"bob"}},{"permission":"write"}]}`))

	out, err := captureStdout(t, func() error { return runListRepositoryPermissions(nil, nil) })
	if err != nil {
		t.Fatalf("runListRepositoryPermissions() error = %v", err)
	}
	want := "group\twrite\tdevs\ngroup\tadmin\tadmins\nuser\tadmin\talex\nuser\tread\tbob\n"
	if out != want {
		t.Errorf("output = %q, want %q", out, want)
	}
	for _, path := range []string{repoGroupPermissionsPath, repoUserPermissionsPath} {
		requests := api.requestsTo("GET " + path)
		if len(requests) != 2 {
			t.Fatalf("requests to %s = %d, want 2 pages", path, len(requests))
		}
		if requests[1].Auth != "Bearer test-token" {
			t.Errorf("Authorization of the next page = %q, want the saved token", requests[1].Auth)
		}
	}
}

func TestRunListRepositoryPermissionsErrors(t *testing.T) {
	onePage := `{"values":[{"permission":"read","group":{"slug":"devs"}}]}`
	tests := []struct {
		name  string
		opts  listRepositoryPermissionsOptions
		setup func(*fakeAPI)
	}{
		{name: "invalid options", opts: listRepositoryPermissionsOptions{workspace: "ws"}},
		{
			name: "group permissions fail",
			opts: listRepositoryPermissionsOptions{workspace: "ws", slug: "repo"},
			setup: func(api *fakeAPI) {
				api.handleError("GET " + repoGroupPermissionsPath)
			},
		},
		{
			name: "next page of group permissions fails",
			opts: listRepositoryPermissionsOptions{workspace: "ws", slug: "repo"},
			setup: func(api *fakeAPI) {
				api.handle("GET "+repoGroupPermissionsPath, repoPagedHandler(api, repoGroupPermissionsPath, `[]`, `not json`))
			},
		},
		{
			name: "user permissions fail",
			opts: listRepositoryPermissionsOptions{workspace: "ws", slug: "repo"},
			setup: func(api *fakeAPI) {
				api.handleJSON("GET "+repoGroupPermissionsPath, onePage)
				api.handleError("GET " + repoUserPermissionsPath)
			},
		},
		{
			name: "next page of user permissions fails",
			opts: listRepositoryPermissionsOptions{workspace: "ws", slug: "repo"},
			setup: func(api *fakeAPI) {
				api.handleJSON("GET "+repoGroupPermissionsPath, onePage)
				api.handle("GET "+repoUserPermissionsPath, func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Query().Get("page") == "2" {
						http.Error(w, "boom", http.StatusInternalServerError)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = fmt.Fprintf(w, `{"values":[],"next":%q}`, api.URL(repoUserPermissionsPath+"?page=2"))
				})
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listRepositoryPermissionsOpts)
			listRepositoryPermissionsOpts = tt.opts
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			repoRunExpectError(t, "runListRepositoryPermissions()", func() error { return runListRepositoryPermissions(nil, nil) })
		})
	}
}

func TestFetchPermissionPagesErrors(t *testing.T) {
	api := useFakeAPI(t)
	api.handleStatus("GET /2.0/forbidden", http.StatusForbidden, `{"error":{}}`)
	api.handleJSON("GET /2.0/garbage", `<html>`)

	for _, path := range []string{"/2.0/forbidden", "/2.0/garbage"} {
		if _, err := fetchGroupPermissionPage("t", api.URL(path)); err == nil {
			t.Errorf("fetchGroupPermissionPage(%s) error = nil, want error", path)
		}
		if _, err := fetchUserPermissionPage("t", api.URL(path)); err == nil {
			t.Errorf("fetchUserPermissionPage(%s) error = nil, want error", path)
		}
	}
	if _, err := fetchGroupPermissionPage("t", "://bad-url"); err == nil {
		t.Error("fetchGroupPermissionPage() with a bad URL: error = nil, want error")
	}
	if _, err := fetchUserPermissionPage("t", "://bad-url"); err == nil {
		t.Error("fetchUserPermissionPage() with a bad URL: error = nil, want error")
	}
}
