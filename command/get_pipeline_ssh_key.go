package command

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/alexhokl/bb/internal/pipelineapi"
)

// reference: https://developer.atlassian.com/cloud/bitbucket/rest/api-group-pipelines/#api-repositories-workspace-repo-slug-pipelines-config-ssh-key-pair-get

type getPipelineSSHKeyOptions struct {
	workspace string
	slug      string
}

var getPipelineSSHKeyOpts getPipelineSSHKeyOptions

var getPipelineSSHKeyCmd = &cobra.Command{
	Use:     "pipeline-ssh-key",
	Aliases: []string{"plk"},
	Short:   "Print the public key of the SSH key pair Pipelines uses in a repository",
	Long: `Print the public key of the SSH key pair Pipelines uses in a repository.

The output can be piped into "bb create deploy-key" to give the builds read
access to another repository, e.g.

  bb get pipeline-ssh-key -s mono | bb create deploy-key -s gravity.core -l "mono pipelines"`,
	RunE: runGetPipelineSSHKey,
}

func init() {
	getCmd.AddCommand(getPipelineSSHKeyCmd)
	flags := getPipelineSSHKeyCmd.Flags()
	flags.StringVarP(&getPipelineSSHKeyOpts.workspace, "workspace", "w", "", "Workspace slug (defaults to the current repository's workspace)")
	flags.StringVarP(&getPipelineSSHKeyOpts.slug, "slug", "s", "", "Repository slug (defaults to the current repository)")
}

func runGetPipelineSSHKey(_ *cobra.Command, _ []string) error {
	workspace, slug, err := resolveWorkspaceAndSlug(getPipelineSSHKeyOpts.workspace, getPipelineSSHKeyOpts.slug)
	if err != nil {
		return err
	}
	client, err := newPipelineClient()
	if err != nil {
		return err
	}

	kp, err := client.GetSSHKeyPair(workspace, slug)
	if errors.Is(err, pipelineapi.ErrNotFound) {
		return fmt.Errorf("%s/%s has no Pipelines SSH key pair; generate one in Repository settings → Pipelines → SSH keys", workspace, slug)
	}
	if err != nil {
		return fmt.Errorf("failed to get Pipelines SSH key of %s/%s: %w", workspace, slug, err)
	}
	if kp.PublicKey == "" {
		return fmt.Errorf("%s/%s has no Pipelines SSH public key", workspace, slug)
	}
	fmt.Println(kp.PublicKey)
	return nil
}
