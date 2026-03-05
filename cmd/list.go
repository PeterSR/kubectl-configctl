package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/petersr/kubectl-configctl/internal/kubeconfig"
)

// ListCmd lists kubeconfig files or contexts.
type ListCmd struct {
	Files    ListFilesCmd    `cmd:"" help:"List kubeconfig files in the config directory."`
	Contexts ListContextsCmd `cmd:"" help:"List contexts across all kubeconfig files."`
}

// ListFilesCmd lists files in the config directory.
type ListFilesCmd struct{}

func (c *ListFilesCmd) Run(globals *CLI) error {
	dir := globals.ConfigDir()
	files, err := kubeconfig.ListFiles(dir)
	if err != nil {
		return fmt.Errorf("listing configs in %s: %w", dir, err)
	}
	if len(files) == 0 {
		fmt.Fprintf(os.Stderr, "no kubeconfig files found in %s\n", dir)
		return nil
	}
	for _, f := range files {
		fmt.Println(f)
	}
	return nil
}

// ListContextsCmd lists contexts across all configs.
type ListContextsCmd struct{}

func (c *ListContextsCmd) Run(globals *CLI) error {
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
		return fmt.Errorf("loading configs: %w", err)
	}

	names := kubeconfig.ContextNames(merged)
	if len(names) == 0 {
		fmt.Fprintln(os.Stderr, "no contexts found")
		return nil
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(w, "CONTEXT\tCLUSTER\tAUTH INFO")
	for _, name := range names {
		ctx := merged.Contexts[name]
		fmt.Fprintf(w, "%s\t%s\t%s\n", name, ctx.Cluster, ctx.AuthInfo)
	}
	return w.Flush()
}
