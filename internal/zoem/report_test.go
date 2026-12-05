package zoem

import (
	"strings"
	"testing"
)

func reportProject(t *testing.T) *Project {
	t.Helper()
	return project(t, map[string]string{
		reqPath:           validReq("REQ-FUN-001", "Aprobado"),
		storyPath:         validStory("HU-001", "Aprobada", "REQ-FUN-001"),
		tcPath:            withStory(validTC("TC-FUN-001-A", "REQ-FUN-001", true, "tests/a_test.go"), "HU-001", "Login válido"),
		"tests/a_test.go": "x",
		ResultsFile:       "TC-FUN-001-A:\n  estado: Aprobado / Pass\n  fuente: junit:x\n",
	})
}

func TestBuildReportHeaders(t *testing.T) {
	for name, n := range map[string]int{"req": len(ReqHeaders), "story": len(StoryHeaders), "case": len(CaseHeaders), "defect": len(DefectHeaders), "trace": len(TraceHeaders)} {
		want := map[string]int{"req": 20, "story": 12, "case": 18, "defect": 8, "trace": 9}[name]
		if n != want {
			t.Errorf("%s headers = %d want %d", name, n, want)
		}
	}
}

func TestBuildReportDerivesCriteriaAndTrace(t *testing.T) {
	r := BuildReport(reportProject(t), fixedNow)
	if len(r.Reqs) != 1 || !strings.Contains(r.Reqs[0][17], "Escenario: Login válido") {
		t.Fatalf("criteria: %q", r.Reqs[0])
	}
	if !strings.Contains(r.Reqs[0][15], "Historias: HU-001") || !strings.Contains(r.Reqs[0][15], "Casos de Prueba: TC-FUN-001-A") {
		t.Fatalf("trace col: %q", r.Reqs[0][15])
	}
	tr := r.Trace[0]
	if tr[4] != "HU-001" || tr[5] != "TC-FUN-001-A" || tr[6] != "1" || tr[7] != "0" || tr[8] != "Sí" {
		t.Fatalf("trace: %q", tr)
	}
	c := r.Cases[0]
	if c[13] != "Aprobado / Pass" || c[17] != "HU-001: Login válido" || len(c) != 18 {
		t.Fatalf("case: %q", c)
	}
	if r.Stories[0][11] != "TC-FUN-001-A" {
		t.Fatalf("story: %q", r.Stories[0])
	}
}

func TestBuildReportEmptyProject(t *testing.T) {
	r := BuildReport(project(t, nil), fixedNow)
	if len(r.Reqs)+len(r.Stories)+len(r.Cases)+len(r.Defects)+len(r.Trace) != 0 || r.Project == "" {
		t.Fatalf("%+v", r)
	}
}

func TestMarkdownReportEscapes(t *testing.T) {
	row := make([]string, len(DefectHeaders))
	row[0], row[2], row[3] = "BUG-001", "a|b", "l1\nl2"
	var b strings.Builder
	if err := WriteMarkdownReport(&b, Report{Project: "x", Generated: fixedNow, Defects: [][]string{row}}); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, `a\|b`) || !strings.Contains(out, "l1<br>l2") || !strings.Contains(out, "## Trazabilidad") {
		t.Fatal(out)
	}
}
