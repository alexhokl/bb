package gpgapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// newTestServer returns a server checking the token and Accept header of
// every request before passing it to handler.
func newTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer token" {
			t.Errorf("Authorization = %q, want %q", got, "Bearer token")
		}
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept = %q, want application/json", got)
		}
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestListFollowsPagination(t *testing.T) {
	var server *httptest.Server
	var paths []string
	server = newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Query().Get("page") == "2" {
			_, _ = fmt.Fprint(w, `{"values":[{"fingerprint":"BBBB","name":"second"}]}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"values":[{"fingerprint":"AAAA","key_id":"1111","name":"first"}],"next":"%s/users/{u1}/gpg-keys?page=2"}`, server.URL)
	})

	keys, err := New(server.URL, "Bearer token", "{u1}").List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(keys) != 2 || keys[0].Fingerprint != "AAAA" || keys[0].KeyID != "1111" || keys[1].Name != "second" {
		t.Errorf("List() = %+v", keys)
	}
	for _, p := range paths {
		if p != "/users/{u1}/gpg-keys" {
			t.Errorf("path = %q, want /users/{u1}/gpg-keys", p)
		}
	}
	if len(paths) != 2 {
		t.Errorf("requests = %d, want 2", len(paths))
	}
}

func TestListErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantMsg string
	}{
		{name: "unexpected status", status: http.StatusForbidden, body: `{"error":"forbidden"}`, wantMsg: "unexpected status 403"},
		{name: "invalid JSON", status: http.StatusOK, body: `not json`, wantMsg: "failed to decode response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = fmt.Fprint(w, tt.body)
			})
			_, err := New(server.URL, "Bearer token", "{u1}").List()
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("List() error = %v, want it to contain %q", err, tt.wantMsg)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/users/{u1}/gpg-keys" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Errorf("Content-Type = %q", got)
		}
		var body map[string]string
		data, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(data, &body); err != nil {
			t.Fatalf("decode body %q: %v", data, err)
		}
		if body["key"] != "ARMORED" || body["name"] != "laptop" || len(body) != 2 {
			t.Errorf("body = %v", body)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = fmt.Fprint(w, `{"type":"gpg_account_key","fingerprint":"AAAA","name":"laptop","created_on":"2026-12-01T09:30:00Z"}`)
	})

	key, err := New(server.URL, "Bearer token", "{u1}").Add("laptop", "ARMORED")
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if key.Fingerprint != "AAAA" || key.Name != "laptop" || key.CreatedOn == nil || key.CreatedOn.Year() != 2026 {
		t.Errorf("Add() = %+v", key)
	}
}

func TestAddErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantMsg string
	}{
		{name: "OK is not Created", status: http.StatusOK, body: `{}`, wantMsg: "unexpected status 200"},
		{name: "bad request", status: http.StatusBadRequest, body: `{"error":{"message":"invalid key"}}`, wantMsg: "invalid key"},
		{name: "invalid JSON", status: http.StatusCreated, body: `not json`, wantMsg: "failed to decode response"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = fmt.Fprint(w, tt.body)
			})
			_, err := New(server.URL, "Bearer token", "{u1}").Add("laptop", "ARMORED")
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("Add() error = %v, want it to contain %q", err, tt.wantMsg)
			}
		})
	}
}

func TestDelete(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/users/{u1}/gpg-keys/AAAA" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	})

	if err := New(server.URL, "Bearer token", "{u1}").Delete("AAAA"); err != nil {
		t.Errorf("Delete() error = %v", err)
	}
}

func TestDeleteUnexpectedStatus(t *testing.T) {
	server := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = fmt.Fprint(w, `{"error":{"message":"no such key"}}`)
	})

	err := New(server.URL, "Bearer token", "{u1}").Delete("AAAA")
	if err == nil || !strings.Contains(err.Error(), "unexpected status 404") || !strings.Contains(err.Error(), "no such key") {
		t.Errorf("Delete() error = %v, want the status and the message", err)
	}
}

func TestRequestFailures(t *testing.T) {
	// a closed server refuses connections
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	client := New(server.URL, "Bearer token", "{u1}")

	if _, err := client.List(); err == nil || !strings.Contains(err.Error(), "request failed") {
		t.Errorf("List() error = %v", err)
	}
	if _, err := client.Add("laptop", "ARMORED"); err == nil || !strings.Contains(err.Error(), "request failed") {
		t.Errorf("Add() error = %v", err)
	}
	if err := client.Delete("AAAA"); err == nil || !strings.Contains(err.Error(), "request failed") {
		t.Errorf("Delete() error = %v", err)
	}

	invalid := New("http://[::1", "Bearer token", "{u1}")
	if _, err := invalid.List(); err == nil {
		t.Error("List() with an invalid base URL: error = nil, want error")
	}
	if _, err := invalid.Add("laptop", "ARMORED"); err == nil {
		t.Error("Add() with an invalid base URL: error = nil, want error")
	}
	if err := invalid.Delete("AAAA"); err == nil {
		t.Error("Delete() with an invalid base URL: error = nil, want error")
	}
}
