package zoem

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Options limita la validación: Phase añade las reglas de entrada de esa
// fase y Scope (IDs de REQ; vacío = todos) acota las reglas de fase.
type Options struct {
	Phase string
	Scope []string
}

var (
	reReqID     = regexp.MustCompile(`^REQ-(FUN|NFR|INT)-\d{3}$`)
	reTCID      = regexp.MustCompile(`^TC-(FUN|NFR|INT)-\d{3}-[A-Z]{1,2}$`)
	reBugID     = regexp.MustCompile(`^BUG-\d{3}$`)
	reStoryID   = regexp.MustCompile(`^HU-\d{3}$`)
	reVersion   = regexp.MustCompile(`^(\d+)\.\d+$`)
	reGherkin   = []*regexp.Regexp{regexp.MustCompile(`\bdad[oa]s?\b`), regexp.MustCompile(`\bcuando\b`), regexp.MustCompile(`\bentonces\b`)}
	vagueTerms  = []string{"rápido", "rápida", "amigable", "robusto", "robusta", "eficiente", "fácil", "intuitivo", "intuitiva", "y/o", "etc.", "entre otros"}
	stripAccent = strings.NewReplacer("á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u")
)

// normalize pasa a minúsculas y quita tildes, para comparar "Deberá" con "debera".
func normalize(s string) string { return stripAccent.Replace(strings.ToLower(s)) }

// Validate aplica las reglas de integridad (siempre), los avisos y, si
// opt.Phase no está vacío, las reglas de esa fase. Devuelve primero los
// errores de carga y después los hallazgos ordenados por ID.
func Validate(p *Project, opt Options) []Finding {
	v := &validator{p: p, reqs: map[string]*Requirement{}, stories: map[string]*Story{}, tcs: map[string]*TestCase{}, tcsByReq: map[string][]*TestCase{}}
	for i := range p.Reqs {
		r := &p.Reqs[i]
		if v.reqs[r.ID] != nil {
			v.add(Error, r.ID, "ID duplicado")
		}
		v.reqs[r.ID] = r
	}
	for i := range p.Stories {
		s := &p.Stories[i]
		if v.stories[s.ID] != nil {
			v.add(Error, s.ID, "ID duplicado")
		}
		v.stories[s.ID] = s
	}
	for i := range p.Tests {
		tc := &p.Tests[i]
		if v.tcs[tc.ID] != nil {
			v.add(Error, tc.ID, "ID duplicado")
		}
		v.tcs[tc.ID] = tc
		v.tcsByReq[tc.Requirement] = append(v.tcsByReq[tc.Requirement], tc)
	}
	for i := range p.Reqs {
		v.requirement(&p.Reqs[i])
	}
	for i := range p.Tests {
		v.testCase(&p.Tests[i])
	}
	for i := range p.Stories {
		v.story(&p.Stories[i])
	}
	for i := range p.Defects {
		v.defect(&p.Defects[i])
	}
	v.results()
	v.out = append(v.out, checkLock(p)...)
	v.out = append(v.out, v.phase(opt)...)

	sort.SliceStable(v.out, func(i, j int) bool { return v.out[i].ID < v.out[j].ID })
	return append(append([]Finding{}, p.LoadErrors...), v.out...)
}

// HasErrors indica si algún hallazgo es un Error.
func HasErrors(fs []Finding) bool {
	for _, f := range fs {
		if f.Severity == Error {
			return true
		}
	}
	return false
}

// inScope indica si reqID entra en scope (vacío = todo el proyecto).
func inScope(reqID string, scope []string) bool {
	if len(scope) == 0 {
		return true
	}
	for _, s := range scope {
		if s == reqID {
			return true
		}
	}
	return false
}

type validator struct {
	p        *Project
	reqs     map[string]*Requirement
	tcs      map[string]*TestCase
	stories  map[string]*Story
	tcsByReq map[string][]*TestCase
	out      []Finding
}

