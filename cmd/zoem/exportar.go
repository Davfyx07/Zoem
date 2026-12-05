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

// cmdExportar implementa `zoem exportar [--formato xlsx|md] [-o ruta]`.
func cmdExportar(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("exportar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	formato := fs.String("formato", "xlsx", "xlsx o md")
	out := fs.String("o", "", "ruta de salida (por defecto zoem/zoem.xlsx o zoem/informe.md)")
	if err := fs.Parse(args); err != nil || !noArgs(fs, stderr) {
		return 2
	}
	defaults := map[string]string{"xlsx": "zoem/zoem.xlsx", "md": "zoem/informe.md"}
	if _, ok := defaults[*formato]; !ok {
		fmt.Fprintf(stderr, "zoem: formato desconocido: %q (use xlsx o md)\n", *formato)
		return 2
	}
	p, _, code := loadScoped("", stderr)
	if p == nil {
		return code
	}
	if !requireReadable(p, stdout) {
		return 1
	}
	rel := *out
	if rel == "" {
		rel = defaults[*formato]
	}
	path := rel
	if !filepath.IsAbs(path) {
		path = filepath.Join(p.Root, rel)
	}
	report := zoem.BuildReport(p, time.Now())
	var err error
	switch *formato {
	case "md":
		err = writeFileWith(path, func(w io.Writer) error { return zoem.WriteMarkdownReport(w, report) })
	case "xlsx":
		err = zoem.WriteXLSX(path, report, p.Catalogs)
	}
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return 2
	}
	fmt.Fprintln(stdout, "exportado:", rel)
	return 0
}

func writeFileWith(path string, write func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := write(f); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
