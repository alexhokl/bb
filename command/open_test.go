package command

import (
	"net/http"
	"testing"
)

// TestRunOpenErrors covers the paths of open that stop before launching a
// browser; the success path is not tested as it opens the pull request.
func TestRunOpenErrors(t *testing.T) {
	tests := []struct {
		name   string
		id     int32
		noRepo bool
		setup  func(*fakeAPI)
	}{
		{name: "invalid ID", id: 0},
		{name: "not a git repository", id: 7, noRepo: true},
		{name: "pull request not found", id: 7, setup: func(api *fakeAPI) {
			api.handleStatus("GET "+prPath, http.StatusNotFound, `{"type":"error","error":{"message":"not found"}}`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &idOpts)
			idOpts = idOptions{id: tt.id}
			if tt.noRepo {
				prNoRepo(t)
			} else {
				newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			}
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := prCaptureOutput(t, func() error { return runOpen(nil, nil) }); err == nil {
				t.Error("runOpen() error = nil, want error")
			}
		})
	}
}
