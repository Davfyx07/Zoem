package main

import (
	"strings"
	"testing"
)

func TestCongelarCmd(t *testing.T) {
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.yaml": okReq})
	if code, out, _ := runCmd("congelar"); code != 1 || !strings.Contains(out, "error: REQ-FUN-001:") {
		t.Fatalf("no cases: code=%d out=%q", code, out)
	}
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.yaml": okReq, "zoem/pruebas/TC-FUN-001-A.yaml": tcYAML("TC-FUN-001-A", "REQ-FUN-001")})
	if code, out, _ := runCmd("congelar"); code != 0 || !strings.Contains(out, "nuevo: zoem/pruebas/TC-FUN-001-A.yaml") {
		t.Fatalf("ok: code=%d out=%q", code, out)
	}
}
