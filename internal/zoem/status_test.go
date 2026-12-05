package zoem

import "testing"

func TestStatusNext(t *testing.T) {
	req := validReq("REQ-FUN-001", "Aprobado")
	auto := validTC("TC-FUN-001-A", "REQ-FUN-001", true, "tests/a_test.go")
	pass := "TC-FUN-001-A:\n  estado: Aprobado / Pass\n  fuente: junit:x\n"
	cases := []struct {
		name   string
		files  map[string]string
		freeze bool
		next   string
	}{
		{"borrador", map[string]string{reqPath: validReq("REQ-FUN-001", "Borrador")}, false, "completar y aprobar requisito"},
		{"sin casos", map[string]string{reqPath: req}, false, "escribir pruebas"},
		{"sin congelar", map[string]string{reqPath: req, tcPath: auto, "tests/a_test.go": "x"}, false, "congelar pruebas"},
		{"a construir", map[string]string{reqPath: req, tcPath: auto, "tests/a_test.go": "x"}, true, "construir"},
		{"a revisar", map[string]string{reqPath: req, tcPath: auto, "tests/a_test.go": "x", ResultsFile: pass}, true, "revisar"},
		{"terminado", map[string]string{reqPath: edit(req, "estado: Aprobado", "estado: Verificado"), tcPath: auto, "tests/a_test.go": "x", ResultsFile: pass}, true, "—"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			p := project(t, c.files)
			if c.freeze {
				mustFreeze(t, p, nil)
				p = reload(t, p)
			}
			rows := StatusRows(p, nil)
			if len(rows) != 1 || rows[0].Next != c.next {
				t.Fatalf("%+v", rows)
			}
		})
	}
}

func TestStatusContradiction(t *testing.T) {
	p := project(t, map[string]string{
		reqPath: edit(validReq("REQ-FUN-001", "Aprobado"), "estado: Aprobado", "estado: Verificado"),
		tcPath:  validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""),
	})
	rows := StatusRows(p, nil)
	if rows[0].Contradiction != "declarado Verificado con casos sin Pass" {
		t.Fatalf("%+v", rows[0])
	}
}
