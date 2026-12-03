package command

import (
	"testing"

	"github.com/alexhokl/bb/swagger"
)

func TestRepositoryPermissionQuery(t *testing.T) {
	got := repositoryPermissionQuery("gravitysupplychain", "looker")
	want := `repository.full_name="gravitysupplychain/looker"`
	if got != want {
		t.Errorf("repositoryPermissionQuery() = %q, want %q", got, want)
	}
}

func TestFormatRepositoryPermission(t *testing.T) {
	tests := []struct {
		name        string
		permissions []swagger.RepositoryPermission
		want        string
	}{
		{
			name:        "no access",
			permissions: nil,
			want:        "none\tws/repo (no access)",
		},
		{
			name: "write access",
			permissions: []swagger.RepositoryPermission{
				{Permission: "write", Repository: &swagger.Repository{FullName: "ws/repo"}},
			},
			want: "write\tws/repo",
		},
		{
			name: "other repository only",
			permissions: []swagger.RepositoryPermission{
				{Permission: "admin", Repository: &swagger.Repository{FullName: "ws/other"}},
			},
			want: "none\tws/repo (no access)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := formatRepositoryPermission("ws", "repo", tt.permissions)
			if got != tt.want {
				t.Errorf("formatRepositoryPermission() = %q, want %q", got, tt.want)
			}
		})
	}
}
