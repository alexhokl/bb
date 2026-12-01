package command

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/alexhokl/bb/internal/pipelineapi"
)

// reference: https://developer.atlassian.com/cloud/bitbucket/rest/api-group-pipelines/#api-repositories-workspace-repo-slug-pipelines-pipeline-uuid-steps-step-uuid-log-get

type getPipelineLogOptions struct {
	buildNumber int32
	step        string
}

var getPipelineLogOpts getPipelineLogOptions

func (opts *getPipelineLogOptions) validate() error {
	if opts.buildNumber < 0 {
		return fmt.Errorf("invalid build number")
	}
	return nil
}

var getPipelineLogCmd = &cobra.Command{
	Use:     "pipeline-log",
	Aliases: []string{"pll"},
	Short:   "Print step logs of a pipeline (latest of the current branch by default)",
	RunE:    runGetPipelineLog,
}

func init() {
	getCmd.AddCommand(getPipelineLogCmd)
	flags := getPipelineLogCmd.Flags()
	flags.Int32VarP(&getPipelineLogOpts.buildNumber, "build-number", "n", 0, "Build number of the pipeline (default: latest pipeline of the current branch)")
	flags.StringVarP(&getPipelineLogOpts.step, "step", "s", "", "Only print the log of the step with this name (case-insensitive)")
}

func runGetPipelineLog(_ *cobra.Command, _ []string) error {
	if err := getPipelineLogOpts.validate(); err != nil {
		return err
	}

	repo, err := getRepositoryInfoFromCurrentPath()
	if err != nil {
		return err
	}
	client, err := newPipelineClient()
	if err != nil {
		return err
	}

	pipeline, err := findPipeline(client, repo, getPipelineLogOpts.buildNumber)
	if err != nil {
		return err
	}
	steps, err := client.Steps(repo.Org, repo.Name, pipeline.UUID)
	if err != nil {
		return fmt.Errorf("failed to get steps of pipeline #%d: %w", pipeline.BuildNumber, err)
	}
	selected, err := selectSteps(steps, getPipelineLogOpts.step)
	if err != nil {
		return err
	}

	for i := range selected {
		s := &selected[i]
		fmt.Printf("==> %s %s\n", stepName(s), colorStatus(s.Status()))
		if err := printStepLog(client, repo.Org, repo.Name, pipeline.UUID, s.UUID); err != nil {
			return fmt.Errorf("failed to get log of step %s: %w", stepName(s), err)
		}
	}
	return nil
}

func printStepLog(client *pipelineapi.Client, workspace, repo, pipelineUUID, stepUUID string) error {
	body, err := client.StepLog(workspace, repo, pipelineUUID, stepUUID)
	if errors.Is(err, pipelineapi.ErrNotFound) {
		fmt.Println("(no log available)")
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	if _, err := io.Copy(os.Stdout, body); err != nil {
		return err
	}
	fmt.Println()
	return nil
}

// selectSteps returns the steps named name (ignoring case), or all steps when
// name is empty.
func selectSteps(steps []pipelineapi.Step, name string) ([]pipelineapi.Step, error) {
	if name == "" {
		return steps, nil
	}
	var selected []pipelineapi.Step
	names := make([]string, 0, len(steps))
	for i := range steps {
		names = append(names, stepName(&steps[i]))
		if strings.EqualFold(steps[i].Name, name) {
			selected = append(selected, steps[i])
		}
	}
	if len(selected) == 0 {
		return nil, fmt.Errorf("no step named %q; steps: %s", name, strings.Join(names, ", "))
	}
	return selected, nil
}

func stepName(s *pipelineapi.Step) string {
	if s.Name == "" {
		return "(unnamed)"
	}
	return s.Name
}
