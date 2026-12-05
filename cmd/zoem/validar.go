package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Davfyx07/zoem/internal/zoem"
)

// cmdValidar implementa `zoem validar [--fase F] [--req R1,R2]`.
func cmdValidar(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validar", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fase := fs.String("fase", "", "pruebas, construir o revisar")
	reqs := fs.String("req", "", "lista de requisitos separados por comas")
	if err := fs.Parse(args); err != nil || !noArgs(fs, stderr) {
		return 2
	}
	switch *fase {
	case "", zoem.PhaseTests, zoem.PhaseBuild, zoem.PhaseReview:
	default:
		fmt.Fprintf(stderr, "zoem: fase desconocida: %q (use pruebas, construir o revisar)\n", *fase)
		return 2
	}
	p, scope, code := loadScoped(*reqs, stderr)
	if p == nil {
		return code
	}
	findings := zoem.Validate(p, zoem.Options{Phase: *fase, Scope: scope})
	printFindings(stdout, findings)
	if zoem.HasErrors(findings) {
		return 1
	}
	return 0
}

// loadScoped carga el proyecto desde la raíz detectada y resuelve --req.
// Devuelve p == nil y el código de salida si algo falla.
func loadScoped(reqList string, stderr io.Writer) (*zoem.Project, []string, int) {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return nil, nil, 2
	}
	p, err := zoem.Load(zoem.FindRoot(cwd))
	if err != nil {
		fmt.Fprintln(stderr, "zoem:", err)
		return nil, nil, 2
	}
	var scope []string
	if reqList != "" {
		known := map[string]bool{}
		for _, r := range p.Reqs {
			known[r.ID] = true
		}
		for _, id := range strings.Split(reqList, ",") {
			id = strings.TrimSpace(id)
			if !known[id] {
				fmt.Fprintln(stderr, "zoem: requisito desconocido en --req:", id)
				return nil, nil, 2
			}
			scope = append(scope, id)
		}
	}
	return p, scope, 0
}

// printFindings escribe los hallazgos y la línea de resumen.
func printFindings(w io.Writer, findings []zoem.Finding) {
	errs, warns := 0, 0
	for _, f := range findings {
		label := "error"
		if f.Severity == zoem.Warning {
			label = "aviso"
			warns++
		} else {
			errs++
		}
		fmt.Fprintf(w, "%s: %s: %s\n", label, f.ID, f.Msg)
	}
	fmt.Fprintf(w, "resultado: %d errores, %d avisos\n", errs, warns)
}

// requireReadable imprime los errores de carga y devuelve false si los hay:
// ningún comando que escribe debe hacerlo sobre archivos que no pudo leer.
func requireReadable(p *zoem.Project, stdout io.Writer) bool {
	if len(p.LoadErrors) == 0 {
		return true
	}
	printFindings(stdout, p.LoadErrors)
	return false
}

// noArgs rechaza palabras sueltas tras las opciones (que harían ignorar flags).
func noArgs(fs *flag.FlagSet, stderr io.Writer) bool {
	if fs.NArg() == 0 {
		return true
	}
	fmt.Fprintf(stderr, "zoem: argumento inesperado: %q\n", fs.Arg(0))
	return false
}
