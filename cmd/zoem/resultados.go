package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/Davfyx07/zoem/internal/zoem"
)

// cmdResultados implementa `zoem resultados`: ejecuta los tests del
// proyecto, lee su JUnit y actualiza zoem/resultados.yaml.
func cmdResultados(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("resultados", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil || !noArgs(fs, stderr) {
		return 2
	}
	p, _, code := loadScoped("", stderr)
	if p == nil {
		return code
	}
	if !requireReadable(p, stdout) {
		return 1
	}
	path, err := zoem.RunTests(p.Root, p.Config.Tests, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return 2
	}
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return 2
	}
	cases, err := zoem.ParseJUnit(f)
	f.Close()
	if err != nil {
		fmt.Fprintf(stderr, "zoem: JUnit ilegible (%s): %v\n", p.Config.Tests.JUnit, err)
		return 2
	}
	rel, _ := filepath.Rel(p.Root, path)
	sum := zoem.RecordResults(p, cases, "junit:"+filepath.ToSlash(rel), time.Now())
	if err := zoem.SaveResults(p.Root, p.Results); err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return 2
	}
	for _, id := range sum.Recorded {
		fmt.Fprintf(stdout, "%s: %s\n", id, p.Results[id].Status)
	}
	for _, id := range sum.Missing {
		fmt.Fprintf(stdout, "aviso: %s: sin ningún test en el JUnit\n", id)
	}
	for _, id := range sum.Unknown {
		fmt.Fprintf(stdout, "aviso: %s: test con ID de un caso inexistente\n", id)
	}
	fmt.Fprintf(stdout, "resultado: %d pass, %d fail, %d bloqueados\n", sum.Pass, sum.Fail, sum.Blocked)
	return 0
}
