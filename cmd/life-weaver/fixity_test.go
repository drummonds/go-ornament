package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeBag lays a held bag for item id on disk under person 0, the
// payload data/<name> → bytes, manifests right.
func writeBag(t *testing.T, root, id string, payload map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, "people/0/00/items", id)
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	sum := func(b string) string { h := sha256.Sum256([]byte(b)); return hex.EncodeToString(h[:]) }
	var manifest strings.Builder
	for name, body := range payload {
		write(t, filepath.Join(dir, "data", name), []byte(body))
		fmt.Fprintf(&manifest, "%s  data/%s\n", sum(body), name)
	}
	tags := map[string]string{
		"bagit.txt":           "BagIt-Version: 1.0\nTag-File-Character-Encoding: UTF-8\n",
		"bag-info.txt":        "External-Identifier: " + id + "\n",
		"manifest-sha256.txt": manifest.String(),
	}
	var tagManifest strings.Builder
	for name, body := range tags {
		write(t, filepath.Join(dir, name), []byte(body))
		fmt.Fprintf(&tagManifest, "%s  %s\n", sum(body), name)
	}
	write(t, filepath.Join(dir, "tagmanifest-sha256.txt"), []byte(tagManifest.String()))
	return dir
}

// #87: life-weaver fixity recomputes every held item's checksums, or
// those of the items named, one line each, and fails when any item is
// not sound; it is the monthly fixity run.
func TestFixityAuditsEveryHeldItem(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "archive.yaml"), []byte("name: scratch\npurpose: scratch\nslot: 1\n"))
	writeBag(t, root, "0", map[string]string{"front.tif": "II*\x00one", "photo.yaml": "batch: 1\n"})
	rotten := writeBag(t, root, "1", map[string]string{"front.tif": "II*\x00two"})
	if err := os.MkdirAll(filepath.Join(root, "people/0/00/items/2.partial"), 0o755); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := fixity([]string{"-archive", root}, &out); err != nil {
		t.Fatalf("whole bags: %v\n%s", err, out.String())
	}
	if want := "item 0 (home 0): sound, 5 files\nitem 1 (home 0): sound, 4 files\n"; out.String() != want {
		t.Errorf("report:\n%s\nwant:\n%s", out.String(), want)
	}

	write(t, filepath.Join(rotten, "data", "front.tif"), []byte("II*\x00rot"))
	out.Reset()
	err := fixity([]string{"-archive", root}, &out)
	if err == nil || !strings.Contains(err.Error(), "1 of 2 items") {
		t.Errorf("a rotten master: %v, want 1 of 2 items failed", err)
	}
	if !strings.Contains(out.String(), "item 1 (home 0): FAILED data/front.tif: sha256 does not match the manifest") {
		t.Errorf("report:\n%s", out.String())
	}

	out.Reset()
	if err := fixity([]string{"-archive", root, "0"}, &out); err != nil || strings.Contains(out.String(), "item 1") {
		t.Errorf("the item named alone: %v\n%s", err, out.String())
	}
	if err := fixity([]string{"-archive", root, "2"}, &out); err == nil || !strings.Contains(err.Error(), "reserved") {
		t.Errorf("a reserved id named: %v, want a refusal saying reserved", err)
	}
	if err := fixity([]string{"-archive", root, "9"}, &out); err == nil {
		t.Error("an id never given out named: no error")
	}
}

// write writes body to path, or fails the test.
func write(t *testing.T, path string, body []byte) {
	t.Helper()
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
}