func (v *validator) add(sev Severity, id, format string, args ...any) {
	v.out = append(v.out, Finding{sev, id, fmt.Sprintf(format, args...)})
}

func (v *validator) required(id string, fields map[string]string, order ...string) {
	for _, k := range order {
		if strings.TrimSpace(fields[k]) == "" {
			v.add(Error, id, "falta %s", k)
		}
	}
}

func (v *validator) catalog(id, key, catalog, value string) {
	if value == "" {
		return
	}
	for _, allowed := range v.p.Catalogs[catalog] {
		if value == allowed {
			return
		}
	}
	v.add(Error, id, "valor fuera de catálogo en %s: %s (permitidos: %s)", key, value, strings.Join(v.p.Catalogs[catalog], ", "))
}

func (v *validator) fileName(id, file string) {
	if strings.TrimSuffix(filepath.Base(file), filepath.Ext(file)) != id {
		v.add(Error, id, "el ID no coincide con el nombre del archivo %s", file)
	}
}

func (v *validator) requirement(r *Requirement) {
	f := map[string]string{"id": r.ID, "tipo": r.Type, "titulo": r.Title, "estado": r.Status,
		"prioridad": r.Priority, "verificacion": r.Verification}
	v.required(r.ID, f, "id", "tipo", "titulo", "estado")
	if !reReqID.MatchString(r.ID) {
		v.add(Error, r.ID, "ID con formato inválido (esperado REQ-FUN|NFR|INT-NNN)")
	} else if prefix, ok := TypePrefix[r.Type]; ok && prefix != strings.Split(r.ID, "-")[1] {
		v.add(Error, r.ID, "el prefijo del ID no corresponde al tipo %s", r.Type)
	}
	v.fileName(r.ID, r.File)
	v.catalog(r.ID, "tipo", "tipo_req", r.Type)
	v.catalog(r.ID, "estado", "estado_req", r.Status)
	v.catalog(r.ID, "prioridad", "prioridad_req", r.Priority)
	v.catalog(r.ID, "riesgo", "riesgo", r.Risk)
	v.catalog(r.ID, "estabilidad", "estabilidad", r.Stability)
	v.catalog(r.ID, "verificacion", "verificacion", r.Verification)

	if m := reVersion.FindStringSubmatch(r.Version); m == nil {
		v.add(Error, r.ID, "versión con formato inválido: %q (esperado N.N)", r.Version)
	} else {
		major, _ := strconv.Atoi(m[1])
		switch {
		case r.Status == "Borrador" && major != 0:
			v.add(Error, r.ID, "borrador con versión oficial: use 0.x")
		case (r.Status == "Aprobado" || r.Status == "Implementado" || r.Status == "Verificado") && major < 1:
			v.add(Error, r.ID, "aprobado sin versión oficial: debe ser 1.0 o superior")
		}
	}

	statement := normalize(r.Statement)
	if r.Status != "Borrador" {
		v.required(r.ID, f, "prioridad", "verificacion")
		if !strings.Contains(statement, "debera") {
			v.add(Error, r.ID, "la declaración no contiene 'deberá'")
		}
	}

	if strings.Count(statement, "debera") > 1 {
		v.add(Warning, r.ID, "posible requisito no singular (más de un 'deberá')")
	}
	v.vague(r.ID, r.Statement)
	tcs := v.tcsByReq[r.ID]
	automated := false
	for _, tc := range tcs {
		automated = automated || tc.Automated
	}
	if r.Verification != "" && r.Verification != "Prueba" && automated {
		v.add(Warning, r.ID, "verificación '%s' pero tiene casos automatizados", r.Verification)
	}
	if r.Verification == "Prueba" && r.Status != "Borrador" && len(tcs) == 0 {
		v.add(Warning, r.ID, "verificación 'Prueba' sin casos")
	}
	if r.Status == "Verificado" {
		for _, tc := range tcs {
			if v.p.Results[tc.ID].Status != "Aprobado / Pass" {
				v.add(Error, r.ID, "declarado Verificado pero %s no está en Pass", tc.ID)
			}
		}
	}
}

