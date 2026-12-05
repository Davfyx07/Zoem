package zoem

import (
	"strings"
	"testing"
)

const (
	reqPath = "zoem/requisitos/REQ-FUN-001.yaml"
	tcPath  = "zoem/pruebas/TC-FUN-001-A.yaml"
)

func project(t *testing.T, files map[string]string) *Project {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		writeFile(t, root, rel, body)
	}
	p, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func has(fs []Finding, sev Severity, id, frag string) bool {
	for _, f := range fs {
		if f.Severity == sev && f.ID == id && strings.Contains(f.Msg, frag) {
			return true
		}
	}
	return false
}

func edit(s, old, new string) string { return strings.Replace(s, old, new, 1) }

func TestValidateRules(t *testing.T) {
	req := validReq("REQ-FUN-001", "Aprobado")
	tcAuto := validTC("TC-FUN-001-A", "REQ-FUN-001", true, "tests/a_test.go")
	cases := []struct {
		name  string
		files map[string]string
		sev   Severity
		id    string
		frag  string
	}{
		{"falta titulo", map[string]string{reqPath: edit(req, "titulo: Requisito REQ-FUN-001\n", "")}, Error, "REQ-FUN-001", "falta titulo"},
		{"id req inválido", map[string]string{"zoem/requisitos/REQ-FUN-01.yaml": edit(req, "id: REQ-FUN-001", "id: REQ-FUN-01")}, Error, "REQ-FUN-01", "ID con formato inválido"},
		{"prefijo vs tipo", map[string]string{reqPath: edit(req, "tipo: Funcional", "tipo: Interfaz")}, Error, "REQ-FUN-001", "el prefijo del ID no corresponde al tipo"},
		{"id vs archivo", map[string]string{"zoem/requisitos/REQ-FUN-002.yaml": req}, Error, "REQ-FUN-001", "el ID no coincide con el nombre del archivo"},
		{"id duplicado", map[string]string{reqPath: req, "zoem/requisitos/REQ-FUN-002.yaml": req}, Error, "REQ-FUN-001", "ID duplicado"},
		{"borrador con 1.0", map[string]string{reqPath: edit(validReq("REQ-FUN-001", "Borrador"), `"0.1"`, `"1.0"`)}, Error, "REQ-FUN-001", "borrador con versión oficial: use 0.x"},
		{"aprobado con 0.1", map[string]string{reqPath: edit(req, `"1.0"`, `"0.1"`)}, Error, "REQ-FUN-001", "aprobado sin versión oficial: debe ser 1.0 o superior"},
		{"versión inválida", map[string]string{reqPath: edit(req, `"1.0"`, `"v1"`)}, Error, "REQ-FUN-001", "versión con formato inválido"},
		{"sin deberá", map[string]string{reqPath: edit(req, "deberá", "va a")}, Error, "REQ-FUN-001", "la declaración no contiene 'deberá'"},
		{"sin gherkin", map[string]string{reqPath: edit(req, "ENTONCES", "Y")}, Error, "REQ-FUN-001", "criterios sin Dado/Cuando/Entonces"},
		{"aprobado sin prioridad", map[string]string{reqPath: edit(req, "prioridad: Must Have\n", "")}, Error, "REQ-FUN-001", "falta prioridad"},
		{"catálogo req", map[string]string{reqPath: edit(req, "Must Have", "must have")}, Error, "REQ-FUN-001", "valor fuera de catálogo en prioridad: must have"},
		{"id tc inválido", map[string]string{reqPath: req, "zoem/pruebas/TC-1.yaml": validTC("TC-1", "REQ-FUN-001", false, "")}, Error, "TC-1", "ID con formato inválido"},
		{"tc de otro req", map[string]string{reqPath: req, "zoem/pruebas/TC-FUN-002-A.yaml": validTC("TC-FUN-002-A", "REQ-FUN-001", false, "")}, Error, "TC-FUN-002-A", "el ID no corresponde al requisito REQ-FUN-001"},
		{"req inexistente", map[string]string{"zoem/pruebas/TC-FUN-002-A.yaml": validTC("TC-FUN-002-A", "REQ-FUN-002", false, "")}, Error, "TC-FUN-002-A", "apunta a un requisito inexistente: REQ-FUN-002"},
		{"auto sin archivo", map[string]string{reqPath: req, tcPath: validTC("TC-FUN-001-A", "REQ-FUN-001", true, "")}, Error, "TC-FUN-001-A", "automatizada sin archivo"},
		{"archivo inexistente", map[string]string{reqPath: req, tcPath: tcAuto}, Error, "TC-FUN-001-A", "el archivo no existe: tests/a_test.go"},
		{"catálogo tc", map[string]string{reqPath: req, tcPath: edit(validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""), "nivel: Sistema", "nivel: E2E")}, Error, "TC-FUN-001-A", "valor fuera de catálogo en nivel: E2E"},
		{"bug caso inexistente", map[string]string{"zoem/defectos/BUG-001.yaml": "id: BUG-001\ncaso: TC-FUN-009-A\nresumen: x\nestado: Abierto\n"}, Error, "BUG-001", "apunta a un caso inexistente: TC-FUN-009-A"},
		{"bug sin resumen", map[string]string{reqPath: req, tcPath: validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""), "zoem/defectos/BUG-001.yaml": "id: BUG-001\ncaso: TC-FUN-001-A\nestado: Abierto\n"}, Error, "BUG-001", "falta resumen"},
		{"catálogo bug", map[string]string{"zoem/defectos/BUG-001.yaml": "id: BUG-001\ncaso: TC-X\nresumen: x\nestado: Abierto\nseveridad: Grave\n"}, Error, "BUG-001", "valor fuera de catálogo en severidad: Grave"},
		{"catálogo resultado", map[string]string{reqPath: req, tcPath: validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""), ResultsFile: "TC-FUN-001-A:\n  estado: Pasó\n"}, Error, "TC-FUN-001-A", "valor fuera de catálogo en estado: Pasó"},
		{"verificado sin pass", map[string]string{reqPath: edit(req, "estado: Aprobado", "estado: Verificado"), tcPath: validTC("TC-FUN-001-A", "REQ-FUN-001", false, "")}, Error, "REQ-FUN-001", "declarado Verificado pero TC-FUN-001-A no está en Pass"},
		{"pass sin junit", map[string]string{reqPath: req, tcPath: tcAuto, "tests/a_test.go": "x", ResultsFile: "TC-FUN-001-A:\n  estado: Aprobado / Pass\n  fuente: excel\n"}, Error, "TC-FUN-001-A", "Pass sin fuente junit"},
		{"no singular", map[string]string{reqPath: edit(req, "deberá guardarlo.", "deberá guardarlo y deberá avisar.")}, Warning, "REQ-FUN-001", "posible requisito no singular"},
		{"verificación vs auto", map[string]string{reqPath: edit(req, "verificacion: Prueba", "verificacion: Análisis"), tcPath: tcAuto, "tests/a_test.go": "x"}, Warning, "REQ-FUN-001", "verificación 'Análisis' pero tiene casos automatizados"},
		{"prueba sin casos", map[string]string{reqPath: req}, Warning, "REQ-FUN-001", "verificación 'Prueba' sin casos"},
		{"término vago", map[string]string{reqPath: edit(req, "guardarlo.", "guardarlo de forma rápida.")}, Warning, "REQ-FUN-001", "término vago: rápida"},
		{"sin resultado", map[string]string{reqPath: req, tcPath: tcAuto, "tests/a_test.go": "x"}, Warning, "TC-FUN-001-A", "sin resultado"},
		{"resultado huérfano", map[string]string{ResultsFile: "TC-FUN-009-A:\n  estado: Pendiente\n"}, Warning, "TC-FUN-009-A", "resultado de un caso inexistente"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fs := Validate(project(t, c.files), Options{})
			if !has(fs, c.sev, c.id, c.frag) {
				t.Fatalf("missing %v %s %q in %+v", c.sev, c.id, c.frag, fs)
			}
		})
	}
}

