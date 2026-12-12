package command

import (
	"fmt"

	"github.com/alexhokl/bb/models"
	"github.com/spf13/cobra"
)

type listUsersOptions struct {
	workspace string
}

var listUsersOpts listUsersOptions

func (opts *listUsersOptions) validate() error {
	if opts.workspace == "" {
		return fmt.Errorf("workspace is required")
	}
	return nil
}

var listUsersCmd = &cobra.Command{
	Use:     "users",
	Aliases: []string{"user"},
	Short:   "List users of a workspace",
	RunE:    runListUsers,
}

func init() {
	listCmd.AddCommand(listUsersCmd)
	flags := listUsersCmd.Flags()
	flags.StringVarP(&listUsersOpts.workspace, "workspace", "w", "", "Workspace slug or UUID")
	_ = listUsersCmd.MarkFlagRequired("workspace")
}

func runListUsers(_ *cobra.Command, _ []string) error {
	if err := listUsersOpts.validate(); err != nil {
		return err
	}

	auth, client, err := newAPIClient()
	if err != nil {
		return err
	}

	page, _, err := client.WorkspacesApi.WorkspacesWorkspaceMembersGet(auth, listUsersOpts.workspace)
	if err != nil {
		return err
	}

	for i := range page.Values {
		models.PrintWorkspaceMembership(&page.Values[i])
	}
	return nil
}