func (v *validator) testCase(tc *TestCase) {
	f := map[string]string{"id": tc.ID, "requisito": tc.Requirement, "titulo": tc.Title}
	v.required(tc.ID, f, "id", "requisito", "titulo")
	if !reTCID.MatchString(tc.ID) {
		v.add(Error, tc.ID, "ID con formato inválido (esperado TC-FUN-NNN-A)")
	} else if want := "TC-" + strings.TrimPrefix(tc.Requirement, "REQ-") + "-"; !strings.HasPrefix(tc.ID, want) {
		v.add(Error, tc.ID, "el ID no corresponde al requisito %s", tc.Requirement)
	}
	v.fileName(tc.ID, tc.File)
	if tc.Requirement != "" && v.reqs[tc.Requirement] == nil {
		v.add(Error, tc.ID, "apunta a un requisito inexistente: %s", tc.Requirement)
	}
	if tc.Scenario != "" && tc.Story == "" {
		v.add(Error, tc.ID, "escenario sin historia")
	}
	if s := v.stories[tc.Story]; tc.Story != "" && s == nil {
		v.add(Error, tc.ID, "apunta a una historia inexistente: %s", tc.Story)
	} else if s != nil {
		if !contains(s.Requirements, tc.Requirement) {
			v.add(Error, tc.ID, "%s no cubre %s", s.ID, tc.Requirement)
		}
		if tc.Scenario != "" && !containsNormalized(scenarioNames(s.Scenarios), tc.Scenario) {
			v.add(Error, tc.ID, "escenario inexistente en %s: %s", s.ID, tc.Scenario)
		}
	}
	v.catalog(tc.ID, "nivel", "nivel", tc.Level)
	v.catalog(tc.ID, "tipo", "tipo_tc", tc.Type)
	v.catalog(tc.ID, "prioridad", "prioridad_tc", tc.Priority)
	if tc.Automated {
		if tc.TestFile == "" {
			v.add(Error, tc.ID, "automatizada sin archivo")
		} else if _, err := os.Stat(filepath.Join(v.p.Root, tc.TestFile)); err != nil {
			v.add(Error, tc.ID, "el archivo no existe: %s", tc.TestFile)
		}
		if _, ok := v.p.Results[tc.ID]; !ok {
			v.add(Warning, tc.ID, "sin resultado")
		}
	}
}

func (v *validator) defect(d *Defect) {
	f := map[string]string{"id": d.ID, "caso": d.Case, "resumen": d.Summary, "estado": d.Status}
	v.required(d.ID, f, "id", "caso", "resumen", "estado")
	if !reBugID.MatchString(d.ID) {
		v.add(Error, d.ID, "ID con formato inválido (esperado BUG-NNN)")
	}
	v.fileName(d.ID, d.File)
	if d.Case != "" && v.tcs[d.Case] == nil {
		v.add(Error, d.ID, "apunta a un caso inexistente: %s", d.Case)
	}
	v.catalog(d.ID, "severidad", "severidad", d.Severity)
	v.catalog(d.ID, "prioridad", "prioridad_bug", d.Priority)
	v.catalog(d.ID, "estado", "estado_bug", d.Status)
}

func (v *validator) results() {
	for id, res := range v.p.Results {
		tc := v.tcs[id]
		if tc == nil {
			v.add(Warning, id, "resultado de un caso inexistente")
			continue
		}
		v.catalog(id, "estado", "estado_ejecucion", res.Status)
		if tc.Automated && res.Status == "Aprobado / Pass" && !strings.HasPrefix(res.Source, "junit:") {
			v.add(Error, id, "Pass sin fuente junit (los resultados automatizados solo los escribe `zoem resultados`)")
		}
	}
}

// Fases del ciclo con reglas de entrada propias (validar --fase).
const (
	PhaseTests  = "pruebas"
	PhaseBuild  = "construir"
	PhaseReview = "revisar"
)

