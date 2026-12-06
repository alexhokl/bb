package command

import "testing"

func TestUpdatePipelineConfigOptions_Validate(t *testing.T) {
	tests := []struct {
		name    string
		opts    updatePipelineConfigOptions
		wantErr bool
	}{
		{name: "enable", opts: updatePipelineConfigOptions{enable: true, format: pipelineFormatText}},
		{name: "disable", opts: updatePipelineConfigOptions{disable: true, format: pipelineFormatJSON}},
		{name: "neither", opts: updatePipelineConfigOptions{format: pipelineFormatText}, wantErr: true},
		{name: "both", opts: updatePipelineConfigOptions{enable: true, disable: true, format: pipelineFormatText}, wantErr: true},
		{name: "invalid format", opts: updatePipelineConfigOptions{enable: true, format: "xml"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.opts.validate(); (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
