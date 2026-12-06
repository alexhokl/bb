package command

import (
	"fmt"

	"github.com/spf13/cobra"
)

// reference: https://developer.atlassian.com/cloud/bitbucket/rest/api-group-pipelines/#api-repositories-workspace-repo-slug-pipelines-config-put

type updatePipelineConfigOptions struct {
	workspace string
	slug      string
	enable    bool
	disable   bool
	format    string
}

var updatePipelineConfigOpts updatePipelineConfigOptions

func (opts *updatePipelineConfigOptions) validate() error {
	if opts.enable == opts.disable {
		return fmt.Errorf("exactly one of --enable or --disable is required")
	}
	return validatePipelineFormat(opts.format)
}

var updatePipelineConfigCmd = &cobra.Command{
	Use:     "pipeline-config",
	Aliases: []string{"plc"},
	Short:   "Enable or disable Pipelines in a repository",
	RunE:    runUpdatePipelineConfig,
}

func init() {
	updateCmd.AddCommand(updatePipelineConfigCmd)
	flags := updatePipelineConfigCmd.Flags()
	flags.StringVarP(&updatePipelineConfigOpts.workspace, "workspace", "w", "", "Workspace slug (defaults to the current repository's workspace)")
	flags.StringVarP(&updatePipelineConfigOpts.slug, "slug", "s", "", "Repository slug (defaults to the current repository)")
	flags.BoolVar(&updatePipelineConfigOpts.enable, "enable", false, "Enable Pipelines")
	flags.BoolVar(&updatePipelineConfigOpts.disable, "disable", false, "Disable Pipelines")
	flags.StringVarP(&updatePipelineConfigOpts.format, "format", "f", pipelineFormatText, "Output format (text or json)")
}

func runUpdatePipelineConfig(_ *cobra.Command, _ []string) error {
	if err := updatePipelineConfigOpts.validate(); err != nil {
		return err
	}

	workspace, slug, err := resolveWorkspaceAndSlug(updatePipelineConfigOpts.workspace, updatePipelineConfigOpts.slug)
	if err != nil {
		return err
	}
	client, err := newPipelineClient()
	if err != nil {
		return err
	}

	cfg, err := client.UpdateConfig(workspace, slug, updatePipelineConfigOpts.enable)
	if err != nil {
		return fmt.Errorf("failed to update Pipelines configuration of %s/%s: %w", workspace, slug, err)
	}
	return printPipelineConfig(workspace, slug, cfg.Enabled, updatePipelineConfigOpts.format)
}
