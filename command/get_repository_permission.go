package command

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"

	"github.com/alexhokl/bb/swagger"
	"github.com/alexhokl/helper/authhelper"
)

type getRepositoryPermissionOptions struct {
	workspace string
	slug      string
}

var getRepositoryPermissionOpts getRepositoryPermissionOptions

var getRepositoryPermissionCmd = &cobra.Command{
	Use:   "repository-permission",
	Short: "Get the effective permission (admin, write or read) of the current user on a repository",
	RunE:  runGetRepositoryPermission,
}

func init() {
	getCmd.AddCommand(getRepositoryPermissionCmd)
	flags := getRepositoryPermissionCmd.Flags()
	flags.StringVarP(&getRepositoryPermissionOpts.workspace, "workspace", "w", "", "Workspace slug (defaults to the current repository's workspace)")
	flags.StringVarP(&getRepositoryPermissionOpts.slug, "slug", "s", "", "Repository slug (defaults to the current repository)")
}

func runGetRepositoryPermission(_ *cobra.Command, _ []string) error {
	workspace, slug, err := resolveWorkspaceAndSlug(getRepositoryPermissionOpts.workspace, getRepositoryPermissionOpts.slug)
	if err != nil {
		return err
	}

	savedToken, err := authhelper.LoadTokenFromViper()
	if err != nil {
		return err
	}

	// /user/permissions/repositories has been removed from the Bitbucket API;
	// its per-workspace replacement is not in the generated swagger client
	apiURL := fmt.Sprintf(
		"%s/2.0/user/workspaces/%s/permissions/repositories?q=%s", apiBaseURL,
		url.PathEscape(workspace),
		url.QueryEscape(repositoryPermissionQuery(workspace, slug)),
	)
	page, err := fetchRepositoryPermissionPage(savedToken.AccessToken, apiURL)
	if err != nil {
		return err
	}

	fmt.Println(formatRepositoryPermission(workspace, slug, page.Values))
	return nil
}

func fetchRepositoryPermissionPage(token, apiURL string) (*swagger.PaginatedRepositoryPermissions, error) {
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to call repository permissions API: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("repository permissions API returned status %d: %s", resp.StatusCode, string(body))
	}

	var page swagger.PaginatedRepositoryPermissions
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}
	return &page, nil
}

// repositoryPermissionQuery builds the filter selecting a single repository
// from the permissions of the current user
func repositoryPermissionQuery(workspace, slug string) string {
	return fmt.Sprintf("repository.full_name=%q", workspace+"/"+slug)
}

// formatRepositoryPermission returns the permission of the current user on
// the repository, or a message saying the user has no access to it
func formatRepositoryPermission(workspace, slug string, permissions []swagger.RepositoryPermission) string {
	fullName := workspace + "/" + slug
	for _, p := range permissions {
		if p.Repository == nil || p.Repository.FullName == "" || p.Repository.FullName == fullName {
			return fmt.Sprintf("%s\t%s", p.Permission, fullName)
		}
	}
	return fmt.Sprintf("none\t%s (no access)", fullName)
}