// phase aplica las reglas de entrada de opt.Phase a los REQ de opt.Scope.
func (v *validator) phase(opt Options) []Finding {
	if opt.Phase == "" {
		return nil
	}
	var out []Finding
	add := func(id, format string, args ...any) {
		out = append(out, Finding{Error, id, fmt.Sprintf(format, args...)})
	}
	lock := map[string]string{}
	if opt.Phase == PhaseBuild {
		lock, _ = readLock(v.p.Root) // un lock ilegible ya lo reporta checkLock
	}
	for i := range v.p.Stories {
		s := &v.p.Stories[i]
		if !storyInScope(s, opt.Scope) {
			continue
		}
		switch opt.Phase {
		case PhaseTests:
			if s.Status == "Borrador" || s.Status == "En revisión" {
				add(s.ID, "fase pruebas: %s no está aprobada", s.ID)
			}
		case PhaseBuild:
			for _, name := range scenarioNames(s.Scenarios) {
				covered := false
				for _, tc := range v.p.Tests {
					covered = covered || (tc.Story == s.ID && normalize(tc.Scenario) == normalize(name))
				}
				if !covered {
					add(s.ID, "INVEST-Testeable: el escenario '%s' de %s no tiene caso de prueba", name, s.ID)
				}
			}
		}
	}
	for i := range v.p.Reqs {
		r := &v.p.Reqs[i]
		if !inScope(r.ID, opt.Scope) {
			continue
		}
		tcs := v.tcsByReq[r.ID]
		switch opt.Phase {
		case PhaseTests:
			if r.Status == "Borrador" || r.Status == "En revisión" {
				add(r.ID, "fase pruebas: %s no está aprobado", r.ID)
			}
		case PhaseBuild:
			if len(tcs) == 0 {
				add(r.ID, "sin casos de prueba")
			}
			for _, tc := range tcs {
				if tc.Level == "" || tc.Type == "" || tc.Priority == "" || tc.Expected == "" {
					add(tc.ID, "caso incompleto: faltan nivel, tipo, prioridad o esperado")
				}
				_, yamlFrozen := lock[tc.File]
				_, fileFrozen := lock[tc.TestFile]
				if !yamlFrozen || (tc.Automated && !fileFrozen) {
					add(tc.ID, "%s no está congelado", tc.ID)
				}
			}
		case PhaseReview:
			for _, tc := range tcs {
				res := v.p.Results[tc.ID].Status
				if tc.Automated && res != "Aprobado / Pass" {
					add(tc.ID, "%s no está en Pass", tc.ID)
				}
				if res == "Fallido / Fail" && !v.hasDefect(tc.ID) {
					add(tc.ID, "%s en Fail sin defecto", tc.ID)
				}
				for _, d := range v.p.Defects {
					if d.Case == tc.ID && (d.Severity == "Crítica" || d.Severity == "Alta") && d.Status != "Cerrado" {
						add(d.ID, "defecto abierto %s (%s)", d.ID, d.Severity)
					}
				}
			}
		}
	}
	return out
}

func (v *validator) hasDefect(tcID string) bool {
	for _, d := range v.p.Defects {
		if d.Case == tcID {
			return true
		}
	}
	return false
}

var reScenario = regexp.MustCompile(`(?im)^\s*escenario:\s*(.+?)\s*$`)

// scenarioNames devuelve los nombres de las líneas "Escenario: <nombre>".
func scenarioNames(s string) []string {
	var names []string
	for _, m := range reScenario.FindAllStringSubmatch(s, -1) {
		names = append(names, m[1])
	}
	return names
}

// scenarioBodies parte el texto Gherkin en bloques, uno por escenario.
func scenarioBodies(s string) map[string]string {
	out := map[string]string{}
	locs := reScenario.FindAllStringSubmatchIndex(s, -1)
	for i, l := range locs {
		end := len(s)
		if i+1 < len(locs) {
			end = locs[i+1][0]
		}
		out[s[l[2]:l[3]]] = s[l[1]:end]
	}
	return out
}

