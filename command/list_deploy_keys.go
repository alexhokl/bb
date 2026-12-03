package command

import (
	"fmt"

	"github.com/spf13/cobra"
)

var listDeployKeysOpts deployKeyScopeOptions

var listDeployKeysCmd = &cobra.Command{
	Use:     "deploy-keys",
	Aliases: []string{"deploy-key", "access-keys", "access-key"},
	Short:   "List access keys (read-only SSH deploy keys) of a repository or a project",
	RunE:    runListDeployKeys,
}

func init() {
	listCmd.AddCommand(listDeployKeysCmd)
	listDeployKeysOpts.addFlags(listDeployKeysCmd.Flags())
}

func runListDeployKeys(_ *cobra.Command, _ []string) error {
	scope, err := listDeployKeysOpts.resolve()
	if err != nil {
		return err
	}

	client, err := newDeployKeyClient()
	if err != nil {
		return err
	}

	keys, err := client.List(scope)
	if err != nil {
		return fmt.Errorf("failed to list access keys of %s: %w", scope, err)
	}
	if len(keys) == 0 {
		fmt.Printf("There are no access keys on %s.\n", scope)
		return nil
	}
	for i := range keys {
		fmt.Println(formatDeployKey(&keys[i]))
	}
	return nil
}
