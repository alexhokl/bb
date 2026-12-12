package models

import (
	"fmt"

	"github.com/alexhokl/bb/swagger"
	"github.com/fatih/color"
)

// PrintSshAccountKey prints a single SSH public key entry.
func PrintSshAccountKey(k *swagger.SshAccountKey) {
	_, _ = color.New(color.FgCyan).Printf("%s", k.Uuid)
	if k.Comment != "" {
		fmt.Printf(" %s", k.Comment)
	}
	if k.Label != "" {
		_, _ = color.New(color.FgGreen).Printf(" [%s]", k.Label)
	}
	if !k.LastUsed.IsZero() {
		fmt.Printf(" (last used %s)", k.LastUsed.Format("2006-01-02 15:04"))
	}
	fmt.Println()
}
