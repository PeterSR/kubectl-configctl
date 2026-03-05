package kubeconfig

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

// LoadFile loads a single kubeconfig file.
func LoadFile(path string) (*api.Config, error) {
	return clientcmd.LoadFromFile(path)
}

// LoadAndMerge loads multiple kubeconfig files and merges them.
func LoadAndMerge(paths []string) (*api.Config, error) {
	rules := &clientcmd.ClientConfigLoadingRules{
		Precedence: paths,
	}
	return rules.Load()
}

// Split extracts a single context with its associated cluster and auth info.
func Split(config *api.Config, contextName string) (*api.Config, error) {
	ctx, ok := config.Contexts[contextName]
	if !ok {
		return nil, fmt.Errorf("context %q not found", contextName)
	}

	out := api.NewConfig()
	out.CurrentContext = contextName
	out.Contexts[contextName] = ctx.DeepCopy()

	if cluster, ok := config.Clusters[ctx.Cluster]; ok {
		out.Clusters[ctx.Cluster] = cluster.DeepCopy()
	}
	if authInfo, ok := config.AuthInfos[ctx.AuthInfo]; ok {
		out.AuthInfos[ctx.AuthInfo] = authInfo.DeepCopy()
	}

	return out, nil
}

// Write writes a kubeconfig to a file.
func Write(config *api.Config, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return clientcmd.WriteToFile(*config, path)
}

// Backup creates a .bak copy of a file.
func Backup(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return os.WriteFile(path+".bak", data, 0o600)
}

// ListFiles returns kubeconfig file paths in a directory.
func ListFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		ext := strings.ToLower(filepath.Ext(name))
		if ext == ".yaml" || ext == ".yml" || ext == ".json" || ext == "" {
			files = append(files, filepath.Join(dir, name))
		}
	}
	return files, nil
}

// ContextNames returns sorted context names from a config.
func ContextNames(config *api.Config) []string {
	names := make([]string, 0, len(config.Contexts))
	for name := range config.Contexts {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// FilePath returns the file path for a context in the config directory.
func FilePath(dir, contextName string) string {
	return filepath.Join(dir, contextName+".yaml")
}

// DefaultConfigPath returns the default kubeconfig path.
func DefaultConfigPath() string {
	if env := os.Getenv("KUBECONFIG"); env != "" {
		return env
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".kube", "config")
}
