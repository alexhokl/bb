package command

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

const repoRepositoriesPath = "/2.0/repositories/ws"

func TestListRepositoriesOptions_Validate(t *testing.T) {
	if err := (&listRepositoriesOptions{workspace: "ws"}).validate(); err != nil {
		t.Errorf("validate() error = %v", err)
	}
	if err := (&listRepositoriesOptions{}).validate(); err == nil {
		t.Error("validate() without workspace: error = nil, want error")
	}
}

func TestRunListRepositories(t *testing.T) {
	restore(t, &listRepositoriesOpts)
	listRepositoriesOpts = listRepositoriesOptions{workspace: "ws"}
	api := useFakeAPI(t)
	api.handle("GET "+repoRepositoriesPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			_, _ = fmt.Fprint(w, `{"values":[{"full_name":"ws/c"}]}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"values":[{"full_name":"ws/a"},{"full_name":"ws/b"}],"next":%q}`, api.URL(repoRepositoriesPath+"?page=2"))
	})

	out, err := captureStdout(t, func() error { return runListRepositories(nil, nil) })
	if err != nil {
		t.Fatalf("runListRepositories() error = %v", err)
	}
	if out != "ws/a\nws/b\nws/c\n" {
		t.Errorf("output = %q, want all repositories of both pages", out)
	}
	requests := api.requestsTo("GET " + repoRepositoriesPath)
	if len(requests) != 2 || requests[0].Query != "" {
		t.Errorf("requests = %+v, want 2 pages and no filter", requests)
	}
	if requests[0].Auth != "Bearer test-token" {
		t.Errorf("Authorization = %q, want the saved token", requests[0].Auth)
	}
}

func TestRunListRepositoriesByProject(t *testing.T) {
	restore(t, &listRepositoriesOpts)
	listRepositoriesOpts = listRepositoriesOptions{workspace: "ws", projectKey: "PROJ"}
	api := useFakeAPI(t)
	api.handleJSON("GET "+repoRepositoriesPath, `{"values":[{"full_name":"ws/a"}]}`)

	if _, err := captureStdout(t, func() error { return runListRepositories(nil, nil) }); err != nil {
		t.Fatalf("runListRepositories() error = %v", err)
	}
	query, err := url.ParseQuery(api.lastRequestTo("GET " + repoRepositoriesPath).Query)
	if err != nil {
		t.Fatal(err)
	}
	if got := query.Get("q"); got != `project.key="PROJ"` {
		t.Errorf("q = %q, want project.key=\"PROJ\"", got)
	}
}

func TestRunListRepositoriesErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   listRepositoriesOptions
		status int
		body   string
	}{
		{name: "no workspace", opts: listRepositoriesOptions{}},
		{name: "API error", opts: listRepositoriesOptions{workspace: "ws"}, status: http.StatusForbidden, body: `{"error":{}}`},
		{name: "invalid response", opts: listRepositoriesOptions{workspace: "ws"}, status: http.StatusOK, body: `[`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listRepositoriesOpts)
			listRepositoriesOpts = tt.opts
			api := useFakeAPI(t)
			if tt.status != 0 {
				api.handleStatus("GET "+repoRepositoriesPath, tt.status, tt.body)
			}
			repoRunExpectError(t, "runListRepositories()", func() error { return runListRepositories(nil, nil) })
		})
	}
}
