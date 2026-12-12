package command

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"golang.org/x/oauth2/bitbucket"
)

func TestGetRepositoryInfoFromCurrentPath(t *testing.T) {
	tests := []struct {
		name     string
		origin   string
		wantOrg  string
		wantName string
	}{
		{name: "ssh with .git", origin: "git@bitbucket.org:ws/repo.git", wantOrg: "ws", wantName: "repo"},
		{name: "ssh without .git", origin: "git@bitbucket.org:ws/repo", wantOrg: "ws", wantName: "repo"},
		{name: "https with .git", origin: "https://bitbucket.org/ws/repo.git", wantOrg: "ws", wantName: "repo"},
		{name: "https with user", origin: "https://alex@bitbucket.org/my_ws/my-repo.git", wantOrg: "my_ws", wantName: "my-repo"},
		{name: "ssh URL form", origin: "ssh://git@bitbucket.org/ws/repo.git", wantOrg: "ws", wantName: "repo"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			newGitRepo(t, tt.origin)
			repo, err := getRepositoryInfoFromCurrentPath()
			if err != nil {
				t.Fatalf("getRepositoryInfoFromCurrentPath() error = %v", err)
			}
			if repo.Org != tt.wantOrg || repo.Name != tt.wantName {
				t.Errorf("repository = %s/%s, want %s/%s", repo.Org, repo.Name, tt.wantOrg, tt.wantName)
			}
		})
	}
}

func TestGetRepositoryInfoFromCurrentPathErrors(t *testing.T) {
	tests := []struct {
		name   string
		origin string
		noRepo bool
	}{
		{name: "not a git repository", noRepo: true},
		{name: "no origin", origin: ""},
		{name: "not Bitbucket", origin: "git@github.com:ws/repo.git"},
		{name: "no repository name", origin: "https://bitbucket.org/ws"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.noRepo {
				prNoRepo(t)
			} else {
				newGitRepo(t, tt.origin)
			}
			if repo, err := getRepositoryInfoFromCurrentPath(); err == nil {
				t.Errorf("getRepositoryInfoFromCurrentPath() = %+v, want error", repo)
			}
		})
	}
}

func TestGetOAuthConfigurationFromViper(t *testing.T) {
	resetViper(t)
	viper.Set("client_id", "id")
	viper.Set("client_secret", "secret")
	viper.Set("port", 9999)

	config, err := getOAuthConfigurationFromViper()
	if err != nil {
		t.Fatalf("getOAuthConfigurationFromViper() error = %v", err)
	}
	if config.ClientId != "id" || config.ClientSecret != "secret" || config.Port != 9999 ||
		config.RedirectURI != "/oauth/callback" || config.Endpoint != bitbucket.Endpoint || len(config.Scopes) != 0 {
		t.Errorf("config = %+v", config)
	}
}

func TestGetOAuthConfigurationFromViperMissingClient(t *testing.T) {
	for _, values := range []map[string]string{
		{},
		{"client_id": "id"},
		{"client_secret": "secret"},
	} {
		t.Run(fmt.Sprint(values), func(t *testing.T) {
			resetViper(t)
			for k, v := range values {
				viper.Set(k, v)
			}
			if _, err := getOAuthConfigurationFromViper(); err == nil {
				t.Error("getOAuthConfigurationFromViper() error = nil, want error")
			}
		})
	}
}

func TestValidateToken(t *testing.T) {
	tests := []struct {
		name    string
		cmdName string
		values  map[string]any
		wantErr bool
	}{
		{name: "login is not checked", cmdName: "login"},
		{
			name:    "valid token",
			cmdName: "whoami",
			values: map[string]any{
				"client_id": "id", "client_secret": "secret",
				"access_token": "access", "refresh_token": "refresh",
				"expiry": time.Now().Add(time.Hour),
			},
		},
		{
			name:    "client not configured",
			cmdName: "whoami",
			values:  map[string]any{"access_token": "access", "expiry": time.Now().Add(time.Hour)},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetViper(t)
			for k, v := range tt.values {
				viper.Set(k, v)
			}
			cmd, _, err := rootCmd.Find([]string{tt.cmdName})
			if err != nil {
				t.Fatalf("Find(%s) error = %v", tt.cmdName, err)
			}
			if err := validateToken(cmd, nil); (err != nil) != tt.wantErr {
				t.Errorf("validateToken() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestRunLoginClientNotConfigured(t *testing.T) {
	resetViper(t)
	if err := runLogin(nil, nil); err == nil {
		t.Error("runLogin() error = nil, want error")
	}
}

func TestInitConfigReadsConfigFile(t *testing.T) {
	resetViper(t)
	restore(t, &cfgFile)
	cfgFile = filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfgFile, []byte("client_id: from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	initConfig()

	if got := viper.GetString("client_id"); got != "from-file" {
		t.Errorf("client_id = %q, want from-file", got)
	}
}

func TestCommandsAreRegistered(t *testing.T) {
	tests := [][]string{
		{"approve"}, {"checkout"}, {"comment"}, {"decline"}, {"describe"}, {"merge"},
		{"open"}, {"unapprove"}, {"whoami"}, {"login"},
		{"pull-request"}, {"pr"},
		{"list", "pull-request"}, {"list", "pr"}, {"list", "comments"}, {"list", "jira"}, {"list", "users"},
		{"get", "user"}, {"update", "pull-request"},
	}
	for _, args := range tests {
		t.Run(fmt.Sprint(args), func(t *testing.T) {
			cmd, rest, err := rootCmd.Find(args)
			if err != nil {
				t.Fatalf("Find(%v) error = %v", args, err)
			}
			if len(rest) != 0 || cmd == rootCmd || cmd.RunE == nil {
				t.Errorf("Find(%v) = %s with remaining args %v", args, cmd.CommandPath(), rest)
			}
		})
	}
}

func TestListCmdWithoutSubject(t *testing.T) {
	out, _ := prCaptureOutput(t, func() error {
		listCmd.Run(listCmd, nil)
		return nil
	})
	assertContains(t, out, "Please specify the subject to be listed")
}
