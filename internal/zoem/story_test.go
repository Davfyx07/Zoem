package zoem

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

const storyPath = "zoem/historias/HU-001.md"

// validStory devuelve una historia completa y válida.
func validStory(id, status string, reqs ...string) string {
	return fmt.Sprintf(`---
id: %s
titulo: Historia %s
como: usuario registrado
quiero: iniciar sesión con correo y OTP
para: acceder a mis pedidos sin que otro entre
requisitos: [%s]
estimacion: 3
prioridad: Must Have
estado: %s
escenarios: |
  Escenario: Login válido
    DADO que tengo una cuenta activa
    CUANDO envío correo y OTP vigentes
    ENTONCES veo el panel en menos de 2 s
    Y se registra el acceso
    PERO no se guarda la contraseña
---
`, id, id, strings.Join(reqs, ", "), status)
}

func withStory(tc, hu, scenario string) string {
	return edit(tc, "automatizada:", "historia: "+hu+"\nescenario: "+scenario+"\nautomatizada:")
}

func TestStoryRules(t *testing.T) {
	req := validReq("REQ-FUN-001", "Aprobado")
	hu := validStory("HU-001", "Aprobada", "REQ-FUN-001")
	tc := validTC("TC-FUN-001-A", "REQ-FUN-001", false, "")
	cases := []struct {
		name  string
		files map[string]string
		sev   Severity
		id    string
		frag  string
	}{
		{"falta titulo", map[string]string{reqPath: req, storyPath: edit(hu, "titulo: Historia HU-001\n", "")}, Error, "HU-001", "falta titulo"},
		{"id inválido", map[string]string{reqPath: req, "zoem/historias/HU-1.md": edit(hu, "id: HU-001", "id: HU-1")}, Error, "HU-1", "ID con formato inválido"},
		{"req inexistente", map[string]string{storyPath: validStory("HU-001", "Aprobada", "REQ-FUN-009")}, Error, "HU-001", "apunta a un requisito inexistente: REQ-FUN-009"},
		{"depende inexistente", map[string]string{reqPath: req, storyPath: edit(hu, "estado:", "depende_de: [HU-009]\nestado:")}, Error, "HU-001", "apunta a una historia inexistente: HU-009"},
		{"catálogo estado", map[string]string{reqPath: req, storyPath: edit(hu, "estado: Aprobada", "estado: Aprobado")}, Error, "HU-001", "valor fuera de catálogo en estado: Aprobado"},
		{"connextra", map[string]string{reqPath: req, storyPath: edit(hu, "como: usuario registrado\n", "")}, Error, "HU-001", "Connextra: falta como"},
		{"sin requisitos", map[string]string{storyPath: validStory("HU-001", "Aprobada")}, Error, "HU-001", "la historia no referencia requisitos"},
		{"estimable", map[string]string{reqPath: req, storyPath: edit(hu, "estimacion: 3", "estimacion: 0")}, Error, "HU-001", "INVEST-Estimable: falta estimación"},
		{"testeable", map[string]string{reqPath: req, storyPath: edit(hu, "Escenario: Login válido", "Login válido")}, Error, "HU-001", "INVEST-Testeable: sin escenarios"},
		{"gherkin", map[string]string{reqPath: req, storyPath: edit(hu, "ENTONCES veo", "Luego veo")}, Error, "HU-001", "escenario 'Login válido' sin Dado/Cuando/Entonces"},
		{"small", map[string]string{reqPath: req, storyPath: edit(hu, "estimacion: 3", "estimacion: 13")}, Warning, "HU-001", "INVEST-Small: estimación 13 > 8"},
		{"independiente", map[string]string{reqPath: req, storyPath: edit(hu, "estado:", "depende_de: [HU-002]\nestado:"), "zoem/historias/HU-002.md": validStory("HU-002", "Borrador", "REQ-FUN-001")}, Warning, "HU-001", "INVEST-Independiente: depende de HU-002"},
		{"vago en quiero", map[string]string{reqPath: req, storyPath: edit(hu, "quiero: iniciar sesión", "quiero: un login fácil para iniciar sesión")}, Warning, "HU-001", "término vago: fácil"},
		{"tc historia inexistente", map[string]string{reqPath: req, tcPath: withStory(tc, "HU-009", "Login válido")}, Error, "TC-FUN-001-A", "apunta a una historia inexistente: HU-009"},
		{"tc escenario sin historia", map[string]string{reqPath: req, tcPath: edit(tc, "automatizada:", "escenario: Login válido\nautomatizada:")}, Error, "TC-FUN-001-A", "escenario sin historia"},
		{"tc escenario inexistente", map[string]string{reqPath: req, storyPath: hu, tcPath: withStory(tc, "HU-001", "Otro")}, Error, "TC-FUN-001-A", "escenario inexistente en HU-001: Otro"},
		{"hu no cubre req", map[string]string{reqPath: req, "zoem/requisitos/REQ-FUN-002.md": validReq("REQ-FUN-002", "Aprobado"), storyPath: validStory("HU-001", "Aprobada", "REQ-FUN-002"), tcPath: withStory(tc, "HU-001", "Login válido")}, Error, "TC-FUN-001-A", "HU-001 no cubre REQ-FUN-001"},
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

func TestStoryCleanAndDraft(t *testing.T) {
	p := project(t, map[string]string{
		reqPath:                    validReq("REQ-FUN-001", "Aprobado"),
		storyPath:                  validStory("HU-001", "Aprobada", "REQ-FUN-001"),
		tcPath:                     withStory(validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""), "HU-001", "Login válido"),
		"zoem/historias/HU-002.md": "id: HU-002\ntitulo: borrador\nestado: Borrador\n",
	})
	if fs := Validate(p, Options{}); len(fs) != 0 {
		t.Fatalf("%+v", fs)
	}
}

func TestScenarioNames(t *testing.T) {
	got := scenarioNames("Escenario: Login válido\n  DADO x\nescenario:  Otro \n")
	if !reflect.DeepEqual(got, []string{"Login válido", "Otro"}) {
		t.Fatalf("%q", got)
	}
}

func TestTCScenarioMatchIgnoresCase(t *testing.T) {
	p := project(t, map[string]string{
		reqPath:   validReq("REQ-FUN-001", "Aprobado"),
		storyPath: validStory("HU-001", "Aprobada", "REQ-FUN-001"),
		tcPath:    withStory(validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""), "HU-001", "login VÁLIDO"),
	})
	if HasErrors(Validate(p, Options{})) {
		t.Fatalf("%+v", Validate(p, Options{}))
	}
}

