package zoem

import (
	"fmt"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func writeAndOpen(t *testing.T, r Report) *excelize.File {
	t.Helper()
	path := filepath.Join(t.TempDir(), "zoem.xlsx")
	if err := WriteXLSX(path, r, DefaultCatalogs()); err != nil {
		t.Fatal(err)
	}
	f, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestWriteXLSXSheetsAndHeaders(t *testing.T) {
	f := writeAndOpen(t, BuildReport(reportProject(t), fixedNow))
	want := []string{"Portada e Instrucciones", "Matriz ISO 29148", "Historias de Usuario", "Casos de Prueba ISO 29119", "Registro de Defectos (Bugs)", "Trazabilidad", "Dashboard"}
	if got := f.GetSheetList(); !reflect.DeepEqual(got, want) {
		t.Fatalf("%q", got)
	}
	for sheet, cells := range map[string]map[string]string{
		"Matriz ISO 29148":          {"A4": "ID Único", "A5": "REQ-FUN-001"},
		"Casos de Prueba ISO 29119": {"R4": "Historia y Escenario", "N5": "Aprobado / Pass"},
		"Trazabilidad":              {"I5": "Sí"},
	} {
		for cell, v := range cells {
			if got, _ := f.GetCellValue(sheet, cell); got != v {
				t.Errorf("%s!%s = %q want %q", sheet, cell, got, v)
			}
		}
	}
}

func TestWriteXLSXDashboardFormulas(t *testing.T) {
	f := writeAndOpen(t, BuildReport(reportProject(t), fixedNow))
	if formula, _ := f.GetCellFormula("Dashboard", "B5"); !strings.Contains(formula, "COUNTA") {
		t.Fatalf("B5 formula %q", formula)
	}
	if v, err := f.CalcCellValue("Dashboard", "B5"); err != nil || v != "1" {
		t.Fatalf("B5 = %q err=%v", v, err)
	}
	found := false
	rows, _ := f.GetRows("Dashboard")
	for r := range rows {
		cell := fmt.Sprintf("B%d", r+1)
		formula, _ := f.GetCellFormula("Dashboard", cell)
		if formula == "" {
			continue
		}
		found = found || strings.Contains(formula, "COUNTIF")
		if v, err := f.CalcCellValue("Dashboard", cell); err != nil || strings.HasPrefix(v, "#") {
			t.Errorf("%s = %q err=%v (%s)", cell, v, err, formula)
		}
	}
	if !found {
		t.Fatal("no COUNTIF formula in Dashboard")
	}
}

func TestWriteXLSXManyRows(t *testing.T) {
	r := Report{Project: "x", Generated: fixedNow}
	for i := 0; i < 120; i++ {
		row := make([]string, len(ReqHeaders))
		row[0] = fmt.Sprintf("REQ-FUN-%03d", i+1)
		r.Reqs = append(r.Reqs, row)
		r.Trace = append(r.Trace, make([]string, len(TraceHeaders)))
	}
	f := writeAndOpen(t, r)
	if formula, _ := f.GetCellFormula("Dashboard", "B5"); !strings.Contains(formula, "A5:A124") {
		t.Fatalf("formula %q", formula)
	}
}

func TestWriteXLSXEmpty(t *testing.T) {
	writeAndOpen(t, Report{Project: "vacío", Generated: fixedNow})
}
