// life-weaver builds the static site of lives from a directory of person
// records.
//
//	life-weaver build [-people data/people] [-root .] [-out site]
//	life-weaver id 20000000000     print the URL form of a number
//	life-weaver id jm1fj00         print the number behind a URL form
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"

	"git.bytestone.uk/hum3/life-weaver/internal/person"
	"git.bytestone.uk/hum3/life-weaver/internal/pid"
	"git.bytestone.uk/hum3/life-weaver/internal/site"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "build":
		err = build(os.Args[2:])
	case "id":
		err = id(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "life-weaver:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: life-weaver build [-people DIR] [-root DIR] [-out DIR]\n       life-weaver id NUMBER|CODE")
	os.Exit(2)
}

func build(args []string) error {
	fs := flag.NewFlagSet("build", flag.ExitOnError)
	people := fs.String("people", "data/people", "directory of person records, <id>.yaml")
	root := fs.String("root", ".", "directory the records' file paths are relative to")
	out := fs.String("out", "site", "output directory")
	_ = fs.Parse(args) // ExitOnError
	reg, err := person.Load(*people)
	if err != nil {
		return err
	}
	if err := site.Build(reg, *root, *out); err != nil {
		return err
	}
	fmt.Printf("%d people → %s\n", len(reg.People), *out)
	return nil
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
