package zoem

import (
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Cabeceras de cada tabla del informe, en el orden de las plantillas ISO.
var (
	ReqHeaders = []string{"ID Único", "Tipo\n(Funcional / No Funcional / Interfaz)", "Título del Requisito", "Versión y Fecha", "Estado",
		"Fuente / Stakeholder", "Necesidad de Negocio", "Declaración del Requisito", "Actores", "Precondiciones", "Postcondiciones",
		"Prioridad\n(MoSCoW)", "Riesgo", "Estabilidad", "Esfuerzo Estimado\n(Horas / Puntos)", "Trazabilidad / Dependencias",
		"Método de Verificación", "Criterios de Aceptación\n(Dado / Cuando / Entonces)", "Atributos de Calidad Asociados\n(ISO 25010)",
		"Restricciones y Observaciones"}
	StoryHeaders = []string{"ID HU", "Título", "Como (Rol)", "Quiero (Acción)", "Para (Beneficio)", "Requisitos Asociados",
		"Escenarios (Gherkin)", "Estimación (Puntos)", "Prioridad", "Estado", "Depende de", "Casos de Prueba"}
	CaseHeaders = []string{"ID Caso de Prueba", "ID Requisito Asociado", "Módulo / Funcionalidad", "Título del Caso de Prueba",
		"Objetivo de la Prueba", "Nivel de Prueba", "Tipo de Prueba", "Prioridad", "Precondiciones", "Datos de Entrada\n(Test Data)",
		"Pasos de Ejecución\n(Numerados)", "Resultado Esperado", "Resultado Obtenido", "Estado de Ejecución",
		"ID Defecto / Bug Asociado", "Responsable (Tester)\ny Fecha", "Evidencias y Observaciones", "Historia y Escenario"}
	DefectHeaders = []string{"ID Defecto", "ID Caso de Prueba Fallido", "Resumen del Error", "Pasos para Reproducir",
		"Severidad", "Prioridad", "Estado del Bug", "Responsable"}
	TraceHeaders = []string{"ID Requisito", "Título", "Prioridad", "Estado", "Historias", "Casos de Prueba", "Pass", "Fail", "Cubierto"}
)

// Report es el contenido común del Excel y del informe .md: una fila por
// artefacto, con las celdas en el orden de las cabeceras.
type Report struct {
	Project                              string
	Generated                            time.Time
	Reqs, Stories, Cases, Defects, Trace [][]string
}

// BuildReport arma el informe. Los criterios de cada requisito y toda la
// trazabilidad se calculan desde las historias y los casos.
func BuildReport(p *Project, now time.Time) Report {
	r := Report{Project: filepath.Base(p.Root), Generated: now}
	storiesOf, casesOf, defectsOf, casesOfStory := map[string][]Story{}, map[string][]TestCase{}, map[string][]string{}, map[string][]string{}
	for _, s := range p.Stories {
		for _, req := range s.Requirements {
			storiesOf[req] = append(storiesOf[req], s)
		}
	}
	for _, tc := range p.Tests {
		casesOf[tc.Requirement] = append(casesOf[tc.Requirement], tc)
		if tc.Story != "" {
			casesOfStory[tc.Story] = append(casesOfStory[tc.Story], tc.ID)
		}
	}
	for _, d := range p.Defects {
		defectsOf[d.Case] = append(defectsOf[d.Case], d.ID)
	}

	for _, q := range p.Reqs {
		var huIDs, criteria, tcIDs []string
		for _, s := range storiesOf[q.ID] {
			huIDs = append(huIDs, s.ID)
			criteria = append(criteria, strings.TrimSpace(s.Scenarios))
		}
		pass, fail := 0, 0
		for _, tc := range casesOf[q.ID] {
			tcIDs = append(tcIDs, tc.ID)
			switch p.Results[tc.ID].Status {
			case "Aprobado / Pass":
				pass++
			case "Fallido / Fail":
				fail++
			}
		}
		trace := fmt.Sprintf("Origen: %s | Depende de: %s | Historias: %s | Casos de Prueba: %s",
			join(q.Origin), join(q.DependsOn), join(huIDs), join(tcIDs))
		r.Reqs = append(r.Reqs, []string{q.ID, q.Type, q.Title, "v" + q.Version + " - " + q.Date, q.Status, q.Source, q.Need,
			q.Statement, join(q.Actors), q.Preconditions, q.Postconditions, q.Priority, q.Risk, q.Stability, num(q.Effort),
			trace, q.Verification, strings.Join(criteria, "\n\n"), join(q.Quality), q.Notes})
		covered := "No"
		if len(tcIDs) > 0 && pass == len(tcIDs) {
			covered = "Sí"
		}
		r.Trace = append(r.Trace, []string{q.ID, q.Title, q.Priority, q.Status, join(huIDs), join(tcIDs),
			strconv.Itoa(pass), strconv.Itoa(fail), covered})
	}
	for _, s := range p.Stories {
		r.Stories = append(r.Stories, []string{s.ID, s.Title, s.As, s.Want, s.SoThat, join(s.Requirements),
			strings.TrimSpace(s.Scenarios), num(s.Estimate), s.Priority, s.Status, join(s.DependsOn), join(casesOfStory[s.ID])})
	}
	for _, tc := range p.Tests {
		res := p.Results[tc.ID]
		status := res.Status
		if status == "" {
			status = "Pendiente"
		}
		steps := make([]string, len(tc.Steps))
		for i, s := range tc.Steps {
			steps[i] = fmt.Sprintf("%d. %s", i+1, s)
		}
		owner := strings.Trim(res.Owner+" — "+res.Date, " —")
		story := ""
		if tc.Story != "" {
			story = tc.Story + ": " + tc.Scenario
		}
		r.Cases = append(r.Cases, []string{tc.ID, tc.Requirement, tc.Module, tc.Title, tc.Objective, tc.Level, tc.Type,
			tc.Priority, tc.Preconditions, tc.Data, strings.Join(steps, "\n"), tc.Expected, res.Actual, status,
			join(defectsOf[tc.ID]), owner, res.Evidence, story})
	}
	for _, d := range p.Defects {
		r.Defects = append(r.Defects, []string{d.ID, d.Case, d.Summary, d.Steps, d.Severity, d.Priority, d.Status, d.Owner})
	}
	return r
}

func join(xs []string) string { return strings.Join(xs, ", ") }

func num(f float64) string {
	if f == 0 {
		return ""
	}
	return strconv.FormatFloat(f, 'g', -1, 64)
}

// WriteMarkdownReport escribe un informe legible con un resumen y una
// tabla por sección (la matriz de 20 columnas se resume a las clave).
func WriteMarkdownReport(w io.Writer, r Report) error {
	pass, fail, covered := 0, 0, 0
	for _, c := range r.Cases {
		switch c[13] {
		case "Aprobado / Pass":
			pass++
		case "Fallido / Fail":
			fail++
		}
	}
	for _, t := range r.Trace {
		if t[8] == "Sí" {
			covered++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Informe Zoem — %s\n\nGenerado: %s\n\n## Resumen\n\n", r.Project, r.Generated.Format("2006-01-02 15:04"))
	fmt.Fprintf(&b, "- Requisitos: %d (cubiertos por pruebas en Pass: %d)\n- Historias: %d\n- Casos de prueba: %d (Pass %d, Fail %d)\n- Defectos: %d\n",
		len(r.Reqs), covered, len(r.Stories), len(r.Cases), pass, fail, len(r.Defects))

	reqs := make([][]string, len(r.Reqs))
	for i, q := range r.Reqs {
		reqs[i] = []string{q[0], q[2], q[4], q[11], q[16], r.Trace[i][4], r.Trace[i][5]}
	}
	mdTable(&b, "Requisitos", []string{"ID", "Título", "Estado", "Prioridad", "Verificación", "Historias", "Casos"}, reqs)
	mdTable(&b, "Historias de usuario", StoryHeaders, r.Stories)
	cases := make([][]string, len(r.Cases))
	for i, c := range r.Cases {
		cases[i] = []string{c[0], c[1], c[17], c[3], c[5], c[6], c[13], c[14]}
	}
	mdTable(&b, "Casos de prueba", []string{"ID", "Requisito", "Historia y Escenario", "Título", "Nivel", "Tipo", "Estado", "Defectos"}, cases)
	mdTable(&b, "Defectos", DefectHeaders, r.Defects)
	mdTable(&b, "Trazabilidad", TraceHeaders, r.Trace)
	_, err := io.WriteString(w, b.String())
	return err
}

var mdCell = strings.NewReplacer("|", `\|`, "\r\n", "<br>", "\n", "<br>")

func mdTable(b *strings.Builder, title string, headers []string, rows [][]string) {
	fmt.Fprintf(b, "\n## %s\n\n", title)
	if len(rows) == 0 {
		b.WriteString("_Sin elementos._\n")
		return
	}
	hs := make([]string, len(headers)) // copia: las cabeceras son globales
	for i, h := range headers {
		hs[i] = mdCell.Replace(h)
	}
	fmt.Fprintf(b, "| %s |\n|%s\n", strings.Join(hs, " | "), strings.Repeat(" --- |", len(hs)))
	for _, row := range rows {
		cells := make([]string, len(row))
		for i, c := range row {
			cells[i] = mdCell.Replace(c)
		}
		fmt.Fprintf(b, "| %s |\n", strings.Join(cells, " | "))
	}
}
