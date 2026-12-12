package command

import (
	"net/http"
	"testing"
)

func TestRunCheckout(t *testing.T) {
	tests := []struct {
		name      string
		opts      checkoutOptions
		wantMerge bool
	}{
		{name: "merges destination", opts: checkoutOptions{idOptions: idOptions{id: 7}, isShowStat: true}, wantMerge: true},
		{name: "no merge", opts: checkoutOptions{idOptions: idOptions{id: 7}, isNoMergeFromDestination: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &checkoutOpts)
			checkoutOpts = tt.opts
			dir := prNewRepoWithRemote(t)
			// start on another branch without a local copy of the source
			// branch, as after a fresh clone
			runGit(t, dir, "checkout", "-q", "-b", "other")
			runGit(t, dir, "branch", "-q", "-D", "feature")
			api := useFakeAPI(t)
			api.handleJSON("GET "+prPath, prFullJSON)

			out, err := prCaptureOutput(t, func() error { return runCheckout(nil, nil) })
			if err != nil {
				t.Fatalf("runCheckout() error = %v\n%s", err, out)
			}
			assertContains(t, out,
				"Downloaded the latest information from BitBucket.",
				"Checked out branch main.",
				"Pulled the latest code of branch main.",
				"Checked out branch feature.",
				"Pulled the latest code of branch feature.",
			)
			if tt.wantMerge {
				assertContains(t, out, "Merged from branch main into feature.")
			}
			if branch := runGit(t, dir, "branch", "--show-current"); branch != "feature" {
				t.Errorf("current branch = %q, want feature", branch)
			}
		})
	}
}

func TestRunCheckoutErrors(t *testing.T) {
	tests := []struct {
		name  string
		id    int32
		dirty bool
		setup func(*fakeAPI)
	}{
		{name: "invalid ID", id: 0},
		{name: "dirty working directory", id: 7, dirty: true},
		{name: "pull request not found", id: 7, setup: func(api *fakeAPI) {
			api.handleStatus("GET "+prPath, http.StatusNotFound, `{"type":"error","error":{"message":"not found"}}`)
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore(t, &checkoutOpts)
			checkoutOpts = checkoutOptions{idOptions: idOptions{id: tt.id}}
			dir := prNewRepoWithRemote(t)
			if tt.dirty {
				prWriteFileIn(t, dir, "untracked.txt")
			}
			api := useFakeAPI(t)
			if tt.setup != nil {
				tt.setup(api)
			}
			if _, err := prCaptureOutput(t, func() error { return runCheckout(nil, nil) }); err == nil {
				t.Error("runCheckout() error = nil, want error")
			}
		})
	}
}
