package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestBuildRefusesUnnamedTree: a tree with no archive.yaml is refused
// before anything is built.
func TestBuildRefusesUnnamedTree(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("../../internal/site/testdata/site")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, "archive.yaml")); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "site")
	err := build([]string{"-archive", root, "-out", out})
	if err == nil || !strings.Contains(err.Error(), "archive.yaml") {
		t.Fatalf("build: %v, want a refusal naming archive.yaml", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("%s exists: built despite the refusal", out)
	}
}

func TestBuildNamedTree(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	if err := build([]string{"-archive", "../../internal/site/testdata/site", "-out", out}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "index.html")); err != nil {
		t.Error(err)
	}
}
