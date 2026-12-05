package main

import (
	"strings"
	"testing"
)

func TestEstadoPrintsTable(t *testing.T) {
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.yaml": okReq})
	code, out, _ := runCmd("estado")
	if code != 0 || !strings.Contains(out, "REQ") || !strings.Contains(out, "SIGUIENTE") ||
		!strings.Contains(out, "escribir pruebas") || !strings.Contains(out, "resumen: 1 requisitos, 0 verificados") {
		t.Fatalf("code=%d out=%q", code, out)
	}
}
