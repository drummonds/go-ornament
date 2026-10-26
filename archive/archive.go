// Package archive describes an archive instance: one tree laid out as
// docs/archive.md says, which names itself in archive.yaml at its root.
// Several instances exist, production on the NAS, scratch copies and a
// scale instance for large imports, and the file is what tells them
// apart, so a bulk writer refuses production by asking the tree rather
// than trusting the operator's flag.
package archive

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// File is the instance's description, at the root of the tree.
const File = "archive.yaml"

// Purpose is what an instance is for.
type Purpose string

const (
	Production Purpose = "production" // the one instance on the NAS
	Scratch    Purpose = "scratch"    // a copy to try things on
	Scale      Purpose = "scale"      // large imports and performance tests
)

// Instance is an archive as archive.yaml describes it.
type Instance struct {
	Name    string  `yaml:"name"`
	Purpose Purpose `yaml:"purpose"`
}

// ErrProduction is Bulk's refusal.
var ErrProduction = errors.New("a production archive refuses bulk writes")

// Load reads archive.yaml at root. A tree without one is refused: it does
// not say what it is.
func Load(root string) (Instance, error) {
	path := filepath.Join(root, File)
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Instance{}, fmt.Errorf("%s: no %s, so the tree does not say which archive instance it is", root, File)
		}
		return Instance{}, err
	}
	var in Instance
	if err := yaml.Unmarshal(data, &in); err != nil {
		return Instance{}, fmt.Errorf("%s: %w", path, err)
	}
	if in.Name == "" {
		return Instance{}, fmt.Errorf("%s: no name", path)
	}
	switch in.Purpose {
	case Production, Scratch, Scale:
	case "":
		return Instance{}, fmt.Errorf("%s: no purpose (%s, %s or %s)", path, Production, Scratch, Scale)
	default:
		return Instance{}, fmt.Errorf("%s: purpose %q is not %s, %s or %s", path, in.Purpose, Production, Scratch, Scale)
	}
	return in, nil
}

// String is the instance as the commands report it: "bytestone (production)".
func (in Instance) String() string { return fmt.Sprintf("%s (%s)", in.Name, in.Purpose) }

// Bulk is what a bulk writer (a synthetic generator, a mass import) asks
// before it starts: ErrProduction, naming the instance, for production.
func (in Instance) Bulk() error {
	if in.Purpose == Production {
		return fmt.Errorf("%s: %w", in, ErrProduction)
	}
	return nil
}
