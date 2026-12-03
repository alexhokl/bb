package command

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

type createDeployKeyOptions struct {
	deployKeyScopeOptions
	key   string
	label string
}

var createDeployKeyOpts createDeployKeyOptions

func (opts *createDeployKeyOptions) validate() error {
	if strings.TrimSpace(opts.key) == "" {
		return fmt.Errorf("key is required (provide via --key or piped stdin)")
	}
	if strings.TrimSpace(opts.label) == "" {
		return fmt.Errorf("label is required (pass --label)")
	}
	return nil
}

var createDeployKeyCmd = &cobra.Command{
	Use:     "deploy-key",
	Aliases: []string{"access-key"},
	Short:   "Add an access key (read-only SSH deploy key) to a repository or a project",
	RunE:    runCreateDeployKey,
}

func init() {
	createCmd.AddCommand(createDeployKeyCmd)
	flags := createDeployKeyCmd.Flags()
	createDeployKeyOpts.addFlags(flags)
	flags.StringVarP(&createDeployKeyOpts.key, "key", "k", "", "Public SSH key, e.g. \"ssh-ed25519 AAAA... comment\" (otherwise read from stdin when piped)")
	flags.StringVarP(&createDeployKeyOpts.label, "label", "l", "", "Label of the key (required)")
	_ = createDeployKeyCmd.MarkFlagRequired("label")
}

func runCreateDeployKey(_ *cobra.Command, _ []string) error {
	if createDeployKeyOpts.key == "" {
		stdin, err := readStdinIfPiped()
		if err != nil {
			return err
		}
		createDeployKeyOpts.key = stdin
	}
	if err := createDeployKeyOpts.validate(); err != nil {
		return err
	}

	scope, err := createDeployKeyOpts.resolve()
	if err != nil {
		return err
	}

	client, err := newDeployKeyClient()
	if err != nil {
		return err
	}

	key, err := client.Add(scope, createDeployKeyOpts.label, strings.TrimSpace(createDeployKeyOpts.key))
	if err != nil {
		return fmt.Errorf("failed to add access key to %s: %w", scope, err)
	}
	fmt.Println(formatDeployKey(key))
	return nil
}
