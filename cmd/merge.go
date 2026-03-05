package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/petersr/kubectl-configctl/internal/kubeconfig"
)

// MergeCmd merges kubeconfig files from the config directory.
type MergeCmd struct {
	Output string `short:"o" help:"Output file path." default:"" env:"KUBECONFIG"`
	Force  bool   `short:"f" help:"Overwrite output without creating a backup."`
}

func (c *MergeCmd) Run(globals *CLI) error {
	dir := globals.ConfigDir()

	files, err := kubeconfig.ListFiles(dir)
	if err != nil {
		return fmt.Errorf("listing configs in %s: %w", dir, err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no kubeconfig files found in %s", dir)
	}

	merged, err := kubeconfig.LoadAndMerge(files)
	if err != nil {
		return fmt.Errorf("merging configs: %w", err)
	}

	output := c.Output
	if output == "" {
		home, _ := os.UserHomeDir()
		output = filepath.Join(home, ".kube", "config")
	}

	if !c.Force {
		if _, err := os.Stat(output); err == nil {
			if err := kubeconfig.Backup(output); err != nil {
				return fmt.Errorf("backing up %s: %w", output, err)
			}
			fmt.Fprintf(os.Stderr, "backed up %s to %s.bak\n", output, output)
		}
	}

	if err := kubeconfig.Write(merged, output); err != nil {
		return fmt.Errorf("writing merged config: %w", err)
	}

	fmt.Printf("merged %d files into %s\n", len(files), output)
	return nil
}
