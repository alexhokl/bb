package command

import (
	"fmt"
	"strings"

	"github.com/alexhokl/helper/git"
	"github.com/spf13/cobra"

	"github.com/alexhokl/bb/internal/pipelineapi"
)

// reference: https://developer.atlassian.com/cloud/bitbucket/rest/api-group-pipelines/#api-repositories-workspace-repo-slug-pipelines-post

type createPipelineOptions struct {
	branch   string
	custom   string
	format   string
	wait     bool
	interval int
}

var createPipelineOpts createPipelineOptions

func (opts *createPipelineOptions) validate() error {
	if strings.TrimSpace(opts.branch) != opts.branch {
		return fmt.Errorf("invalid branch name %q", opts.branch)
	}
	if strings.TrimSpace(opts.custom) != opts.custom {
		return fmt.Errorf("invalid custom pipeline name %q", opts.custom)
	}
	if opts.wait && opts.interval < 1 {
		return fmt.Errorf("interval must be at least 1 second")
	}
	return validatePipelineFormat(opts.format)
}

var createPipelineCmd = &cobra.Command{
	Use:     "pipeline",
	Aliases: []string{"pl"},
	Short:   "Start a pipeline on the head of a branch (the current branch by default)",
	RunE:    runCreatePipeline,
}

func init() {
	createCmd.AddCommand(createPipelineCmd)
	flags := createPipelineCmd.Flags()
	flags.StringVarP(&createPipelineOpts.branch, "branch", "b", "", "Branch to build (default: the current branch)")
	flags.StringVarP(&createPipelineOpts.custom, "custom", "c", "", "Name of a custom pipeline in bitbucket-pipelines.yml (default: the pipeline of the branch)")
	flags.StringVarP(&createPipelineOpts.format, "format", "f", pipelineFormatText, "Output format (text or json)")
	flags.BoolVarP(&createPipelineOpts.wait, "wait", "w", false, "Wait until the pipeline completes; exit with an error unless it is successful")
	flags.IntVar(&createPipelineOpts.interval, "interval", 10, "Polling interval in seconds when waiting")
}

func runCreatePipeline(_ *cobra.Command, _ []string) error {
	if err := createPipelineOpts.validate(); err != nil {
		return err
	}

	repo, err := getRepositoryInfoFromCurrentPath()
	if err != nil {
		return err
	}
	branch := createPipelineOpts.branch
	if branch == "" {
		branch, err = git.GetCurrentBranchName()
		if err != nil {
			return fmt.Errorf("failed to get current branch: %w", err)
		}
	}
	client, err := newPipelineClient()
	if err != nil {
		return err
	}

	pipeline, err := client.Run(repo.Org, repo.Name, pipelineapi.RunOptions{Branch: branch, Custom: createPipelineOpts.custom})
	if err != nil {
		return fmt.Errorf("failed to start pipeline on branch %s: %w", branch, err)
	}

	return showPipeline(client, repo, pipeline, createPipelineOpts.format, createPipelineOpts.wait, createPipelineOpts.interval)
}
