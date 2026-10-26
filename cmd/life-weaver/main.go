// life-weaver builds the static site of lives from the bytestone archive:
// the register of person records and the files they name.
//
//	life-weaver build [-archive DIR] [-out site]
//	life-weaver serve [-archive DIR] [-addr localhost:8321]   the archive service's API: the register, deposits
//	life-weaver id 20000000000     print the URL form of a number
//	life-weaver id jm1fj00         print the number behind a URL form
//	life-weaver dir jm1fj00        print the person's directory under people/
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"

	"git.bytestone.uk/hum3/life-weaver/archive"
	service "git.bytestone.uk/hum3/life-weaver/internal/archive"
	"git.bytestone.uk/hum3/life-weaver/internal/item"
	"git.bytestone.uk/hum3/life-weaver/internal/site"
	"git.bytestone.uk/hum3/life-weaver/person"
	"git.bytestone.uk/hum3/life-weaver/pid"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "build":
		err = build(os.Args[2:])
	case "serve":
		err = serve(os.Args[2:])
	case "id":
		err = id(os.Args[2:])
	case "dir":
		err = dir(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "life-weaver:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: life-weaver build [-archive DIR] [-out DIR]\n       life-weaver serve [-archive DIR] [-addr HOST:PORT]\n       life-weaver id NUMBER|CODE\n       life-weaver dir NUMBER|CODE")
	os.Exit(2)
}

// defaultArchive is the local mirror of the archive.
func defaultArchive() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local/share/bytestone/archive")
}

// open loads the archive instance at dir and its register: the instance
// first, so a tree that does not say which it is (archive.Load) is
// refused before anything is read or written.
func open(dir string) (archive.Instance, *person.Register, error) {
	in, err := archive.Load(dir)
	if err != nil {
		return in, nil, err
	}
	reg, err := person.Load(filepath.Join(dir, "people"))
	return in, reg, err
}

func build(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	dir := fs.String("archive", defaultArchive(), "the archive (or a mirror of it): archive.yaml, people/<dir>/person.yaml and the files the records name")
	out := fs.String("out", "site", "output directory")
	_ = fs.Parse(args) // ExitOnError
	in, reg, err := open(*dir)
	if err != nil {
		return err
	}
	fmt.Printf("archive %s: %d people\n", in, len(reg.People))
	if err := site.Build(reg, *out, os.Stderr); err != nil {
		return err
	}
	fmt.Printf("%d people → %s\n", len(reg.People), *out)
	return nil
}

// defaultAddr is where the service listens unless -addr says otherwise:
// production's address, which the clients default to.
const defaultAddr = "localhost:8321"

// serve runs the archive service's API over the archive at -archive.
func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	dir := fs.String("archive", defaultArchive(), "the archive (or a mirror of it)")
	addr := fs.String("addr", defaultAddr, "address to listen on; a non-production instance must be given one")
	_ = fs.Parse(args) // ExitOnError
	given := false
	fs.Visit(func(f *flag.Flag) { given = given || f.Name == "addr" })
	in, reg, err := open(*dir)
	if err != nil {
		return err
	}
	if err := listenOn(in, *addr, given); err != nil {
		return err
	}
	items, err := item.Open(*dir)
	if err != nil {
		return err
	}
	fmt.Printf("life-weaver %s: archive %s, %d people from %s on http://%s/people\n", version(), in, len(reg.People), *dir, *addr)
	return http.ListenAndServe(*addr, service.New(in, reg, items, version()).Handler())
}

// listenOn is the rule that keeps a scratch or scale instance off
// production's address by accident: the default address is production's
// unless -addr named it, so several instances run at once, each where
// its operator put it.
func listenOn(in archive.Instance, addr string, given bool) error {
	if given || in.Purpose == archive.Production {
		return nil
	}
	return fmt.Errorf("%s is a %s instance, not production: give it its own -addr (%s is production's)", in.Name, in.Purpose, addr)
}

// release is set by goreleaser (-X main.release=v…) on a binary release.
var release string

// version is the release serving: goreleaser's, else the module version a
// go install from the proxy carried, else (devel) for a local build.
func version() string {
	if release != "" {
		return release
	}
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return bi.Main.Version
	}
	return "(devel)"
}

func id(args []string) error {
	if len(args) != 1 {
		usage()
	}
	if n, err := strconv.ParseUint(args[0], 10, 64); err == nil {
		fmt.Println(pid.ID(n))
		return nil
	}
	n, err := pid.Parse(args[0])
	if err != nil {
		return err
	}
	fmt.Println(uint64(n))
	return nil
}

// dir prints the person's directory under people/ (pid.Dir).
func dir(args []string) error {
	if len(args) != 1 {
		usage()
	}
	var p pid.ID
	if n, err := strconv.ParseUint(args[0], 10, 64); err == nil {
		p = pid.ID(n)
	} else if p, err = pid.Parse(args[0]); err != nil {
		return err
	}
	fmt.Println(p.Dir())
	return nil
}
