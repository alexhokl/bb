package models

import (
	"fmt"

	"github.com/alexhokl/bb/internal/gpgapi"
	"github.com/fatih/color"
)

// PrintGpgAccountKey prints a single GPG public key entry.
func PrintGpgAccountKey(k *gpgapi.GpgAccountKey) {
	_, _ = color.New(color.FgCyan).Printf("%s", k.Fingerprint)
	if k.KeyID != "" {
		fmt.Printf(" %s", k.KeyID)
	}
	if k.Name != "" {
		_, _ = color.New(color.FgGreen).Printf(" [%s]", k.Name)
	}
	fmt.Println()
}
