package kubeconfig

import (
	"os"
	"path/filepath"
	"testing"

	"k8s.io/client-go/tools/clientcmd/api"
)

func testConfig() *api.Config {
	cfg := api.NewConfig()
	cfg.CurrentContext = "ctx-a"

	cfg.Clusters["cluster-a"] = &api.Cluster{Server: "https://a.example.com"}
	cfg.Clusters["cluster-b"] = &api.Cluster{Server: "https://b.example.com"}

	cfg.AuthInfos["user-a"] = &api.AuthInfo{Token: "token-a"}
	cfg.AuthInfos["user-b"] = &api.AuthInfo{Token: "token-b"}

	cfg.Contexts["ctx-a"] = &api.Context{Cluster: "cluster-a", AuthInfo: "user-a"}
	cfg.Contexts["ctx-b"] = &api.Context{Cluster: "cluster-b", AuthInfo: "user-b"}

	return cfg
}

func TestSplit(t *testing.T) {
	cfg := testConfig()

	t.Run("existing context", func(t *testing.T) {
		split, err := Split(cfg, "ctx-a")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if split.CurrentContext != "ctx-a" {
			t.Errorf("got current context %q, want %q", split.CurrentContext, "ctx-a")
		}
		if len(split.Contexts) != 1 {
			t.Errorf("got %d contexts, want 1", len(split.Contexts))
		}
		if len(split.Clusters) != 1 {
			t.Errorf("got %d clusters, want 1", len(split.Clusters))
		}
		if split.Clusters["cluster-a"].Server != "https://a.example.com" {
			t.Errorf("got server %q, want %q", split.Clusters["cluster-a"].Server, "https://a.example.com")
		}
		if len(split.AuthInfos) != 1 {
			t.Errorf("got %d auth infos, want 1", len(split.AuthInfos))
		}
	})

	t.Run("missing context", func(t *testing.T) {
		_, err := Split(cfg, "nonexistent")
		if err == nil {
			t.Fatal("expected error for missing context")
		}
	})
}

func TestContextNames(t *testing.T) {
	cfg := testConfig()
	names := ContextNames(cfg)
	if len(names) != 2 {
		t.Fatalf("got %d names, want 2", len(names))
	}
	if names[0] != "ctx-a" || names[1] != "ctx-b" {
		t.Errorf("got %v, want [ctx-a ctx-b]", names)
	}
}

func TestListFiles(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.yaml", "b.yml", "c.json", "d", ".hidden", "e.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(""), 0o600); err != nil {
			t.Fatalf("writing test file %s: %v", name, err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "subdir"), 0o755); err != nil {
		t.Fatalf("creating subdir: %v", err)
	}

	files, err := ListFiles(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should include a.yaml, b.yml, c.json, d (no extension) but not .hidden, e.txt, or subdir
	if len(files) != 4 {
		t.Errorf("got %d files, want 4: %v", len(files), files)
	}
}

func TestWriteAndLoad(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.yaml")
	cfg := testConfig()

	if err := Write(cfg, path); err != nil {
		t.Fatalf("write failed: %v", err)
	}

	loaded, err := LoadFile(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if len(loaded.Contexts) != 2 {
		t.Errorf("got %d contexts, want 2", len(loaded.Contexts))
	}
}

func TestBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config")
	if err := os.WriteFile(path, []byte("original"), 0o600); err != nil {
		t.Fatalf("writing test file: %v", err)
	}

	if err := Backup(path); err != nil {
		t.Fatalf("backup failed: %v", err)
	}

	data, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf("reading backup: %v", err)
	}
	if string(data) != "original" {
		t.Errorf("got %q, want %q", string(data), "original")
	}
}

func TestLoadAndMerge(t *testing.T) {
	dir := t.TempDir()

	cfgA := api.NewConfig()
	cfgA.Clusters["cluster-a"] = &api.Cluster{Server: "https://a.example.com"}
	cfgA.AuthInfos["user-a"] = &api.AuthInfo{Token: "token-a"}
	cfgA.Contexts["ctx-a"] = &api.Context{Cluster: "cluster-a", AuthInfo: "user-a"}
	if err := Write(cfgA, filepath.Join(dir, "a.yaml")); err != nil {
		t.Fatalf("writing config a: %v", err)
	}

	cfgB := api.NewConfig()
	cfgB.Clusters["cluster-b"] = &api.Cluster{Server: "https://b.example.com"}
	cfgB.AuthInfos["user-b"] = &api.AuthInfo{Token: "token-b"}
	cfgB.Contexts["ctx-b"] = &api.Context{Cluster: "cluster-b", AuthInfo: "user-b"}
	if err := Write(cfgB, filepath.Join(dir, "b.yaml")); err != nil {
		t.Fatalf("writing config b: %v", err)
	}

	files, _ := ListFiles(dir)
	merged, err := LoadAndMerge(files)
	if err != nil {
		t.Fatalf("merge failed: %v", err)
	}

	if len(merged.Contexts) != 2 {
		t.Errorf("got %d contexts, want 2", len(merged.Contexts))
	}
}
