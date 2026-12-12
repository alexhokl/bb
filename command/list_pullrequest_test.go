package command

import (
	"strings"
	"testing"
)

const prListPath = "/2.0/repositories/ws/repo/pullrequests"

const prListJSON = `{"values":[
	{"id":7,"title":"Add feature","author":{"display_name":"Alex"},"updated_on":"2026-01-02T03:04:05Z",
	 "source":{"branch":{"name":"feature"}},"destination":{"branch":{"name":"main"}}},
	{"id":8,"title":"Hotfix","author":{"display_name":"Bob"},"updated_on":"2026-01-03T03:04:05Z",
	 "source":{"branch":{"name":"hotfix"}},"destination":{"branch":{"name":"release"}}}
]}`

func TestRunListPullRequest(t *testing.T) {
	tests := []struct {
		name    string
		opts    listPullRequestOptions
		want    []string
		notWant []string
	}{
		{name: "one-liners", want: []string{"7", "Alex", "Add feature", "8", "Bob", "Hotfix"}},
		{name: "quiet", opts: listPullRequestOptions{isQuiet: true}, want: []string{"7\n8\n"}},
		{name: "detail", opts: listPullRequestOptions{isInDetail: true, isIncldeCreationTime: true}, want: []string{"feature -> main", "hotfix -> release", "Created:"}},
		{name: "filter by source", opts: listPullRequestOptions{isQuiet: true, sourceBranchName: "hotfix"}, want: []string{"8\n"}, notWant: []string{"7"}},
		{name: "filter by destination", opts: listPullRequestOptions{isQuiet: true, destinationBranchName: "main"}, want: []string{"7\n"}, notWant: []string{"8"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listPullRequestOpts)
			listPullRequestOpts = tt.opts
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			api.handleJSON("GET "+prListPath, prListJSON)

			out, err := prCaptureOutput(t, func() error { return runListPullRequest(nil, nil) })
			if err != nil {
				t.Fatalf("runListPullRequest() error = %v", err)
			}
			assertContains(t, out, tt.want...)
			for _, notWant := range tt.notWant {
				if strings.Contains(out, notWant) {
					t.Errorf("output contains %q:\n%s", notWant, out)
				}
			}
			if q := api.lastRequestTo("GET " + prListPath).Query; q != "state=OPEN" {
				t.Errorf("query = %q, want state=OPEN", q)
			}
		})
	}
}

func TestRunListPullRequestNone(t *testing.T) {
	restore(t, &listPullRequestOpts)
	listPullRequestOpts = listPullRequestOptions{}
	newGitRepo(t, "git@bitbucket.org:ws/repo.git")
	api := useFakeAPI(t)
	api.handleJSON("GET "+prListPath, `{"values":[]}`)

	out, err := prCaptureOutput(t, func() error { return runListPullRequest(nil, nil) })
	if err != nil {
		t.Fatalf("runListPullRequest() error = %v", err)
	}
	assertContains(t, out, "There are no open pull requests.")
}

func TestRunListPullRequestErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   listPullRequestOptions
		noRepo bool
		apiErr bool
	}{
		{name: "same source and destination", opts: listPullRequestOptions{sourceBranchName: "main", destinationBranchName: "main"}},
		{name: "not a git repository", noRepo: true},
		{name: "API error", apiErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listPullRequestOpts)
			listPullRequestOpts = tt.opts
			if tt.noRepo {
				prNoRepo(t)
			} else {
				newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			}
			api := useFakeAPI(t)
			if tt.apiErr {
				api.handleError("GET " + prListPath)
			}
			if _, err := prCaptureOutput(t, func() error { return runListPullRequest(nil, nil) }); err == nil {
				t.Error("runListPullRequest() error = nil, want error")
			}
		})
	}
}

// TestListPullRequestFlags checks that the flags of "list pull-request" are
// defined on that command, so that "bb list pr --quiet" is accepted.
func TestListPullRequestFlags(t *testing.T) {
	restore(t, &listPullRequestOpts)
	for _, name := range []string{"quiet", "detail", "created-time", "destination", "source"} {
		if listPullRequestCmd.Flags().Lookup(name) == nil {
			t.Errorf("flag --%s is not defined on list pull-request", name)
		}
	}
	cmd, _, err := rootCmd.Find([]string{"list", "pr"})
	if err != nil || cmd != listPullRequestCmd {
		t.Fatalf("Find(list pr) = %v, %v", cmd, err)
	}
	if err := cmd.ParseFlags([]string{"--quiet", "-d", "main"}); err != nil {
		t.Errorf("ParseFlags() error = %v", err)
	}
	if !listPullRequestOpts.isQuiet || listPullRequestOpts.destinationBranchName != "main" {
		t.Errorf("options = %+v, want quiet and destination main", listPullRequestOpts)
	}
}
