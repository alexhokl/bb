package command

import (
	"context"
	"fmt"

	"github.com/antihax/optional"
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
	auth := context.WithValue(context.Background(), swagger.ContextAccessToken, savedToken.AccessToken)
	config := swagger.NewConfiguration()
	client := swagger.NewAPIClient(config)

	page, _, err := client.RepositoriesApi.UserPermissionsRepositoriesGet(auth, &swagger.RepositoriesApiUserPermissionsRepositoriesGetOpts{
		Q: optional.NewString(repositoryPermissionQuery(workspace, slug)),
	})
	if err != nil {
		return fmt.Errorf("failed to get repository permission: %w", err)
	}

	fmt.Println(formatRepositoryPermission(workspace, slug, page.Values))
	return nil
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
