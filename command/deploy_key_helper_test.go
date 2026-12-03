package command

import (
	"testing"
	"time"

	"github.com/alexhokl/bb/internal/deploykeyapi"
)

func TestFormatDeployKey(t *testing.T) {
	added := time.Date(2026, 12, 1, 9, 30, 0, 0, time.UTC)
	used := time.Date(2026, 12, 2, 12, 41, 0, 0, time.UTC)

	tests := []struct {
		name string
		key  deploykeyapi.DeployKey
		want string
	}{
		{
			name: "all fields",
			key: deploykeyapi.DeployKey{
				ID: 7, Label: "looker", Comment: "deploy_keys/production_env",
				AddedOn: &added, LastUsed: &used,
				CreatedBy: &deploykeyapi.Account{DisplayName: "Alex Ho"},
			},
			want: "7\tlooker\tdeploy_keys/production_env\tadded 2026-12-01 09:30\tlast used 2026-12-02 12:41\tby Alex Ho",
		},
		{
			name: "missing fields",
			key:  deploykeyapi.DeployKey{ID: 8},
			want: "8\t-\t-\tadded -\tnever used\tby -",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatDeployKey(&tt.key); got != tt.want {
				t.Errorf("formatDeployKey() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDeployKeyScopeOptionsResolve(t *testing.T) {
	tests := []struct {
		name    string
		opts    deployKeyScopeOptions
		want    deploykeyapi.Scope
		wantErr bool
	}{
		{
			name: "repository",
			opts: deployKeyScopeOptions{workspace: "ws", slug: "repo"},
			want: deploykeyapi.Scope{Workspace: "ws", RepoSlug: "repo"},
		},
		{
			name: "project",
			opts: deployKeyScopeOptions{workspace: "ws", projectKey: "PROJ"},
			want: deploykeyapi.Scope{Workspace: "ws", ProjectKey: "PROJ"},
		},
		{
			name:    "slug and project key",
			opts:    deployKeyScopeOptions{workspace: "ws", slug: "repo", projectKey: "PROJ"},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.opts.resolve()
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolve() error = %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("resolve() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDeleteDeployKeyOptionsValidate(t *testing.T) {
	if err := (&deleteDeployKeyOptions{id: 0}).validate(); err == nil {
		t.Error("validate() with ID 0: error = nil, want error")
	}
	if err := (&deleteDeployKeyOptions{id: 3}).validate(); err != nil {
		t.Errorf("validate() with ID 3: error = %v", err)
	}
}
