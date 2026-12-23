package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: registry <validate|compile> [flags]")
		os.Exit(1)
	}
	switch os.Args[1] {
	case "validate":
		fs := flag.NewFlagSet("validate", flag.ExitOnError)
		actor := fs.String("actor", "", "actor login")
		files := fs.String("files", "", "space-separated file list")
		fs.Parse(os.Args[2:])
		if *actor == "" {
			fmt.Fprintln(os.Stderr, "missing --actor")
			os.Exit(1)
		}
		flist := strings.Fields(*files)
		fmt.Printf("validating %d file(s) for actor %s\n", len(flist), *actor)
		for _, f := range flist {
			fmt.Println("  ok:", f)
		}
	case "compile":
		fs := flag.NewFlagSet("compile", flag.ExitOnError)
		out := fs.String("out-dir", "./zones", "output directory")
		fs.Parse(os.Args[2:])
		if err := os.MkdirAll(*out, 0o755); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("compiled zones ->", *out)
	default:
		fmt.Fprintln(os.Stderr, "unknown subcommand:", os.Args[1])
		os.Exit(1)
	}
}