package command

import (
	"errors"
	"net/http"
	"testing"
)

func TestWithHTTPStatus(t *testing.T) {
	base := errors.New("undefined response type")

	if got := withHTTPStatus(base, nil); got != base {
		t.Errorf("without response: got %v, want %v", got, base)
	}

	got := withHTTPStatus(base, &http.Response{Status: "404 Not Found"})
	if want := "404 Not Found: undefined response type"; got.Error() != want {
		t.Errorf("got %q, want %q", got.Error(), want)
	}
	if !errors.Is(got, base) {
		t.Errorf("wrapped error does not match the original")
	}
}

func TestRunMerge(t *testing.T) {
	tests := []struct {
		name         string
		opts         mergeOptions
		onFeature    bool
		wantStrategy string
		wantBranch   string
		wantDeleted  bool
	}{
		{
			name:         "on source branch deletes it",
			opts:         mergeOptions{idOptions: idOptions{id: 7}, mergeStrategy: "squash", isCloseSourceBranch: true},
			onFeature:    true,
			wantStrategy: "squash",
			wantBranch:   "main",
			wantDeleted:  true,
		},
		{
			name:         "keep branch",
			opts:         mergeOptions{idOptions: idOptions{id: 7}, mergeStrategy: "merge_commit", isKeepBranch: true},
			onFeature:    true,
			wantStrategy: "merge_commit",
			wantBranch:   "feature",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &mergeOpts)
			mergeOpts = tt.opts
			dir := newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			runGit(t, dir, "branch", "feature")
			if tt.onFeature {
				runGit(t, dir, "checkout", "-q", "feature")
			}
			api := useFakeAPI(t)
			api.handleJSON("GET "+prPath, prFullJSON)
			api.handleJSON("POST "+prPath+"/merge", prFullJSON)

			out, err := prCaptureOutput(t, func() error { return runMerge(nil, nil) })
			if err != nil {
				t.Fatalf("runMerge() error = %v", err)
			}
			assertContains(t, out, "Merged pull request [7].")
			req := api.lastRequestTo("POST " + prPath + "/merge")
			body := prDecodeBody(t, req)
			if body["merge_strategy"] != tt.wantStrategy {
				t.Errorf("merge_strategy = %v, want %q", body["merge_strategy"], tt.wantStrategy)
			}
			if got, _ := body["close_source_branch"].(bool); got != tt.opts.isCloseSourceBranch {
				t.Errorf("close_source_branch = %v, want %v", body["close_source_branch"], tt.opts.isCloseSourceBranch)
			}
			if req.Query != "async=false" {
				t.Errorf("query = %q, want async=false", req.Query)
			}
			if branch := runGit(t, dir, "branch", "--show-current"); branch != tt.wantBranch {
				t.Errorf("current branch = %q, want %q", branch, tt.wantBranch)
			}
			exists := runGit(t, dir, "branch", "--list", "feature") != ""
			if exists == tt.wantDeleted {
				t.Errorf("branch feature exists = %v, want deleted = %v", exists, tt.wantDeleted)
			}
			if tt.wantDeleted {
				assertContains(t, out, "Checked out to branch main.", "Deleted branch feature.")
			}
		})
	}
}

func TestRunMergeErrors(t *testing.T) {
	tests := []struct {
		name     string
		opts     mergeOptions
		setup    func(*fakeAPI)
		wantText string
	}{
		{name: "invalid ID", opts: mergeOptions{mergeStrategy: "squash"}},
		{name: "invalid strategy", opts: mergeOptions{idOptions: idOptions{id: 7}, mergeStrategy: "rebase"}},
		{
			name: "pull request not found",
			opts: mergeOptions{idOptions: idOptions{id: 7}, mergeStrategy: "squash"},
			setup: func(api *fakeAPI) {
				api.handle("GET "+prPath, func(w http.ResponseWriter, r *http.Request) {
					http.Error(w, "Not Found", http.StatusNotFound)
				})
			},
			wantText: "404",
		},
		{
			name: "merge fails",
			opts: mergeOptions{idOptions: idOptions{id: 7}, mergeStrategy: "squash"},
			setup: func(api *fakeAPI) {
				api.handleJSON("GET "+prPath, prFullJSON)
				api.handleError("POST " + prPath + "/merge")
			},
			wantText: "500",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &mergeOpts)
			mergeOpts = tt.opts
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			_, err := prCaptureOutput(t, func() error { return runMerge(nil, nil) })
			if err == nil {
				t.Fatal("runMerge() error = nil, want error")
			}
			if tt.wantText != "" {
				assertContains(t, err.Error(), tt.wantText)
			}
		})
	}
}