func TestVagueTermIgnoresAccents(t *testing.T) {
	p := project(t, map[string]string{reqPath: edit(validReq("REQ-FUN-001", "Aprobado"), "guardarlo.", "guardarlo rapido.")})
	if !has(Validate(p, Options{}), Warning, "REQ-FUN-001", "término vago: rápido") {
		t.Fatalf("%+v", Validate(p, Options{}))
	}
}

func TestNewStory(t *testing.T) {
	root := t.TempDir()
	rel, err := NewStory(root, "Login")
	if err != nil || rel != "zoem/historias/HU-001.md" {
		t.Fatalf("rel=%s err=%v", rel, err)
	}
	p, _ := Load(root)
	if len(p.Stories) != 1 || p.Stories[0].Status != "Borrador" || p.Stories[0].Title != "Login" {
		t.Fatalf("%+v %+v", p.Stories, p.LoadErrors)
	}
}

func TestGherkinAcceptsDadaDadosDadas(t *testing.T) {
	for _, kw := range []string{"DADA", "Dados", "dadas"} {
		hu := edit(validStory("HU-001", "Aprobada", "REQ-FUN-001"), "DADO que tengo", kw+" que tengo")
		p := project(t, map[string]string{reqPath: validReq("REQ-FUN-001", "Aprobado"), storyPath: hu})
		if has(Validate(p, Options{}), Error, "HU-001", "sin Dado/Cuando/Entonces") {
			t.Errorf("%s rejected", kw)
		}
	}
}

func TestVagueTermsMatchWholeWords(t *testing.T) {
	for _, text := range []string{"deberá facilitar el acceso", "deberá marcar el lote deficiente"} {
		p := project(t, map[string]string{reqPath: edit(validReq("REQ-FUN-001", "Aprobado"), "deberá guardarlo.", text+".")})
		for _, f := range Validate(p, Options{}) {
			if strings.Contains(f.Msg, "término vago") {
				t.Errorf("%q: %s", text, f.Msg)
			}
		}
	}
}
