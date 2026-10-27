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
	// Slot is the instance's place among the Slots that may serve at
	// once, and so its address: production is slot 0, said or not; a
	// scratch or scale instance says its own, 1 to Slots-1.
	Slot int `yaml:"slot"`
}

// BasePort is slot 0's port, production's, which the archive's clients
// default to; slot n serves on BasePort+n. Slots is how many there are.
const (
	BasePort = 8321
	Slots    = 10
)

// Addr is where the instance serves unless told otherwise: localhost, at
// its slot's port.
func (in Instance) Addr() string { return fmt.Sprintf("localhost:%d", BasePort+in.Slot) }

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
	switch {
	case in.Purpose == Production && in.Slot != 0:
		return Instance{}, fmt.Errorf("%s: production is slot 0, not %d", path, in.Slot)
	case in.Purpose != Production && in.Slot == 0:
		return Instance{}, fmt.Errorf("%s: a %s instance needs a slot of its own, 1 to %d (slot 0 is production's)", path, in.Purpose, Slots-1)
	case in.Slot < 0 || in.Slot >= Slots:
		return Instance{}, fmt.Errorf("%s: slot %d is not 0 to %d", path, in.Slot, Slots-1)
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
