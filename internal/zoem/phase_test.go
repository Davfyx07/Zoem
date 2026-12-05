package zoem

import "testing"

func TestPhaseRules(t *testing.T) {
	req := validReq("REQ-FUN-001", "Aprobado")
	manual := validTC("TC-FUN-001-A", "REQ-FUN-001", false, "")
	auto := validTC("TC-FUN-001-A", "REQ-FUN-001", true, "tests/a_test.go")
	cases := []struct {
		name   string
		phase  string
		files  map[string]string
		freeze bool
		id     string
		frag   string
	}{
		{"pruebas exige aprobado", PhaseTests, map[string]string{reqPath: edit(validReq("REQ-FUN-001", "En revisión"), `"1.0"`, `"0.2"`)}, false, "REQ-FUN-001", "fase pruebas: REQ-FUN-001 no está aprobado"},
		{"construir sin casos", PhaseBuild, map[string]string{reqPath: req}, false, "REQ-FUN-001", "sin casos de prueba"},
		{"construir caso incompleto", PhaseBuild, map[string]string{reqPath: req, tcPath: edit(manual, "esperado: ok\n", "")}, false, "TC-FUN-001-A", "caso incompleto"},
		{"construir sin congelar", PhaseBuild, map[string]string{reqPath: req, tcPath: manual}, false, "TC-FUN-001-A", "TC-FUN-001-A no está congelado"},
		{"revisar sin pass", PhaseReview, map[string]string{reqPath: req, tcPath: auto, "tests/a_test.go": "x"}, true, "TC-FUN-001-A", "TC-FUN-001-A no está en Pass"},
		{"revisar fail sin defecto", PhaseReview, map[string]string{reqPath: req, tcPath: auto, "tests/a_test.go": "x", ResultsFile: "TC-FUN-001-A:\n  estado: Fallido / Fail\n  fuente: junit:x\n"}, true, "TC-FUN-001-A", "TC-FUN-001-A en Fail sin defecto"},
		{"revisar defecto crítico abierto", PhaseReview, map[string]string{reqPath: req, tcPath: manual, "zoem/defectos/BUG-001.yaml": "id: BUG-001\ncaso: TC-FUN-001-A\nresumen: x\nestado: Abierto\nseveridad: Crítica\n"}, true, "BUG-001", "defecto abierto BUG-001 (Crítica)"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := project(t, c.files)
			if c.freeze {
				mustFreeze(t, p, nil)
				p = reload(t, p)
			}
			fs := Validate(p, Options{Phase: c.phase})
			if !has(fs, Error, c.id, c.frag) {
				t.Fatalf("missing %s %q in %+v", c.id, c.frag, fs)
			}
			if has(Validate(p, Options{}), Error, c.id, c.frag) {
				t.Fatal("phase rule must not apply without --fase")
			}
		})
	}
}

func scopedProject(t *testing.T) *Project {
	p := project(t, map[string]string{
		reqPath:                            validReq("REQ-FUN-001", "Aprobado"),
		tcPath:                             validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""),
		"zoem/requisitos/REQ-FUN-002.yaml": validReq("REQ-FUN-002", "Borrador"),
	})
	mustFreeze(t, p, []string{"REQ-FUN-001"})
	return reload(t, p)
}

func TestPhaseScopeIgnoresOtherFeatures(t *testing.T) {
	fs := Validate(scopedProject(t), Options{Phase: PhaseBuild, Scope: []string{"REQ-FUN-001"}})
	if HasErrors(fs) {
		t.Fatalf("%+v", fs)
	}
}

func TestPhaseWithoutScopeCoversAll(t *testing.T) {
	fs := Validate(scopedProject(t), Options{Phase: PhaseBuild})
	if !has(fs, Error, "REQ-FUN-002", "sin casos de prueba") {
		t.Fatalf("%+v", fs)
	}
}
