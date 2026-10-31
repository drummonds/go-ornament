// life-weaver builds the static site of lives from the bytestone archive:
// the register of person records and the files they name.
//
//	life-weaver build [-archive DIR] [-out site]
//	life-weaver serve [-archive DIR] [-addr HOST:PORT]        the archive service's API: the register, deposits; on localhost:8321+slot by default
//	life-weaver fixity [-archive DIR] [ITEM ...]              recompute every held item's checksums from disk, or the items named; fails on any fault
//	life-weaver id 20000000000     print the URL form of a number
//	life-weaver id jm1fj00         print the number behind a URL form
//	life-weaver dir jm1fj00        print the person's directory under people/
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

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
	case "fixity":
		err = fixity(os.Args[2:], os.Stdout)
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
	fmt.Fprintln(os.Stderr, "usage: life-weaver build [-archive DIR] [-out DIR]\n       life-weaver serve [-archive DIR] [-addr HOST:PORT]\n       life-weaver fixity [-archive DIR] [ITEM ...]\n       life-weaver id NUMBER|CODE\n       life-weaver dir NUMBER|CODE")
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

// serve runs the archive service's API over the archive at -archive, on
// its slot's address unless -addr says otherwise.
func serve(args []string) error {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	dir := fs.String("archive", defaultArchive(), "the archive (or a mirror of it)")
	addr := fs.String("addr", "", "address to listen on; by default localhost at the instance's slot: 8321 for production, 8321+slot otherwise")
	_ = fs.Parse(args) // ExitOnError
	in, reg, err := open(*dir)
	if err != nil {
		return err
	}
	if *addr == "" {
		*addr = in.Addr()
	}
	if err := listenOn(in, *addr, whoIsAt); err != nil {
		return err
	}
	items, err := item.Open(*dir)
	if err != nil {
		return err
	}
	fmt.Printf("life-weaver %s: archive %s, slot %d, %d people from %s on http://%s/people\n", version(), in, in.Slot, len(reg.People), *dir, *addr)
	return http.ListenAndServe(*addr, service.New(in, reg, items, version()).Handler())
}

// fixity recomputes the checksums of every held item in the archive at
// -archive, or of the items named, from the bags on disk, and reports
// each on out: the monthly fixity run (#87). It fails when any item is
// not sound or wants renditions for a picture, or an item named is not
// held.
func fixity(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("fixity", flag.ExitOnError)
	dir := fs.String("archive", defaultArchive(), "the archive (or a mirror of it)")
	_ = fs.Parse(args) // ExitOnError
	if _, err := archive.Load(*dir); err != nil {
		return err
	}
	items, err := item.Open(*dir)
	if err != nil {
		return err
	}
	ids := items.Held()
	if fs.NArg() > 0 {
		ids = ids[:0]
		for _, a := range fs.Args() {
			id, err := pid.Parse(a)
			if err != nil {
				return fmt.Errorf("%s: %w", a, err)
			}
			ids = append(ids, id)
		}
	}
	failed, wanting := 0, 0
	for _, id := range ids {
		f, ok := items.Fixity(id)
		switch {
		case !ok:
			return fmt.Errorf("item %s is not known to the archive", id)
		case f.Status != item.Held:
			return fmt.Errorf("item %s is %s: nothing to check", id, f.Status)
		case f.Sound && len(f.Unrendered) > 0:
			wanting++
			_, _ = fmt.Fprintf(out, "item %s (home %s): sound, %d files; no renditions for %s\n", id, f.Home, f.Checked, strings.Join(f.Unrendered, ", "))
		case f.Sound:
			_, _ = fmt.Fprintf(out, "item %s (home %s): sound, %d files\n", id, f.Home, f.Checked)
		default:
			failed++
			for _, fl := range f.Failures {
				_, _ = fmt.Fprintf(out, "item %s (home %s): FAILED %s: %s\n", id, f.Home, fl.File, fl.Reason)
			}
		}
	}
	switch {
	case failed > 0 && wanting > 0:
		return fmt.Errorf("%d of %d items failed their fixity check, and %d want renditions", failed, len(ids), wanting)
	case failed > 0:
		return fmt.Errorf("%d of %d items failed their fixity check", failed, len(ids))
	case wanting > 0:
		return fmt.Errorf("%d of %d items want renditions: whole, but not shown until re-developed", wanting, len(ids))
	}
	return nil
}

// listenOn is the rule that lets several instances serve at once without
// one taking another's address: who is at addr already decides. No one,
// listen; this instance, it is already serving; another instance, that
// one has the address; anything else, the address is taken.
func listenOn(in archive.Instance, addr string, whoIsAt func(addr string) (archive.Instance, bool)) error {
	there, answering := whoIsAt(addr)
	switch {
	case !answering:
		return nil
	case there.Name == in.Name:
		return fmt.Errorf("%s is already serving on %s", in.Name, addr)
	case there.Name != "":
		return fmt.Errorf("%s has %s: it is %s, slot %d", there.Name, addr, there, there.Slot)
	default:
		return fmt.Errorf("%s is taken by something other than life-weaver", addr)
	}
}

// whoIsAt asks the archive service at addr which instance it is: the
// instance and true when one answers, false when nothing does, and an
// unnamed instance and true when something that is not life-weaver does.
func whoIsAt(addr string) (archive.Instance, bool) {
	client := &http.Client{Timeout: time.Second}
	resp, err := client.Get("http://" + addr + "/version")
	if err != nil {
		return archive.Instance{}, false
	}
	defer func() { _ = resp.Body.Close() }()
	var v struct {
		Instance struct {
			Name    string          `json:"name"`
			Purpose archive.Purpose `json:"purpose"`
			Slot    int             `json:"slot"`
		} `json:"instance"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(resp.Body).Decode(&v) != nil {
		return archive.Instance{}, true
	}
	return archive.Instance{Name: v.Instance.Name, Purpose: v.Instance.Purpose, Slot: v.Instance.Slot}, true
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
