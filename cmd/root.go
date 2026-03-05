package cmd

import (
	"os"
	"path/filepath"
)

var version = "dev"

// CLI is the root command definition for Kong.
type CLI struct {
	Merge   MergeCmd   `cmd:"" help:"Merge kubeconfig files from the config directory into a single file."`
	Split   SplitCmd   `cmd:"" help:"Split contexts from a kubeconfig into individual files."`
	List    ListCmd    `cmd:"" help:"List kubeconfig files or contexts."`
	Version VersionCmd `cmd:"" help:"Print version information."`

	// Global flags.
	Dir string `name:"dir" short:"d" help:"Directory containing kubeconfig files." default:"" env:"KUBECONFIG_DIR"`
}

// ConfigDir returns the resolved config directory.
func (c *CLI) ConfigDir() string {
	if c.Dir != "" {
		return c.Dir
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kube", "configs")
}
