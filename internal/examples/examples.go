// Package examples holds the code the docs page shows: one file each,
// compiled with the module, run by the docs build for its picture and
// copied from here onto the page.
package examples

import (
	"embed"
	"strings"
)

//go:embed *.go
var files embed.FS

// Source is the code of the example in <name>.go, without its package clause.
func Source(name string) (string, error) {
	b, err := files.ReadFile(name + ".go")
	if err != nil {
		return "", err
	}
	_, code, _ := strings.Cut(string(b), "package examples\n")
	return strings.TrimSpace(code) + "\n", nil
}
