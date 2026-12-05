package main

import (
	"strings"
	"testing"
)

func TestResultadosEndToEnd(t *testing.T) {
	tc := tcYAML("TC-FUN-001-A", "REQ-FUN-001") + "automatizada: true\narchivo: tests/a_test.go\n"
	cfg := "pruebas:\n  comando: \"printf '<testsuite><testcase name=\\\"TestTC_FUN_001_A\\\"/></testsuite>' > zoem/.junit.xml\"\n  junit: zoem/.junit.xml\n"
	mkProject(t, map[string]string{
		"zoem/requisitos/REQ-FUN-001.yaml": strings.Replace(okReq, "Inspección", "Prueba", 1),
		"zoem/pruebas/TC-FUN-001-A.yaml":   tc,
		"tests/a_test.go":                  "x",
		"zoem/config.yaml":                 cfg,
	})
	code, out, errs := runCmd("resultados")
	if code != 0 || !strings.Contains(out, "TC-FUN-001-A: Aprobado / Pass") || !strings.Contains(out, "resultado: 1 pass, 0 fail, 0 bloqueados") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errs)
	}
	if code, out, _ := runCmd("validar"); code != 0 {
		t.Fatalf("validar after resultados: code=%d out=%q", code, out)
	}
}