func TestValidateCleanProject(t *testing.T) {
	p := project(t, map[string]string{reqPath: validReq("REQ-FUN-001", "Aprobado"), tcPath: validTC("TC-FUN-001-A", "REQ-FUN-001", false, "")})
	if fs := Validate(p, Options{}); len(fs) != 0 {
		t.Fatalf("%+v", fs)
	}
}

func TestValidateDeberaVariants(t *testing.T) {
	for _, v := range []string{"Deberá", "debera", "DEBERÁ"} {
		p := project(t, map[string]string{reqPath: edit(validReq("REQ-FUN-001", "Aprobado"), "deberá", v)})
		if has(Validate(p, Options{}), Error, "REQ-FUN-001", "deberá") {
			t.Errorf("%q rejected", v)
		}
	}
}

func TestValidateBorradorSkipsContentRules(t *testing.T) {
	draft := edit(validReq("REQ-FUN-001", "Borrador"), "deberá guardarlo.", "")
	p := project(t, map[string]string{reqPath: draft})
	if HasErrors(Validate(p, Options{})) {
		t.Fatalf("%+v", Validate(p, Options{}))
	}
}

func TestValidateLoadErrorsFirst(t *testing.T) {
	p := project(t, map[string]string{
		"zoem/requisitos/REQ-FUN-001.yaml": "id: [roto",
		"zoem/requisitos/REQ-FUN-002.yaml": edit(validReq("REQ-FUN-002", "Aprobado"), "titulo: Requisito REQ-FUN-002\n", ""),
	})
	fs := Validate(p, Options{})
	if len(fs) < 2 || !strings.Contains(fs[0].Msg, "no se puede leer") {
		t.Fatalf("%+v", fs)
	}
}
