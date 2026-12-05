package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestAcceptanceTemplateExamples usa los ejemplos de las plantillas ISO del
// autor, con los fallos conocidos sembrados (spec §9).
func TestAcceptanceTemplateExamples(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS("testdata/plantillas")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(root)

	code, out, _ := runCmd("validar")
	for _, want := range []string{
		"error: TC-FUN-002-A: apunta a un requisito inexistente: REQ-FUN-002",
		"aviso: REQ-NFR-001: verificación 'Análisis' pero tiene casos automatizados",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if code != 1 {
		t.Fatalf("code=%d", code)
	}

	if err := os.Remove("zoem/pruebas/TC-FUN-002-A.yaml"); err != nil {
		t.Fatal(err)
	}
	const noDefect = "error: TC-NFR-001-A: TC-NFR-001-A en Fail sin defecto"
	code, out, _ = runCmd("validar", "--fase", "revisar", "--req", "REQ-NFR-001")
	if code != 1 || !strings.Contains(out, noDefect) {
		t.Fatalf("code=%d out:\n%s", code, out)
	}

	if code, out, errs := runCmd("nuevo", "bug", "--caso", "TC-NFR-001-A", "--resumen", "TLS 1.2 aceptado"); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, out, errs)
	}
	bug := "zoem/defectos/BUG-001.yaml"
	data, err := os.ReadFile(bug)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bug, []byte(strings.Replace(string(data), `severidad: ""`, "severidad: Media", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	_, out, _ = runCmd("validar", "--fase", "revisar", "--req", "REQ-NFR-001")
	if strings.Contains(out, noDefect) {
		t.Fatalf("defect not recognised:\n%s", out)
	}
}
