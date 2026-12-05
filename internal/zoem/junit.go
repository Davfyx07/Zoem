package zoem

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// Case es un testcase de un informe JUnit. Status es "pass", "fail" o "skip".
type Case struct {
	Name, Classname, Status, Message string
}

type junitNode struct {
	Groups []junitNode `xml:"testsuites"`
	Suites []junitNode `xml:"testsuite"`
	Cases  []junitCase `xml:"testcase"`
}

type junitCase struct {
	Name      string    `xml:"name,attr"`
	Classname string    `xml:"classname,attr"`
	Failure   *junitMsg `xml:"failure"`
	Error     *junitMsg `xml:"error"`
	Skipped   *struct{} `xml:"skipped"`
}

type junitMsg struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

// ParseJUnit lee un informe JUnit cuya raíz sea <testsuites> o <testsuite>,
// con suites anidadas a cualquier profundidad.
func ParseJUnit(r io.Reader) ([]Case, error) {
	var root junitNode
	if err := xml.NewDecoder(r).Decode(&root); err != nil {
		return nil, err
	}
	var out []Case
	var walk func(n junitNode)
	walk = func(n junitNode) {
		for _, c := range n.Cases {
			cs := Case{Name: c.Name, Classname: c.Classname, Status: "pass"}
			switch {
			case c.Failure != nil:
				cs.Status, cs.Message = "fail", c.Failure.text()
			case c.Error != nil:
				cs.Status, cs.Message = "fail", c.Error.text()
			case c.Skipped != nil:
				cs.Status = "skip"
			}
			out = append(out, cs)
		}
		for _, s := range n.Suites {
			walk(s)
		}
		for _, g := range n.Groups {
			walk(g)
		}
	}
	walk(root)
	return out, nil
}

func (m *junitMsg) text() string {
	s := m.Message
	if s == "" {
		s = strings.TrimSpace(m.Text)
	}
	if r := []rune(s); len(r) > 500 {
		s = string(r[:500])
	}
	return s
}

var reCaseID = regexp.MustCompile(`(?i)tc[-_]?(fun|nfr|int)[-_]?(\d{3})[-_]([a-z]{1,2})(?:[^a-z]|$)`)

// CaseID extrae y normaliza (TC-FUN-001-A) el ID de caso contenido en el
// nombre de un test, admitiendo mayúsculas/minúsculas y separadores - o _.
func CaseID(s string) (string, bool) {
	m := reCaseID.FindStringSubmatch(s)
	if m == nil {
		return "", false
	}
	return strings.ToUpper("TC-" + m[1] + "-" + m[2] + "-" + m[3]), true
}
