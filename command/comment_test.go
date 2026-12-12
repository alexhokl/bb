package command

import (
	"net/http"
	"testing"
)

func TestRunComment(t *testing.T) {
	tests := []struct {
		name string
		opts func(t *testing.T) commentOptions
		want string
	}{
		{
			name: "message",
			opts: func(t *testing.T) commentOptions {
				return commentOptions{idOptions: idOptions{id: 7}, message: "Looks good"}
			},
			want: "Looks good",
		},
		{
			name: "markdown file",
			opts: func(t *testing.T) commentOptions {
				return commentOptions{idOptions: idOptions{id: 7}, markdownFilename: prWriteFile(t, "c.md", "# Review\n\n- fine\n")}
			},
			want: "# Review\n\n- fine\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &commentOpts)
			commentOpts = tt.opts(t)
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			api.handleStatus("POST "+prPath+"/comments", http.StatusCreated, `{"id":1}`)

			out, err := prCaptureOutput(t, func() error { return runComment(nil, nil) })
			if err != nil {
				t.Fatalf("runComment() error = %v", err)
			}
			assertContains(t, out, "Added comment to pull request [7].")
			if got := prRaw(prDecodeBody(t, api.lastRequestTo("POST "+prPath+"/comments")), "content"); got != tt.want {
				t.Errorf("comment = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRunCommentErrors(t *testing.T) {
	tests := []struct {
		name  string
		opts  commentOptions
		setup func(*fakeAPI)
	}{
		{name: "no message", opts: commentOptions{idOptions: idOptions{id: 7}}},
		{name: "missing file", opts: commentOptions{idOptions: idOptions{id: 7}, markdownFilename: "/nonexistent/c.md"}},
		{name: "API error", opts: commentOptions{idOptions: idOptions{id: 7}, message: "hi"}, setup: func(api *fakeAPI) {
			api.handleError("POST " + prPath + "/comments")
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &commentOpts)
			commentOpts = tt.opts
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := prCaptureOutput(t, func() error { return runComment(nil, nil) }); err == nil {
				t.Error("runComment() error = nil, want error")
			}
		})
	}
}