func (v *validator) story(s *Story) {
	f := map[string]string{"id": s.ID, "titulo": s.Title, "estado": s.Status, "como": s.As, "quiero": s.Want, "para": s.SoThat}
	v.required(s.ID, f, "id", "titulo", "estado")
	if !reStoryID.MatchString(s.ID) {
		v.add(Error, s.ID, "ID con formato inválido (esperado HU-NNN)")
	}
	v.fileName(s.ID, s.File)
	v.catalog(s.ID, "estado", "estado_hu", s.Status)
	v.catalog(s.ID, "prioridad", "prioridad_req", s.Priority)
	for _, r := range s.Requirements {
		if v.reqs[r] == nil {
			v.add(Error, s.ID, "apunta a un requisito inexistente: %s", r)
		}
	}
	for _, d := range s.DependsOn {
		if v.stories[d] == nil {
			v.add(Error, s.ID, "apunta a una historia inexistente: %s", d)
		}
	}
	if len(s.DependsOn) > 0 {
		v.add(Warning, s.ID, "INVEST-Independiente: depende de %s", strings.Join(s.DependsOn, ", "))
	}
	max := v.p.Config.Stories.MaxEstimate
	if max == 0 {
		max = 8
	}
	if s.Estimate > max {
		v.add(Warning, s.ID, "INVEST-Small: estimación %g > %g; dividir la historia", s.Estimate, max)
	}
	v.vague(s.ID, s.Want+"\n"+s.SoThat+"\n"+s.Scenarios)
	if s.Status == "Borrador" {
		return
	}
	for _, k := range []string{"como", "quiero", "para"} {
		if strings.TrimSpace(f[k]) == "" {
			v.add(Error, s.ID, "Connextra: falta %s", k)
		}
	}
	if len(s.Requirements) == 0 {
		v.add(Error, s.ID, "la historia no referencia requisitos")
	}
	if s.Estimate <= 0 {
		v.add(Error, s.ID, "INVEST-Estimable: falta estimación")
	}
	bodies := scenarioBodies(s.Scenarios)
	if len(bodies) == 0 {
		v.add(Error, s.ID, "INVEST-Testeable: sin escenarios (use 'Escenario: <nombre>')")
	}
	for _, name := range scenarioNames(s.Scenarios) {
		text := normalize(bodies[name])
		for _, re := range reGherkin {
			if !re.MatchString(text) {
				v.add(Error, s.ID, "escenario '%s' sin Dado/Cuando/Entonces", name)
				break
			}
		}
	}
}

// vague avisa de los términos ambiguos de text, sin distinguir tildes.
func (v *validator) vague(id, text string) {
	t := normalize(text)
	for i, re := range vagueRes {
		if re.MatchString(t) {
			v.add(Warning, id, "término vago: %s", vagueTerms[i])
		}
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func containsNormalized(list []string, s string) bool {
	for _, x := range list {
		if normalize(x) == normalize(s) {
			return true
		}
	}
	return false
}

// storyInScope indica si la historia toca algún requisito del alcance.
func storyInScope(s *Story, scope []string) bool {
	for _, r := range s.Requirements {
		if inScope(r, scope) {
			return true
		}
	}
	return len(scope) == 0
}

// vagueRes busca cada término vago como palabra completa y sin tildes, para
// que "facilitar" no cuente como "fácil" ni "deficiente" como "eficiente".
var vagueRes = func() []*regexp.Regexp {
	res := make([]*regexp.Regexp, len(vagueTerms))
	for i, term := range vagueTerms {
		n := normalize(term)
		expr := `\b` + regexp.QuoteMeta(n)
		if last := n[len(n)-1]; last >= 'a' && last <= 'z' {
			expr += `\b`
		}
		res[i] = regexp.MustCompile(expr)
	}
	return res
}()
