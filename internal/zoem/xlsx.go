package zoem

import (
	"fmt"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

const (
	sheetCover   = "Portada e Instrucciones"
	sheetReqs    = "Matriz ISO 29148"
	sheetStories = "Historias de Usuario"
	sheetCases   = "Casos de Prueba ISO 29119"
	sheetDefects = "Registro de Defectos (Bugs)"
	sheetTrace   = "Trazabilidad"
	sheetDash    = "Dashboard"

	colorReqs    = "1F3864"
	colorQA      = "0B5563"
	colorStories = "5B2C6F"
	font         = "Arial"
)

// longColumns son las cabeceras cuyo texto suele ser largo (ancho 40).
var longColumns = map[string]bool{
	"Necesidad de Negocio": true, "Declaración del Requisito": true, "Precondiciones": true, "Postcondiciones": true,
	"Trazabilidad / Dependencias": true, "Criterios de Aceptación\n(Dado / Cuando / Entonces)": true,
	"Restricciones y Observaciones": true, "Quiero (Acción)": true, "Para (Beneficio)": true, "Escenarios (Gherkin)": true,
	"Objetivo de la Prueba": true, "Pasos de Ejecución\n(Numerados)": true, "Resultado Esperado": true,
	"Resultado Obtenido": true, "Evidencias y Observaciones": true, "Resumen del Error": true, "Pasos para Reproducir": true,
}

var catalogLabels = map[string]string{
	"tipo_req": "Tipo de requisito", "estado_req": "Estado del requisito", "prioridad_req": "Prioridad (MoSCoW)",
	"riesgo": "Riesgo", "estabilidad": "Estabilidad", "verificacion": "Método de verificación",
	"estado_hu": "Estado de la historia", "nivel": "Nivel de prueba", "tipo_tc": "Tipo de prueba",
	"prioridad_tc": "Prioridad del caso", "estado_ejecucion": "Estado de ejecución", "severidad": "Severidad del defecto",
	"prioridad_bug": "Prioridad del defecto", "estado_bug": "Estado del defecto",
}

type xlsxWriter struct {
	f                                *excelize.File
	title, subtitle, cell, bold, pct int
	header                           map[string]int
}

// WriteXLSX genera el libro profesional: portada, matriz ISO 29148,
// historias, casos ISO 29119, defectos, trazabilidad y un dashboard con
// fórmulas que se recalculan al abrirlo.
func WriteXLSX(path string, r Report, catalogs map[string][]string) error {
	w := &xlsxWriter{f: excelize.NewFile(), header: map[string]int{}}
	defer w.f.Close()
	if err := w.styles(); err != nil {
		return err
	}
	if err := w.f.SetSheetName("Sheet1", sheetCover); err != nil {
		return err
	}
	w.cover(r, catalogs)
	w.table(sheetReqs, "Matriz de Requisitos — Estándar ISO/IEC/IEEE 29148", "Sintaxis: [Condición] + [Sujeto] + 'deberá' + [Acción] + [Restricción]", colorReqs, ReqHeaders, r.Reqs)
	w.table(sheetStories, "Historias de Usuario — Connextra + Gherkin + INVEST", "Como [rol] · Quiero [acción] · Para [beneficio]", colorStories, StoryHeaders, r.Stories)
	w.table(sheetCases, "Especificación y Ejecución de Casos de Prueba — ISO/IEC/IEEE 29119-3", "Trazabilidad bidireccional ISO 29148 <-> ISO 29119-3", colorQA, CaseHeaders, r.Cases)
	w.table(sheetDefects, "Registro de Defectos e Incidentes de Prueba — ISO/IEC/IEEE 29119-3", "Trazabilidad directa con casos de prueba fallidos", colorQA, DefectHeaders, r.Defects)
	w.table(sheetTrace, "Matriz de Trazabilidad — Requisito → Historia → Caso de Prueba", "Cubierto = tiene casos y todos están en Pass", colorReqs, TraceHeaders, r.Trace)
	w.statusColors(sheetCases, "N", len(r.Cases))
	if err := w.dashboard(r, catalogs); err != nil {
		return err
	}
	return w.f.SaveAs(path)
}

func (w *xlsxWriter) styles() error {
	border := []excelize.Border{{Type: "left", Color: "BFBFBF", Style: 1}, {Type: "right", Color: "BFBFBF", Style: 1},
		{Type: "top", Color: "BFBFBF", Style: 1}, {Type: "bottom", Color: "BFBFBF", Style: 1}}
	var err error
	newStyle := func(s *excelize.Style) int {
		id, e := w.f.NewStyle(s)
		if err == nil {
			err = e
		}
		return id
	}
	w.title = newStyle(&excelize.Style{Font: &excelize.Font{Family: font, Bold: true, Size: 14, Color: colorReqs}})
	w.subtitle = newStyle(&excelize.Style{Font: &excelize.Font{Family: font, Italic: true, Size: 10, Color: "595959"}})
	w.cell = newStyle(&excelize.Style{Font: &excelize.Font{Family: font, Size: 10}, Border: border,
		Alignment: &excelize.Alignment{WrapText: true, Vertical: "top"}})
	w.bold = newStyle(&excelize.Style{Font: &excelize.Font{Family: font, Bold: true, Size: 10}, Border: border})
	w.pct = newStyle(&excelize.Style{Font: &excelize.Font{Family: font, Size: 10}, Border: border, NumFmt: 10})
	for _, c := range []string{colorReqs, colorQA, colorStories} {
		w.header[c] = newStyle(&excelize.Style{Font: &excelize.Font{Family: font, Bold: true, Color: "FFFFFF", Size: 10},
			Fill: excelize.Fill{Type: "pattern", Color: []string{c}, Pattern: 1}, Border: border,
			Alignment: &excelize.Alignment{WrapText: true, Vertical: "center", Horizontal: "center"}})
	}
	return err
}

func (w *xlsxWriter) set(sheet, cell string, v any, style int) {
	w.f.SetCellValue(sheet, cell, v)
	w.f.SetCellStyle(sheet, cell, cell, style)
}

func (w *xlsxWriter) cover(r Report, catalogs map[string][]string) {
	s := sheetCover
	w.set(s, "A1", "Especificación de Requisitos y Pruebas — ISO/IEC/IEEE 29148 y 29119-3", w.title)
	w.set(s, "A2", "Generado por Zoem desde zoem/*.md — edite los .md, no este libro", w.subtitle)
	rows := [][2]string{
		{"Proyecto", r.Project},
		{"Fecha de generación", r.Generated.Format("2006-01-02 15:04")},
		{"Estándares", "ISO/IEC/IEEE 29148:2018 · ISO/IEC/IEEE 29119-3:2021 · ISO/IEC 25010"},
		{"Regla: deberá", "Todo requisito obligatorio usa 'deberá'; 'debería' es recomendación y 'podrá' es opcional."},
		{"Regla: verificable", "Sin términos subjetivos (rápido, amigable, robusto…); usar métricas medibles."},
		{"Regla: singular", "Un requisito por fila; nada de 'y/o', 'etc.' ni 'entre otros'."},
		{"Regla: trazable", "Visión (NN) → Requisito → Historia → Caso de prueba → Código."},
		{"Regla: historias", "Connextra (Como/Quiero/Para), escenarios Gherkin (Dado/Cuando/Entonces/Y/Pero) e INVEST."},
	}
	row := 4
	for _, kv := range rows {
		w.set(s, fmt.Sprintf("A%d", row), kv[0], w.bold)
		w.set(s, fmt.Sprintf("B%d", row), kv[1], w.cell)
		row++
	}
	row++
	w.set(s, fmt.Sprintf("A%d", row), "Atributo", w.header[colorReqs])
	w.set(s, fmt.Sprintf("B%d", row), "Valores permitidos", w.header[colorReqs])
	keys := make([]string, 0, len(catalogs))
	for k := range catalogs {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		row++
		label := catalogLabels[k]
		if label == "" {
			label = k
		}
		w.set(s, fmt.Sprintf("A%d", row), label, w.bold)
		w.set(s, fmt.Sprintf("B%d", row), strings.Join(catalogs[k], " · "), w.cell)
	}
	w.f.SetColWidth(s, "A", "A", 26)
	w.f.SetColWidth(s, "B", "B", 100)
}

// table escribe título (fila 1), subtítulo (2), cabeceras (4) y datos (5+),
// con paneles inmovilizados y autofiltro.
func (w *xlsxWriter) table(sheet, title, subtitle, color string, headers []string, rows [][]string) {
	w.f.NewSheet(sheet)
	w.set(sheet, "A1", title, w.title)
	w.set(sheet, "A2", subtitle, w.subtitle)
	for i, h := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		w.set(sheet, col+"4", h, w.header[color])
		width := 18.0
		switch {
		case i == 0:
			width = 16
		case longColumns[h]:
			width = 40
		}
		w.f.SetColWidth(sheet, col, col, width)
	}
	for r, row := range rows {
		for c, v := range row {
			col, _ := excelize.ColumnNumberToName(c + 1)
			w.set(sheet, fmt.Sprintf("%s%d", col, r+5), v, w.cell)
		}
	}
	w.f.SetRowHeight(sheet, 4, 42)
	last, _ := excelize.ColumnNumberToName(len(headers))
	w.f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 4, TopLeftCell: "A5", ActivePane: "bottomLeft"})
	w.f.AutoFilter(sheet, fmt.Sprintf("A4:%s%d", last, max(len(rows)+4, 5)), nil)
}

