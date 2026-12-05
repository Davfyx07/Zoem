package zoem

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Freeze guarda en zoem.lock el sha256 del requisito, de sus casos y de los
// archivos de test automatizados de cada REQ de scope (vacío = todos). Si
// alguna precondición falla devuelve problems y no escribe nada. changes
// lista "nuevo:", "cambiado:" y "quitado:" respecto al lock anterior.
func Freeze(p *Project, scope []string) (changes []string, problems []Finding, err error) {
	byReq := map[string][]TestCase{}
	for _, tc := range p.Tests {
		byReq[tc.Requirement] = append(byReq[tc.Requirement], tc)
	}
	stories := map[string]Story{}
	for _, s := range p.Stories {
		stories[s.ID] = s
	}
	fresh := map[string]bool{} // rutas que pertenecen al alcance
	for _, r := range p.Reqs {
		if !inScope(r.ID, scope) {
			continue
		}
		if r.Status != "Aprobado" && r.Status != "Implementado" && r.Status != "Verificado" {
			problems = append(problems, Finding{Error, r.ID, "no se puede congelar en estado " + r.Status + ": debe estar Aprobado"})
			continue
		}
		tcs := byReq[r.ID]
		if len(tcs) == 0 {
			problems = append(problems, Finding{Error, r.ID, "sin casos de prueba"})
			continue
		}
		fresh[r.File] = true
		for _, tc := range tcs {
			if tc.Level == "" || tc.Type == "" || tc.Priority == "" || tc.Expected == "" {
				problems = append(problems, Finding{Error, tc.ID, "caso incompleto: nivel, tipo, prioridad y esperado son obligatorios para congelar"})
			}
			fresh[tc.File] = true
			if tc.Story != "" {
				s, ok := stories[tc.Story]
				if !ok || (s.Status != "Aprobada" && s.Status != "Implementada" && s.Status != "Verificada") {
					problems = append(problems, Finding{Error, tc.ID, tc.Story + " no está aprobada"})
				} else {
					fresh[s.File] = true
				}
			}
			if tc.Automated {
				if _, err := os.Stat(filepath.Join(p.Root, tc.TestFile)); tc.TestFile == "" || err != nil {
					problems = append(problems, Finding{Error, tc.ID, "el archivo de test no existe: " + tc.TestFile})
					continue
				}
				fresh[tc.TestFile] = true
			}
		}
	}
	if len(problems) > 0 {
		return nil, problems, nil
	}

	old, err := readLock(p.Root)
	if err != nil {
		return nil, nil, err
	}
	owned := ownedByScope(p, scope)
	next := map[string]string{}
	for path, sum := range old {
		if !owned(path) && !fresh[path] {
			next[path] = sum
		}
	}
	for path := range fresh {
		sum, err := hashForLock(p.Root, path)
		if err != nil {
			return nil, nil, err
		}
		next[path] = sum
		switch prev, ok := old[path]; {
		case !ok:
			changes = append(changes, "nuevo: "+path)
		case prev != sum:
			changes = append(changes, "cambiado: "+path)
		}
	}
	for path := range old {
		if _, ok := next[path]; !ok {
			changes = append(changes, "quitado: "+path)
		}
	}
	sort.Strings(changes)
	return changes, nil, writeLock(p.Root, next)
}

// ownedByScope indica qué rutas de un lock anterior gestiona este congelado:
// los YAML de los REQ y TC del alcance y los archivos de test que ningún
// caso fuera del alcance referencia.
func ownedByScope(p *Project, scope []string) func(string) bool {
	storyFile := map[string]string{}
	for _, s := range p.Stories {
		storyFile[s.ID] = s.File
	}
	external := map[string]bool{} // archivos que usan casos fuera del alcance
	for _, tc := range p.Tests {
		if !inScope(tc.Requirement, scope) {
			external[tc.TestFile] = tc.TestFile != ""
			if f := storyFile[tc.Story]; f != "" {
				external[f] = true
			}
		}
	}
	return func(path string) bool {
		id := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		switch {
		case strings.HasPrefix(path, ReqDir+"/"):
			return inScope(id, scope)
		case strings.HasPrefix(path, TestDir+"/"):
			parts := strings.Split(id, "-")
			return len(parts) == 4 && inScope("REQ-"+parts[1]+"-"+parts[2], scope)
		default:
			return !external[path]
		}
	}
}

