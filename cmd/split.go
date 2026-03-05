package cmd

import (
	"fmt"
	"os"

	"github.com/petersr/kubectl-configctl/internal/kubeconfig"
)

// SplitCmd splits contexts from a kubeconfig into individual files.
type SplitCmd struct {
	Contexts []string `arg:"" optional:"" help:"Context names to split out. If none given, use --all."`
	All      bool     `short:"a" help:"Split all contexts."`
	Source   string   `short:"s" help:"Source kubeconfig file. Defaults to KUBECONFIG or ~/.kube/config." default:"" env:"KUBECONFIG"`
}

func (c *SplitCmd) Run(globals *CLI) error {
	if len(c.Contexts) == 0 && !c.All {
		return fmt.Errorf("specify context names or use --all")
	}

	dir := globals.ConfigDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("creating config dir %s: %w", dir, err)
	}

	source := c.Source
	if source == "" {
		source = kubeconfig.DefaultConfigPath()
	}

	cfg, err := kubeconfig.LoadFile(source)
	if err != nil {
		return fmt.Errorf("loading %s: %w", source, err)
	}

	contexts := c.Contexts
	if c.All {
		contexts = kubeconfig.ContextNames(cfg)
	}

	for _, name := range contexts {
		split, err := kubeconfig.Split(cfg, name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", name, err)
			continue
		}

		dest := kubeconfig.FilePath(dir, name)
		if err := kubeconfig.Write(split, dest); err != nil {
			return fmt.Errorf("writing %s: %w", dest, err)
		}
		fmt.Printf("wrote %s\n", dest)
	}

	return nil
}
