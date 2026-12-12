package command

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/alexhokl/bb/swagger"
)

func TestListCommentsOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    listCommentsOptions
		wantErr bool
	}{
		{
			name:    "valid text format",
			opts:    listCommentsOptions{idOptions: idOptions{id: 1}, format: "text"},
			wantErr: false,
		},
		{
			name:    "valid json format",
			opts:    listCommentsOptions{idOptions: idOptions{id: 1}, format: "json"},
			wantErr: false,
		},
		{
			name:    "invalid format",
			opts:    listCommentsOptions{idOptions: idOptions{id: 1}, format: "xml"},
			wantErr: true,
		},
		{
			name:    "invalid zero ID",
			opts:    listCommentsOptions{idOptions: idOptions{id: 0}, format: "text"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.opts.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("listCommentsOptions.validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestFormatCommentLocation(t *testing.T) {
	tests := []struct {
		name   string
		inline *swagger.CommentInline
		want   string
	}{
		{name: "general comment", inline: nil, want: ""},
		{name: "new line only", inline: &swagger.CommentInline{Path: "a.go", To: 10}, want: "a.go:10"},
		{name: "old line only", inline: &swagger.CommentInline{Path: "a.go", From: 7}, want: "a.go:7 (old)"},
		{name: "both lines", inline: &swagger.CommentInline{Path: "a.go", From: 7, To: 10}, want: "a.go:10"},
		{name: "file only", inline: &swagger.CommentInline{Path: "a.go"}, want: "a.go"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatCommentLocation(tt.inline); got != tt.want {
				t.Errorf("formatCommentLocation() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildCommentThreads(t *testing.T) {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	comment := func(id int32, minute int, parentID int32) swagger.PullrequestComment {
		c := swagger.PullrequestComment{Id: id, CreatedOn: base.Add(time.Duration(minute) * time.Minute)}
		if parentID != 0 {
			c.Parent = &swagger.Comment{Id: parentID}
		}
		return c
	}

	tests := []struct {
		name     string
		comments []swagger.PullrequestComment
		want     map[int32][]int32
		order    []int32
	}{
		{
			name:     "empty",
			comments: nil,
			want:     map[int32][]int32{},
			order:    nil,
		},
		{
			name:     "orders top-level comments by creation time",
			comments: []swagger.PullrequestComment{comment(2, 5, 0), comment(1, 1, 0)},
			want:     map[int32][]int32{1: nil, 2: nil},
			order:    []int32{1, 2},
		},
		{
			name: "nests replies and replies to replies under the top-level comment",
			comments: []swagger.PullrequestComment{
				comment(1, 1, 0),
				comment(3, 3, 2),
				comment(2, 2, 1),
				comment(4, 4, 0),
			},
			want:  map[int32][]int32{1: {2, 3}, 4: nil},
			order: []int32{1, 4},
		},
		{
			name:     "reply with missing parent becomes top-level",
			comments: []swagger.PullrequestComment{comment(1, 1, 0), comment(5, 2, 99)},
			want:     map[int32][]int32{1: nil, 5: nil},
			order:    []int32{1, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			threads := buildCommentThreads(tt.comments)
			var order []int32
			got := map[int32][]int32{}
			for _, thread := range threads {
				order = append(order, thread.comment.Id)
				var replyIDs []int32
				for _, r := range thread.replies {
					replyIDs = append(replyIDs, r.Id)
				}
				got[thread.comment.Id] = replyIDs
			}
			if !reflect.DeepEqual(order, tt.order) {
				t.Errorf("thread order = %v, want %v", order, tt.order)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("threads = %v, want %v", got, tt.want)
			}
		})
	}
}

const prCommentsPath = "/2.0/repositories/ws/repo/pullrequests/7/comments"

// prServeCommentPages answers the comments endpoint with two pages: a
// general comment with a reply, then an inline comment that was deleted.
func prServeCommentPages(api *fakeAPI) {
	api.handle("GET "+prCommentsPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("page") == "2" {
			_, _ = fmt.Fprint(w, `{"values":[
				{"id":3,"user":{"display_name":"Carol"},"created_on":"2026-01-01T02:00:00Z",
				 "content":{"raw":"old"},"deleted":true,"inline":{"path":"main.go","to":12}}]}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"values":[
			{"id":1,"user":{"display_name":"Alex"},"created_on":"2026-01-01T00:00:00Z","content":{"raw":"First line\nSecond line"}},
			{"id":2,"user":{"display_name":"Bob"},"created_on":"2026-01-01T01:00:00Z","content":{"raw":"Reply"},"parent":{"id":1}}],
			"next":%q}`, api.URL(prCommentsPath+"?page=2"))
	})
}

func TestRunListCommentsText(t *testing.T) {
	restore(t, &listCommentsOpts)
	listCommentsOpts = listCommentsOptions{idOptions: idOptions{id: 7}, format: commentFormatText}
	newGitRepo(t, "git@bitbucket.org:ws/repo.git")
	api := useFakeAPI(t)
	prServeCommentPages(api)

	out, err := prCaptureOutput(t, func() error { return runListComments(nil, nil) })
	if err != nil {
		t.Fatalf("runListComments() error = %v", err)
	}
	assertContains(t, out,
		"#1 Alex", "    First line\n    Second line",
		"    #2 Bob", "        Reply",
		"#3 Carol", "[main.go:12]", "(deleted)",
	)
	requests := api.requestsTo("GET " + prCommentsPath)
	if len(requests) != 2 {
		t.Fatalf("requests = %d, want 2 pages", len(requests))
	}
	if requests[0].Query != "pagelen=100" || requests[0].Auth != "Bearer test-token" {
		t.Errorf("first request = %+v", requests[0])
	}
	if strings.Contains(out, "old") {
		t.Errorf("content of a deleted comment is shown:\n%s", out)
	}
}

func TestRunListCommentsJSON(t *testing.T) {
	restore(t, &listCommentsOpts)
	listCommentsOpts = listCommentsOptions{idOptions: idOptions{id: 7}, format: commentFormatJSON}
	newGitRepo(t, "git@bitbucket.org:ws/repo.git")
	api := useFakeAPI(t)
	prServeCommentPages(api)

	out, err := prCaptureOutput(t, func() error { return runListComments(nil, nil) })
	if err != nil {
		t.Fatalf("runListComments() error = %v", err)
	}
	var comments []map[string]any
	if err := json.Unmarshal([]byte(out), &comments); err != nil {
		t.Fatalf("output is not a JSON array: %v\n%s", err, out)
	}
	if len(comments) != 3 {
		t.Errorf("comments = %d, want 3", len(comments))
	}
}

func TestRunListCommentsNone(t *testing.T) {
	tests := []struct {
		format string
		want   string
	}{
		{format: commentFormatText, want: "There are no comments on pull request [7].\n"},
		{format: commentFormatJSON, want: "[]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.format, func(t *testing.T) {
			restore(t, &listCommentsOpts)
			listCommentsOpts = listCommentsOptions{idOptions: idOptions{id: 7}, format: tt.format}
			newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			api := useFakeAPI(t)
			api.handleJSON("GET "+prCommentsPath, `{"values":[]}`)

			out, err := prCaptureOutput(t, func() error { return runListComments(nil, nil) })
			if err != nil {
				t.Fatalf("runListComments() error = %v", err)
			}
			if out != tt.want {
				t.Errorf("output = %q, want %q", out, tt.want)
			}
		})
	}
}

func TestRunListCommentsErrors(t *testing.T) {
	tests := []struct {
		name   string
		opts   listCommentsOptions
		noRepo bool
		setup  func(*fakeAPI)
	}{
		{name: "invalid format", opts: listCommentsOptions{idOptions: idOptions{id: 7}, format: "xml"}},
		{name: "not a git repository", opts: listCommentsOptions{idOptions: idOptions{id: 7}, format: "text"}, noRepo: true},
		{name: "API error", opts: listCommentsOptions{idOptions: idOptions{id: 7}, format: "text"}, setup: func(api *fakeAPI) {
			api.handleError("GET " + prCommentsPath)
		}},
		{name: "not JSON", opts: listCommentsOptions{idOptions: idOptions{id: 7}, format: "text"}, setup: func(api *fakeAPI) {
			api.handleJSON("GET "+prCommentsPath, `not json`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &listCommentsOpts)
			listCommentsOpts = tt.opts
			if tt.noRepo {
				prNoRepo(t)
			} else {
				newGitRepo(t, "git@bitbucket.org:ws/repo.git")
			}
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := prCaptureOutput(t, func() error { return runListComments(nil, nil) }); err == nil {
				t.Error("runListComments() error = nil, want error")
			}
		})
	}
}
