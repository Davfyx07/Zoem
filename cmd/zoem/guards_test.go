package main

import (
	"os"
	"strings"
	"testing"
)

func TestWritersRefuseUnreadableFiles(t *testing.T) {
	broken := "TC-FUN-001-A:\n  estado: Aprobado / Pass\n fuente: excel\n" // indentación rota
	for _, cmd := range []string{"resultados", "congelar"} {
		mkProject(t, map[string]string{
			"zoem/requisitos/REQ-FUN-001.yaml": okReq,
			"zoem/pruebas/TC-FUN-001-A.yaml":   tcYAML("TC-FUN-001-A", "REQ-FUN-001"),
			"zoem/resultados.yaml":             broken,
			"zoem/config.yaml":                 "pruebas:\n  comando: \"echo '<testsuite/>' > zoem/.junit.xml\"\n  junit: zoem/.junit.xml\n",
		})
		code, out, _ := runCmd(cmd)
		if code != 1 || !strings.Contains(out, "no se puede leer") {
			t.Fatalf("%s: code=%d out=%q", cmd, code, out)
		}
		data, _ := os.ReadFile("zoem/resultados.yaml")
		if string(data) != broken {
			t.Fatalf("%s rewrote an unreadable resultados.yaml", cmd)
		}
		if _, err := os.Stat("zoem/zoem.lock"); err == nil {
			t.Fatalf("%s wrote a lock despite load errors", cmd)
		}
	}
}

func TestUnexpectedArgsAreUsageErrors(t *testing.T) {
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.yaml": okReq})
	for _, args := range [][]string{
		{"congelar", "REQ-FUN-001", "--req", "REQ-FUN-001"},
		{"validar", "extra"},
		{"estado", "extra"},
		{"resultados", "extra"},
		{"nuevo", "req", "extra", "--tipo", "FUN", "--titulo", "x"},
	} {
		if code, _, errs := runCmd(args...); code != 2 || !strings.Contains(errs, "argumento inesperado") {
			t.Errorf("%v: code=%d err=%q", args, code, errs)
		}
	}
}
