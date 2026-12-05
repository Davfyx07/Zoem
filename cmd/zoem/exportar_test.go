package main

import (
	"os"
	"strings"
	"testing"
)

func TestExportarMd(t *testing.T) {
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.md": okReq})
	code, out, errs := runCmd("exportar", "--formato", "md")
	if code != 0 || !strings.Contains(out, "exportado: zoem/informe.md") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errs)
	}
	data, err := os.ReadFile("zoem/informe.md")
	if err != nil || !strings.Contains(string(data), "## Trazabilidad") || !strings.Contains(string(data), "REQ-FUN-001") {
		t.Fatalf("err=%v\n%s", err, data)
	}
}

func TestExportarBadFormat(t *testing.T) {
	mkProject(t, nil)
	if code, _, errs := runCmd("exportar", "--formato", "pdf"); code != 2 || !strings.Contains(errs, "formato") {
		t.Fatalf("code=%d err=%q", code, errs)
	}
}

func TestExportarXlsx(t *testing.T) {
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.md": okReq})
	if code, out, errs := runCmd("exportar"); code != 0 || !strings.Contains(out, "exportado: zoem/zoem.xlsx") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errs)
	}
	if _, err := os.Stat("zoem/zoem.xlsx"); err != nil {
		t.Fatal(err)
	}
}
