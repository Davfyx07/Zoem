package zoem

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"time"

	"gopkg.in/yaml.v3"
)

// Summary resume una ejecución registrada. Missing son casos automatizados
// sin ningún testcase; Unknown, IDs de testcases que no existen como caso.
type Summary struct {
	Pass, Fail, Blocked int
	Missing, Unknown    []string
	Recorded            []string
}

// RunTests ejecuta cfg.Command con sh en root (su salida va a out) y
// devuelve la ruta del JUnit que tiene que haber generado. Que los tests
// fallen no es un error; que no haya un JUnit nuevo, sí.
func RunTests(root string, cfg TestsConfig, out io.Writer) (string, error) {
	if cfg.Command == "" || cfg.JUnit == "" {
		return "", errors.New("falta pruebas.comando/pruebas.junit en " + ConfigFile)
	}
	path := filepath.Join(root, cfg.JUnit)
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	start := time.Now().Truncate(time.Second)
	cmd := exec.Command("sh", "-c", cfg.Command)
	cmd.Dir, cmd.Stdout, cmd.Stderr = root, out, out
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return "", fmt.Errorf("no se pudo ejecutar el comando de tests: %w", err)
		}
	}
	fi, err := os.Stat(path)
	if err != nil || fi.ModTime().Before(start) {
		return "", fmt.Errorf("el comando no generó %s", cfg.JUnit)
	}
	return path, nil
}

// RecordResults agrupa cases por caso de prueba y actualiza p.Results solo
// para los casos automatizados; los resultados manuales no se tocan.
func RecordResults(p *Project, cases []Case, source string, now time.Time) Summary {
	tcs := map[string]TestCase{}
	for _, tc := range p.Tests {
		tcs[tc.ID] = tc
	}
	grouped := map[string][]Case{}
	unknown := map[string]bool{}
	for _, c := range cases {
		id, ok := CaseID(c.Name)
		if !ok {
			id, ok = CaseID(c.Classname)
		}
		if !ok {
			continue
		}
		if _, exists := tcs[id]; !exists {
			unknown[id] = true
			continue
		}
		grouped[id] = append(grouped[id], c)
	}

	var sum Summary
	for id := range unknown {
		sum.Unknown = append(sum.Unknown, id)
	}
	for id, tc := range tcs {
		cs := grouped[id]
		if !tc.Automated {
			continue
		}
		res := Result{Owner: "zoem resultados", Date: now.Format(time.RFC3339), Source: source}
		if len(cs) == 0 {
			// Un Pass anterior no vale si el test no corrió en esta ejecución.
			res.Status, res.Actual = "Pendiente", "sin testcase en el JUnit"
			p.Results[id] = res
			sum.Missing = append(sum.Missing, id)
			continue
		}
		fail, skipped := "", 0
		for _, c := range cs {
			if c.Status == "fail" && fail == "" {
				fail = c.Message
				if fail == "" {
					fail = "fallo sin mensaje"
				}
			}
			if c.Status == "skip" {
				skipped++
			}
		}
		switch {
		case fail != "":
			res.Status, res.Actual = "Fallido / Fail", fail
			sum.Fail++
		case skipped > 0: // el caso pasa solo si pasan todos sus testcases (spec §6.2)
			res.Status, res.Actual = "Bloqueado", "omitido"
			sum.Blocked++
		default:
			res.Status, res.Actual = "Aprobado / Pass", fmt.Sprintf("ok (%d tests)", len(cs))
			sum.Pass++
		}
		p.Results[id] = res
		sum.Recorded = append(sum.Recorded, id)
	}
	sort.Strings(sum.Missing)
	sort.Strings(sum.Unknown)
	sort.Strings(sum.Recorded)
	return sum
}

// SaveResults escribe zoem/resultados.yaml (claves ordenadas) de forma atómica.
func SaveResults(root string, res map[string]Result) error {
	data, err := yaml.Marshal(res)
	if err != nil {
		return err
	}
	return writeAtomic(filepath.Join(root, ResultsFile), data)
}
