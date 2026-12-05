package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/Davfyx07/zoem/internal/zoem"
)

const nuevoUsage = "uso: zoem nuevo req --tipo FUN|NFR|INT --titulo T | hu --titulo T | tc --req R --titulo T | bug --caso TC --resumen S"

// cmdNuevo implementa `zoem nuevo req|tc|bug`.
func cmdNuevo(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, nuevoUsage)
		return 2
	}
	kind := args[0]
	fs := flag.NewFlagSet("nuevo "+kind, flag.ContinueOnError)
	fs.SetOutput(stderr)
	tipo := fs.String("tipo", "", "FUN, NFR o INT")
	titulo := fs.String("titulo", "", "título")
	req := fs.String("req", "", "ID del requisito")
	caso := fs.String("caso", "", "ID del caso de prueba")
	resumen := fs.String("resumen", "", "resumen del defecto")
	if err := fs.Parse(args[1:]); err != nil || !noArgs(fs, stderr) {
		return 2
	}
	required := map[string][]string{"req": {"tipo", "titulo"}, "hu": {"titulo"}, "tc": {"req", "titulo"}, "bug": {"caso", "resumen"}}
	names, ok := required[kind]
	if !ok {
		fmt.Fprintln(stderr, nuevoUsage)
		return 2
	}
	for _, n := range names {
		if fs.Lookup(n).Value.String() == "" {
			fmt.Fprintf(stderr, "zoem: falta --%s\n", n)
			return 2
		}
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return 2
	}
	root := zoem.FindRoot(cwd)
	var rel string
	switch kind {
	case "req":
		if *tipo != "FUN" && *tipo != "NFR" && *tipo != "INT" {
			fmt.Fprintln(stderr, "zoem: --tipo debe ser FUN, NFR o INT")
			return 2
		}
		rel, err = zoem.NewRequirement(root, *tipo, *titulo, time.Now())
	case "hu":
		rel, err = zoem.NewStory(root, *titulo)
	case "tc":
		rel, err = zoem.NewTestCase(root, *req, *titulo)
	case "bug":
		rel, err = zoem.NewDefect(root, *caso, *resumen)
	}
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return 2
	}
	fmt.Fprintln(stdout, "creado:", rel)
	return 0
}
