package main

import (
	"flag"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/Davfyx07/zoem/internal/zoem"
)

// cmdEstado implementa `zoem estado [--req R1,R2]`.
func cmdEstado(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("estado", flag.ContinueOnError)
	fs.SetOutput(stderr)
	reqs := fs.String("req", "", "lista de requisitos separados por comas")
	if err := fs.Parse(args); err != nil || !noArgs(fs, stderr) {
		return 2
	}
	p, scope, code := loadScoped(*reqs, stderr)
	if p == nil {
		return code
	}
	rows := zoem.StatusRows(p, scope)
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "REQ\tESTADO\tHU\tCASOS\tCONGELADOS\tPASS/FAIL\tSIGUIENTE")
	verified := 0
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%d\t%d\t%d\t%d/%d\t%s\n", r.ReqID, r.Declared, r.Stories, r.Cases, r.Frozen, r.Pass, r.Fail, r.Next)
		if r.Declared == "Verificado" {
			verified++
		}
	}
	tw.Flush()
	for _, r := range rows {
		if r.Contradiction != "" {
			fmt.Fprintf(stdout, "aviso: %s: %s\n", r.ReqID, r.Contradiction)
		}
	}
	fmt.Fprintf(stdout, "resumen: %d requisitos, %d verificados\n", len(rows), verified)
	return 0
}
