package main

import (
	"strings"
	"testing"
)

func TestNuevoReq(t *testing.T) {
	mkProject(t, nil)
	code, out, errs := runCmd("nuevo", "req", "--tipo", "FUN", "--titulo", "Login")
	if code != 0 || !strings.Contains(out, "creado: zoem/requisitos/REQ-FUN-001.md") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errs)
	}
}

func TestNuevoBadTipo(t *testing.T) {
	mkProject(t, nil)
	code, _, errs := runCmd("nuevo", "req", "--tipo", "XYZ", "--titulo", "x")
	if code != 2 || !strings.Contains(errs, "--tipo debe ser FUN, NFR o INT") {
		t.Fatalf("code=%d err=%q", code, errs)
	}
}

func TestNuevoTcNeedsReq(t *testing.T) {
	mkProject(t, nil)
	if code, _, errs := runCmd("nuevo", "tc", "--titulo", "x"); code != 2 || !strings.Contains(errs, "--req") {
		t.Fatalf("code=%d err=%q", code, errs)
	}
}

func TestNuevoHu(t *testing.T) {
	mkProject(t, nil)
	if code, out, errs := runCmd("nuevo", "hu", "--titulo", "Login"); code != 0 || !strings.Contains(out, "creado: zoem/historias/HU-001.md") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errs)
	}
}
