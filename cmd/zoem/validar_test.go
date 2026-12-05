package main

import (
	"fmt"
	"strings"
	"testing"
)

const okReq = `id: REQ-FUN-001
tipo: Funcional
titulo: Login
version: "1.0"
estado: Aprobado
declaracion: El Sistema deberá autenticar.
prioridad: Must Have
verificacion: Inspección
criterios: DADO x CUANDO y ENTONCES z
`

func tcYAML(id, req string) string {
	return fmt.Sprintf("id: %s\nrequisito: %s\ntitulo: t\nnivel: Sistema\ntipo: Funcional\nprioridad: Alta\nesperado: ok\n", id, req)
}

func TestValidarExitCodes(t *testing.T) {
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.yaml": okReq})
	if code, out, _ := runCmd("validar"); code != 0 || !strings.Contains(out, "resultado: 0 errores, 0 avisos") {
		t.Fatalf("clean: code=%d out=%q", code, out)
	}

	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.yaml": okReq, "zoem/pruebas/TC-FUN-002-A.yaml": tcYAML("TC-FUN-002-A", "REQ-FUN-002")})
	code, out, _ := runCmd("validar")
	if code != 1 || !strings.Contains(out, "error: TC-FUN-002-A: apunta a un requisito inexistente: REQ-FUN-002") {
		t.Fatalf("broken: code=%d out=%q", code, out)
	}

	if code, _, errs := runCmd("validar", "--req", "REQ-NOPE-1"); code != 2 || !strings.Contains(errs, "REQ-NOPE-1") {
		t.Fatalf("bad --req: code=%d err=%q", code, errs)
	}
}

func TestValidarFaseFlags(t *testing.T) {
	mkProject(t, map[string]string{"zoem/requisitos/REQ-FUN-001.yaml": okReq, "zoem/requisitos/REQ-FUN-002.yaml": strings.ReplaceAll(okReq, "REQ-FUN-001", "REQ-FUN-002")})
	if code, _, errs := runCmd("validar", "--fase", "volar"); code != 2 || !strings.Contains(errs, "fase desconocida") {
		t.Fatalf("code=%d err=%q", code, errs)
	}
	if code, out, errs := runCmd("validar", "--fase", "pruebas", "--req", "REQ-FUN-001,REQ-FUN-002"); code != 0 {
		t.Fatalf("code=%d out=%q err=%q", code, out, errs)
	}
}
