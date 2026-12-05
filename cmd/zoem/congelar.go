package main

import (
	"flag"
	"fmt"
	"io"

	"github.com/Davfyx07/zoem/internal/zoem"
)

// cmdCongelar implementa `zoem congelar [--req R1,R2]`.
func cmdCongelar(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("congelar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	reqs := fs.String("req", "", "lista de requisitos separados por comas")
	if err := fs.Parse(args); err != nil || !noArgs(fs, stderr) {
		return 2
	}
	p, scope, code := loadScoped(*reqs, stderr)
	if p == nil {
		return code
	}
	if !requireReadable(p, stdout) {
		return 1
	}
	changes, problems, err := zoem.Freeze(p, scope)
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return 2
	}
	if len(problems) > 0 {
		printFindings(stdout, problems)
		return 1
	}
	for _, c := range changes {
		fmt.Fprintln(stdout, c)
	}
	if len(changes) == 0 {
		fmt.Fprintln(stdout, "sin cambios")
	}
	return 0
}