// statusColors colorea el estado de ejecución: verde Pass, rojo Fail, amarillo Bloqueado.
func (w *xlsxWriter) statusColors(sheet, col string, n int) {
	var opts []excelize.ConditionalFormatOptions
	for _, c := range [][2]string{{"Aprobado / Pass", "C6EFCE"}, {"Fallido / Fail", "FFC7CE"}, {"Bloqueado", "FFEB9C"}} {
		id, err := w.f.NewConditionalStyle(&excelize.Style{Fill: excelize.Fill{Type: "pattern", Color: []string{c[1]}, Pattern: 1}})
		if err != nil {
			continue
		}
		opts = append(opts, excelize.ConditionalFormatOptions{Type: "cell", Criteria: "==", Format: &id, Value: `"` + c[0] + `"`})
	}
	w.f.SetConditionalFormat(sheet, fmt.Sprintf("%s5:%s%d", col, col, max(n+4, 100)), opts)
}

// dashboard escribe indicadores con COUNTA/COUNTIF/COUNTIFS sobre las hojas.
func (w *xlsxWriter) dashboard(r Report, catalogs map[string][]string) error {
	s := sheetDash
	w.f.NewSheet(s)
	w.set(s, "A1", "Dashboard Zoem — "+r.Project, w.title)
	w.set(s, "A2", "Indicadores con fórmulas: se recalculan al abrir el libro", w.subtitle)
	w.f.SetColWidth(s, "A", "A", 44)
	w.f.SetColWidth(s, "B", "B", 14)
	rng := func(sheet, col string, n int) string {
		return fmt.Sprintf("'%s'!%s5:%s%d", sheet, col, col, max(100, n+4))
	}
	nr, ns, nc, nd := len(r.Reqs), len(r.Stories), len(r.Cases), len(r.Defects)
	w.set(s, "A4", "Indicador", w.header[colorReqs])
	w.set(s, "B4", "Valor", w.header[colorReqs])
	kpis := [][2]string{
		{"Total de requisitos", "COUNTA(" + rng(sheetReqs, "A", nr) + ")"},
		{"Requisitos cubiertos (todas sus pruebas en Pass)", `COUNTIF(` + rng(sheetTrace, "I", nr) + `,"Sí")`},
		{"% de requisitos cubiertos", "IF(B5=0,0,B6/B5)"},
		{"Total de historias de usuario", "COUNTA(" + rng(sheetStories, "A", ns) + ")"},
		{"Total de casos de prueba", "COUNTA(" + rng(sheetCases, "A", nc) + ")"},
		{"Defectos abiertos", `COUNTIFS(` + rng(sheetDefects, "G", nd) + `,"<>Cerrado",` + rng(sheetDefects, "A", nd) + `,"<>")`},
	}
	row := 5
	for _, k := range kpis {
		w.set(s, fmt.Sprintf("A%d", row), k[0], w.bold)
		if err := w.f.SetCellFormula(s, fmt.Sprintf("B%d", row), k[1]); err != nil {
			return err
		}
		style := w.cell
		if strings.HasPrefix(k[0], "%") {
			style = w.pct
		}
		w.f.SetCellStyle(s, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), style)
		row++
	}
	blocks := []struct {
		title, catalog, formula string
	}{
		{"Requisitos por estado", "estado_req", `COUNTIF(` + rng(sheetReqs, "E", nr) + `,A%d)`},
		{"Requisitos por prioridad (MoSCoW)", "prioridad_req", `COUNTIF(` + rng(sheetReqs, "L", nr) + `,A%d)`},
		{"Historias por estado", "estado_hu", `COUNTIF(` + rng(sheetStories, "J", ns) + `,A%d)`},
		{"Casos por estado de ejecución", "estado_ejecucion", `COUNTIF(` + rng(sheetCases, "N", nc) + `,A%d)`},
		{"Defectos abiertos por severidad", "severidad", `COUNTIFS(` + rng(sheetDefects, "E", nd) + `,A%d,` + rng(sheetDefects, "G", nd) + `,"<>Cerrado")`},
	}
	for _, b := range blocks {
		row++
		w.set(s, fmt.Sprintf("A%d", row), b.title, w.header[colorQA])
		w.set(s, fmt.Sprintf("B%d", row), "Cantidad", w.header[colorQA])
		for _, value := range catalogs[b.catalog] {
			row++
			w.set(s, fmt.Sprintf("A%d", row), value, w.cell)
			if err := w.f.SetCellFormula(s, fmt.Sprintf("B%d", row), fmt.Sprintf(b.formula, row)); err != nil {
				return err
			}
			w.f.SetCellStyle(s, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), w.cell)
		}
		row++
	}
	return nil
}
