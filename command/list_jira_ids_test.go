package command

import (
	"testing"
)

const prCommitsPath = "/2.0/repositories/ws/repo/pullrequests/7/commits"

const prCommitsJSON = `{"values":[
	{"hash":"a1","summary":{"raw":"ABC-2 fix bug and ABC-1 follow-up"}},
	{"hash":"a2","summary":{"raw":"XYZ-10 add feature"}},
	{"hash":"a3","summary":{"raw":"ABC-1 initial work, OTHER-5 ignored"}}
]}`

func TestRunListJiraIDs(t *testing.T) {
	tests := []struct {
		name string
		opts listJiraIDsOptions
		want string
	}{
		{name: "one prefix per line", opts: listJiraIDsOptions{pullRequestID: 7, idPrefixes: []string{"ABC"}}, want: "ABC-1\nABC-2\n"},
		{name: "several prefixes comma separated", opts: listJiraIDsOptions{pullRequestID: 7, idPrefixes: []string{"ABC", "XYZ"}, isCommaSeparated: true}, want: "ABC-1, ABC-2, XYZ-10\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listJiraOpts)
			listJiraOpts = tt.opts
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			api.handleJSON("GET "+prCommitsPath, prCommitsJSON)

			out, err := prCaptureOutput(t, func() error { return runListJiraIDs(nil, nil) })
			if err != nil {
				t.Fatalf("runListJiraIDs() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestRunListJiraIDsErrors(t *testing.T) {
	tests := []struct {
		name     string
		prefixes []string
		setup    func(*fakeAPI)
	}{
		{name: "no prefixes"},
		{name: "API error", prefixes: []string{"ABC"}, setup: func(api *fakeAPI) { api.handleError("GET " + prCommitsPath) }},
		{name: "not JSON", prefixes: []string{"ABC"}, setup: func(api *fakeAPI) { api.handleJSON("GET "+prCommitsPath, `not json`) }},
		{name: "no commits", prefixes: []string{"ABC"}, setup: func(api *fakeAPI) { api.handleJSON("GET "+prCommitsPath, `{"values":[]}`) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listJiraOpts)
			listJiraOpts = listJiraIDsOptions{pullRequestID: 7, idPrefixes: tt.prefixes}
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := prCaptureOutput(t, func() error { return runListJiraIDs(nil, nil) }); err == nil {
				t.Error("runListJiraIDs() error = nil, want error")
			}
		})
	}
}
