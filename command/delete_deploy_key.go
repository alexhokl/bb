package command

import (
	"fmt"

	"github.com/spf13/cobra"
)

type deleteDeployKeyOptions struct {
	deployKeyScopeOptions
	id int
}

var deleteDeployKeyOpts deleteDeployKeyOptions

func (opts *deleteDeployKeyOptions) validate() error {
	if opts.id <= 0 {
		return fmt.Errorf("invalid access key ID (see bb list deploy-keys)")
	}
	return nil
}

var deleteDeployKeyCmd = &cobra.Command{
	Use:     "deploy-key",
	Aliases: []string{"access-key"},
	Short:   "Delete an access key (read-only SSH deploy key) from a repository or a project",
	RunE:    runDeleteDeployKey,
}

func init() {
	deleteCmd.AddCommand(deleteDeployKeyCmd)
	flags := deleteDeployKeyCmd.Flags()
	deleteDeployKeyOpts.addFlags(flags)
	flags.IntVarP(&deleteDeployKeyOpts.id, "id", "i", 0, "ID of the access key (see bb list deploy-keys)")
	_ = deleteDeployKeyCmd.MarkFlagRequired("id")
}

func runDeleteDeployKey(_ *cobra.Command, _ []string) error {
	if err := deleteDeployKeyOpts.validate(); err != nil {
		return err
	}

	scope, err := deleteDeployKeyOpts.resolve()
	if err != nil {
		return err
	}

	client, err := newDeployKeyClient()
	if err != nil {
		return err
	}

	if err := client.Delete(scope, deleteDeployKeyOpts.id); err != nil {
		return fmt.Errorf("failed to delete access key %d from %s: %w", deleteDeployKeyOpts.id, scope, err)
	}
	fmt.Printf("Access key %d deleted from %s\n", deleteDeployKeyOpts.id, scope)
	return nil
}
