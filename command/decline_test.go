package command

import (
	"net/http"
	"testing"
)

func TestRunDecline(t *testing.T) {
	tests := []struct {
		name        string
		message     string
		wantComment bool
	}{
		{name: "without message"},
		{name: "with message", message: "Superseded by #8", wantComment: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &declineOpts)
			restore(t, &commentOpts)
			declineOpts = declineOptions{idOptions: idOptions{id: 7}, message: tt.message}
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			api.handleJSON("POST "+prPath+"/decline", prFullJSON)
			api.handleStatus("POST "+prPath+"/comments", http.StatusCreated, `{"id":1}`)

			out, err := prCaptureOutput(t, func() error { return runDecline(nil, nil) })
			if err != nil {
				t.Fatalf("runDecline() error = %v", err)
			}
			assertContains(t, out, "Declined pull request [7].")
			comments := api.requestsTo("POST " + prPath + "/comments")
			if !tt.wantComment {
				if len(comments) != 0 {
					t.Errorf("unexpected comment: %v", comments)
				}
				return
			}
			assertContains(t, out, "Added comment to pull request [7].")
			if len(comments) != 1 {
				t.Fatalf("comment requests = %d, want 1 (requests: %v)", len(comments), api.keys())
			}
			if got := prRaw(prDecodeBody(t, comments[0]), "content"); got != tt.message {
				t.Errorf("comment = %v, want %q", got, tt.message)
			}
		})
	}
}

func TestRunDeclineErrors(t *testing.T) {
	tests := []struct {
		name    string
		message string
		setup   func(*fakeAPI)
	}{
		{name: "decline fails", setup: func(api *fakeAPI) { api.handleError("POST " + prPath + "/decline") }},
		{name: "comment fails", message: "bye", setup: func(api *fakeAPI) {
			api.handleJSON("POST "+prPath+"/decline", prFullJSON)
			api.handleError("POST " + prPath + "/comments")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &declineOpts)
			declineOpts = declineOptions{idOptions: idOptions{id: 7}, message: tt.message}
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			tt.setup(api)
			if _, err := prCaptureOutput(t, func() error { return runDecline(nil, nil) }); err == nil {
				t.Error("runDecline() error = nil, want error")
			}
		})
	}
}
