package main

import (
	"errors"
	"flag"
)

var (
	ErrPkgNameIsEmpty = errors.New("package name is empty")
)

func main() {
	pkg := parseFlags()

}

func parseFlags() string {
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		panic(ErrPkgNameIsEmpty)
	}

	return args[0]
}