// readLock lee zoem.lock (formato de sha256sum) como ruta → hash.
func readLock(root string) (map[string]string, error) {
	lock := map[string]string{}
	f, err := os.Open(filepath.Join(root, LockFile))
	if errors.Is(err, fs.ErrNotExist) {
		return lock, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		sum, path, ok := strings.Cut(sc.Text(), "  ")
		if ok {
			lock[path] = sum
		}
	}
	return lock, sc.Err()
}

// writeLock escribe el lock ordenado por ruta, de forma atómica.
func writeLock(root string, lock map[string]string) error {
	paths := make([]string, 0, len(lock))
	for p := range lock {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var b strings.Builder
	for _, p := range paths {
		fmt.Fprintf(&b, "%s  %s\n", lock[p], p)
	}
	return writeAtomic(filepath.Join(root, LockFile), []byte(b.String()))
}

func writeAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".zoem-*")
	if err != nil {
		return err
	}
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Close()
	} else {
		tmp.Close()
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		os.Remove(tmp.Name())
	}
	return err
}

func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// checkLock recalcula cada hash de zoem.lock y reporta lo que cambió.
func checkLock(p *Project) []Finding {
	lock, err := readLock(p.Root)
	if err != nil {
		return []Finding{{Error, "zoem.lock", "no se puede leer: " + err.Error()}}
	}
	var out []Finding
	for path, want := range lock {
		id := lockOwner(p, path)
		got, err := hashForLock(p.Root, path)
		switch {
		case err != nil:
			out = append(out, Finding{Error, id, "archivo congelado no encontrado: " + path})
		case got == want:
		case strings.HasPrefix(path, ReqDir+"/"):
			out = append(out, Finding{Error, id, "requisito modificado tras congelar: volver a aprobar y congelar"})
		case strings.HasPrefix(path, StoryDir+"/"):
			out = append(out, Finding{Error, id, "historia modificada tras congelar: volver a aprobar y congelar"})
		default:
			out = append(out, Finding{Error, id, "prueba congelada modificada: " + path})
		}
	}
	return out
}

// lockOwner devuelve el ID del artefacto al que pertenece una ruta del lock.
func lockOwner(p *Project, path string) string {
	if strings.HasPrefix(path, Dir+"/") {
		return strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	for _, tc := range p.Tests {
		if tc.TestFile == path {
			return tc.ID
		}
	}
	return path
}

// hashForLock calcula el hash que se congela. En los artefactos .md de
// zoem/ se congela el contrato: las propiedades, sin la línea de estado
// (que avanza a Implementado/Verificado) ni el cuerpo libre de notas. Los
// archivos de test se congelan enteros. Si un .md no se puede partir, se
// hashea entero para que cualquier cambio siga detectándose.
func hashForLock(root, rel string) (string, error) {
	path := filepath.Join(root, rel)
	if !strings.HasPrefix(rel, Dir+"/") || filepath.Ext(rel) != ".md" {
		return hashFile(path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	front, _, err := splitFrontMatter(data)
	if err != nil {
		return hashFile(path)
	}
	var kept []string
	for _, line := range strings.Split(string(front), "\n") {
		if !strings.HasPrefix(line, "estado:") {
			kept = append(kept, line)
		}
	}
	sum := sha256.Sum256([]byte(strings.Join(kept, "\n")))
	return hex.EncodeToString(sum[:]), nil
}
