package zoem

import "sort"

// StatusRow es la situación de un requisito y su siguiente paso sugerido.
type StatusRow struct {
	ReqID, Declared                    string
	Stories, Cases, Frozen, Pass, Fail int
	Next, Contradiction                string
}

// StatusRows calcula el estado de cada REQ de scope (vacío = todos), por ID.
func StatusRows(p *Project, scope []string) []StatusRow {
	lock, _ := readLock(p.Root) // un lock ilegible ya lo reporta validar
	byReq := map[string][]TestCase{}
	for _, tc := range p.Tests {
		byReq[tc.Requirement] = append(byReq[tc.Requirement], tc)
	}
	var rows []StatusRow
	for _, r := range p.Reqs {
		if !inScope(r.ID, scope) {
			continue
		}
		row := StatusRow{ReqID: r.ID, Declared: r.Status, Cases: len(byReq[r.ID])}
		for _, s := range p.Stories {
			if contains(s.Requirements, r.ID) {
				row.Stories++
			}
		}
		automated := 0
		for _, tc := range byReq[r.ID] {
			_, yamlFrozen := lock[tc.File]
			_, fileFrozen := lock[tc.TestFile]
			if yamlFrozen && (!tc.Automated || fileFrozen) {
				row.Frozen++
			}
			if tc.Automated {
				automated++
			}
			switch p.Results[tc.ID].Status {
			case "Aprobado / Pass":
				row.Pass++
			case "Fallido / Fail":
				row.Fail++
			}
		}
		switch {
		case r.Status == "Borrador" || r.Status == "En revisión":
			row.Next = "completar y aprobar requisito"
		case row.Cases == 0:
			row.Next = "escribir pruebas"
		case row.Frozen < row.Cases:
			row.Next = "congelar pruebas"
		case row.Pass < automated:
			row.Next = "construir"
		case r.Status != "Verificado":
			row.Next = "revisar"
		default:
			row.Next = "—"
		}
		if r.Status == "Verificado" && row.Pass < row.Cases {
			row.Contradiction = "declarado Verificado con casos sin Pass"
		}
		rows = append(rows, row)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].ReqID < rows[j].ReqID })
	return rows
}
