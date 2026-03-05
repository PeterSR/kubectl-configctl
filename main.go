package main

import (
	"fmt"
	"os"

	"github.com/alecthomas/kong"
	"github.com/petersr/kubectl-configctl/cmd"
)

// Set via ldflags.
var version = "dev"

func main() {
	cmd.SetVersion(version)

	var cli cmd.CLI
	ctx := kong.Parse(&cli,
		kong.Name("kubectl-configctl"),
		kong.Description("Manage multiple kubeconfig files: merge, split, and list contexts."),
		kong.UsageOnError(),
	)
	if err := ctx.Run(&cli); err != nil {
		fmt.Fprintf(os.Stderr, "kubectl-configctl: %v\n", err)
		os.Exit(1)
	}
}
