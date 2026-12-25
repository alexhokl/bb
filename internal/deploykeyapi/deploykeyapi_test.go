package deploykeyapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScopeValidate(t *testing.T) {
	tests := []struct {
		name    string
		scope   Scope
		wantErr bool
	}{
		{name: "repository", scope: Scope{Workspace: "ws", RepoSlug: "repo"}},
		{name: "project", scope: Scope{Workspace: "ws", ProjectKey: "PROJ"}},
		{name: "no workspace", scope: Scope{RepoSlug: "repo"}, wantErr: true},
		{name: "neither", scope: Scope{Workspace: "ws"}, wantErr: true},
		{name: "both", scope: Scope{Workspace: "ws", RepoSlug: "repo", ProjectKey: "PROJ"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.scope.Validate(); (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestListFollowsPagination(t *testing.T) {
	var server *httptest.Server
	var paths []string
	server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.Header.Get("Authorization") != "Bearer token" {
			t.Errorf("Authorization = %q", r.Header.Get("Authorization"))
		}
		if r.URL.Query().Get("page") == "2" {
			_, _ = fmt.Fprint(w, `{"values":[{"id":2,"label":"second","created_by":{"display_name":"Bob"}}]}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"values":[{"id":1,"label":"first","owner":{"display_name":"Alex"}}],"next":"%s/workspaces/ws/projects/PROJ/deploy-keys?page=2"}`, server.URL)
	}))
	defer server.Close()

	keys, err := New(server.URL, "Bearer token").List(Scope{Workspace: "ws", ProjectKey: "PROJ"})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(keys) != 2 || keys[0].ID != 1 || keys[1].ID != 2 {
		t.Fatalf("List() = %+v", keys)
	}
	if keys[0].AddedBy() != "Alex" || keys[1].AddedBy() != "Bob" {
		t.Errorf("AddedBy() = %q, %q", keys[0].AddedBy(), keys[1].AddedBy())
	}
	for _, p := range paths {
		if p != "/workspaces/ws/projects/PROJ/deploy-keys" {
			t.Errorf("path = %q", p)
		}
	}
}

func TestAddSendsKeyAndLabel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repositories/ws/repo/deploy-keys" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		data, _ := io.ReadAll(r.Body)
		var body map[string]string
		_ = json.Unmarshal(data, &body)
		if body["key"] != "ssh-ed25519 AAAA" || body["label"] != "looker" {
			t.Errorf("body = %v", body)
		}
		_, _ = fmt.Fprint(w, `{"id":9,"label":"looker"}`)
	}))
	defer server.Close()

	key, err := New(server.URL, "Bearer token").Add(Scope{Workspace: "ws", RepoSlug: "repo"}, "looker", "ssh-ed25519 AAAA")
	if err != nil {
		t.Fatalf("Add() error = %v", err)
	}
	if key.ID != 9 {
		t.Errorf("ID = %d", key.ID)
	}
}

func TestDelete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/repositories/ws/repo/deploy-keys/9" {
			t.Errorf("request = %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	if err := New(server.URL, "Bearer token").Delete(Scope{Workspace: "ws", RepoSlug: "repo"}, 9); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestErrorStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":{"message":"forbidden"}}`, http.StatusForbidden)
	}))
	defer server.Close()

	if _, err := New(server.URL, "Bearer token").List(Scope{Workspace: "ws", RepoSlug: "repo"}); err == nil {
		t.Fatal("List() error = nil, want error")
	}
}
