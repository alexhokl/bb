package command

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/viper"
)

// fakeAPI is a fake Bitbucket Cloud API. Tests register a handler per
// "METHOD /path" (the path includes the API version, e.g.
// "GET /2.0/user") and read back the requests made.
type fakeAPI struct {
	t        *testing.T
	server   *httptest.Server
	mu       sync.Mutex
	handlers map[string]http.HandlerFunc
	requests []fakeRequest
}

// fakeRequest is a request received by fakeAPI.
type fakeRequest struct {
	Key   string // "METHOD /path"
	Query string
	Body  string
	Auth  string
}

// useFakeAPI points every API client of the commands at a fake Bitbucket API
// and saves a valid token in viper, for the duration of the test.
func useFakeAPI(t *testing.T) *fakeAPI {
	t.Helper()
	f := &fakeAPI{t: t, handlers: map[string]http.HandlerFunc{}}
	f.server = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.server.Close)

	original := apiBaseURL
	apiBaseURL = f.server.URL
	t.Cleanup(func() { apiBaseURL = original })

	resetViper(t)
	viper.Set("access_token", "test-token")
	viper.Set("refresh_token", "test-refresh")
	viper.Set("expiry", time.Now().Add(time.Hour))
	return f
}

// URL returns the URL of the fake API for the given path, for "next" links
// of paginated responses.
func (f *fakeAPI) URL(path string) string {
	return f.server.URL + path
}

// handle registers a handler for "METHOD /path".
func (f *fakeAPI) handle(pattern string, handler http.HandlerFunc) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.handlers[pattern] = handler
}

// handleJSON registers a handler answering "METHOD /path" with a JSON body.
func (f *fakeAPI) handleJSON(pattern string, body string) {
	f.handleStatus(pattern, http.StatusOK, body)
}

// handleStatus registers a handler answering "METHOD /path" with the given
// status and JSON body.
func (f *fakeAPI) handleStatus(pattern string, status int, body string) {
	f.handle(pattern, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = fmt.Fprint(w, body)
	})
}

// handleError registers a handler answering "METHOD /path" with HTTP 500.
func (f *fakeAPI) handleError(pattern string) {
	f.handleStatus(pattern, http.StatusInternalServerError, `{"type":"error","error":{"message":"boom"}}`)
}

func (f *fakeAPI) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(body))
	key := r.Method + " " + r.URL.Path

	f.mu.Lock()
	f.requests = append(f.requests, fakeRequest{Key: key, Query: r.URL.RawQuery, Body: string(body), Auth: r.Header.Get("Authorization")})
	handler, ok := f.handlers[key]
	f.mu.Unlock()

	if !ok {
		f.t.Errorf("unexpected request %s?%s", key, r.URL.RawQuery)
		http.Error(w, `{"type":"error","error":{"message":"not found"}}`, http.StatusNotFound)
		return
	}
	handler(w, r)
}

// requestsTo returns the requests received for "METHOD /path".
func (f *fakeAPI) requestsTo(key string) []fakeRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []fakeRequest
	for _, r := range f.requests {
		if r.Key == key {
			out = append(out, r)
		}
	}
	return out
}

// lastRequestTo returns the last request received for "METHOD /path", failing
// the test if there was none.
func (f *fakeAPI) lastRequestTo(key string) fakeRequest {
	f.t.Helper()
	requests := f.requestsTo(key)
	if len(requests) == 0 {
		f.t.Fatalf("no request to %s; requests: %v", key, f.keys())
	}
	return requests[len(requests)-1]
}

func (f *fakeAPI) keys() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var keys []string
	for _, r := range f.requests {
		keys = append(keys, r.Key)
	}
	return keys
}

// captureStdout returns what fn writes to os.Stdout, including what it
// prints with github.com/fatih/color (whose Output otherwise keeps the
// os.Stdout of program start), without colours so that the output does not
// depend on the terminal, and the error fn returns.
func captureStdout(t *testing.T, fn func() error) (string, error) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() error = %v", err)
	}
	originalStdout, originalOutput, originalNoColor := os.Stdout, color.Output, color.NoColor
	os.Stdout, color.Output, color.NoColor = w, w, true
	defer func() { os.Stdout, color.Output, color.NoColor = originalStdout, originalOutput, originalNoColor }()

	done := make(chan string)
	go func() {
		var buf bytes.Buffer
		_, _ = io.Copy(&buf, r)
		done <- buf.String()
	}()

	errFn := fn()
	_ = w.Close()
	return <-done, errFn
}

// assertContains fails the test for each of wants missing from out.
func assertContains(t *testing.T, out string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

// writeTempFile writes content to name in a temporary directory and returns
// its path.
func writeTempFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	return path
}

// decodeJSONBody decodes the JSON object body of a request received by the
// fake API.
func decodeJSONBody(t *testing.T, r fakeRequest) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal([]byte(r.Body), &body); err != nil {
		t.Fatalf("body of %s is not a JSON object: %v (%q)", r.Key, err, r.Body)
	}
	return body
}

// noGitRepo makes an empty directory (not a git repository) the working
// directory for the duration of the test.
func noGitRepo(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

// resetViper clears viper before and after the test, and hides any API token
// of the environment running the tests.
func resetViper(t *testing.T) {
	t.Helper()
	t.Setenv(apiEmailEnvironmentVariable, "")
	t.Setenv(apiTokenEnvironmentVariable, "")
	viper.Reset()
	t.Cleanup(viper.Reset)
}

// restore saves the value pointed to by p and restores it when the test
// finishes, so tests can set the package-level command options freely.
func restore[T any](t *testing.T, p *T) {
	t.Helper()
	saved := *p
	t.Cleanup(func() { *p = saved })
}

// newGitRepo creates a git repository with one commit on branch main and the
// given origin URL (e.g. "git@bitbucket.org:ws/repo.git"), and makes it the
// working directory for the duration of the test.
func newGitRepo(t *testing.T, originURL string) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init", "-q", "-b", "main")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test")
	runGit(t, dir, "config", "commit.gpgsign", "false")
	runGit(t, dir, "commit", "-q", "--allow-empty", "-m", "initial")
	if originURL != "" {
		runGit(t, dir, "remote", "add", "origin", originURL)
	}
	t.Chdir(dir)
	return dir
}

// runGit runs git in dir and returns its trimmed output, failing the test on
// error.
func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}
