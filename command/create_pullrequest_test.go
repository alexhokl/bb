package command

import (
	"net/http"
	"testing"
)

func TestRunCreatePullRequest(t *testing.T) {
	tests := []struct {
		name      string
		opts      createPullRequestOptions
		wantTitle string
		wantDesc  string
	}{
		{
			name:      "defaults from current branch and commits",
			opts:      createPullRequestOptions{destinationBranchName: "main"},
			wantTitle: "feature",
			wantDesc:  "'ABC-1 add feature '",
		},
		{
			name:      "explicit title and message",
			opts:      createPullRequestOptions{destinationBranchName: "main", sourceBranchName: "feature", title: "Feature", message: "Details"},
			wantTitle: "Feature",
			wantDesc:  "Details",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createPullRequestOpts)
			createPullRequestOpts = tt.opts
			dir := prNewRepoWithRemote(t)
			runGit(t, dir, "checkout", "-q", "feature")
			api := useFakeAPI(t)
			api.handleStatus("POST /2.0/repositories/ws/repo/pullrequests", http.StatusCreated, prFullJSON)

			out, err := prCaptureOutput(t, func() error { return runCreate(nil, nil) })
			if err != nil {
				t.Fatalf("runCreate() error = %v", err)
			}
			assertContains(t, out, "Pull request created.", "7", "Add feature", "feature -> main")
			body := prDecodeBody(t, api.lastRequestTo("POST /2.0/repositories/ws/repo/pullrequests"))
			if body["title"] != tt.wantTitle {
				t.Errorf("title = %v, want %q", body["title"], tt.wantTitle)
			}
			if got := prRaw(body, "summary"); got != tt.wantDesc {
				t.Errorf("description = %q, want %q", got, tt.wantDesc)
			}
			source, _ := body["source"].(map[string]any)
			destination, _ := body["destination"].(map[string]any)
			if source["branch"].(map[string]any)["name"] != "feature" || destination["branch"].(map[string]any)["name"] != "main" {
				t.Errorf("source = %v, destination = %v", source, destination)
			}
		})
	}
}

func TestRunCreatePullRequestErrors(t *testing.T) {
	tests := []struct {
		name  string
		opts  createPullRequestOptions
		setup func(*fakeAPI)
	}{
		{name: "no destination", opts: createPullRequestOptions{}},
		{name: "source is destination", opts: createPullRequestOptions{destinationBranchName: "main"}},
		{name: "unknown source branch", opts: createPullRequestOptions{destinationBranchName: "main", sourceBranchName: "missing"}},
		{name: "API error", opts: createPullRequestOptions{destinationBranchName: "main", sourceBranchName: "feature"}, setup: func(api *fakeAPI) {
			api.handleError("POST /2.0/repositories/ws/repo/pullrequests")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &createPullRequestOpts)
			createPullRequestOpts = tt.opts
			prNewRepoWithRemote(t)
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := prCaptureOutput(t, func() error { return runCreate(nil, nil) }); err == nil {
				t.Error("runCreate() error = nil, want error")
			}
		})
	}
}
