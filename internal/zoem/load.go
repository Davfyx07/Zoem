package zoem

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// FindRoot sube desde start hasta el primer directorio que contenga zoem/;
// si no hay ninguno, hasta el primero con .git; si tampoco, devuelve start.
func FindRoot(start string) string {
	for _, marker := range []string{Dir, ".git"} {
		for d := start; ; d = filepath.Dir(d) {
			// zoem/ tiene que ser un directorio (un binario llamado zoem no cuenta);
			// .git puede ser un archivo en los worktrees.
			if fi, err := os.Stat(filepath.Join(d, marker)); err == nil && (marker == ".git" || fi.IsDir()) {
				return d
			}
			if filepath.Dir(d) == d {
				break
			}
		}
	}
	return start
}

// Load lee todos los artefactos de root/zoem. Los archivos ilegibles se
// registran en LoadErrors y la carga continúa; solo devuelve error ante
// fallos de E/S distintos de "no existe".
func Load(root string) (*Project, error) {
	p := &Project{Root: root, Results: map[string]Result{}, Catalogs: DefaultCatalogs()}

	if err := decodeFile(root, ConfigFile, &p.Config, p); err != nil {
		return nil, err
	}
	for name, values := range p.Config.Catalogs {
		if _, ok := p.Catalogs[name]; !ok {
			p.LoadErrors = append(p.LoadErrors, Finding{Error, "config", "catálogo desconocido: " + name})
			continue
		}
		p.Catalogs[name] = values
	}
	if err := decodeFile(root, ResultsFile, &p.Results, p); err != nil {
		return nil, err
	}
	if err := loadDir(root, ReqDir, func(f string) bool {
		var r Requirement
		if !decodeInto(root, f, &r, p) {
			return false
		}
		r.File = f
		p.Reqs = append(p.Reqs, r)
		return true
	}); err != nil {
		return nil, err
	}
	if err := loadDir(root, TestDir, func(f string) bool {
		var tc TestCase
		if !decodeInto(root, f, &tc, p) {
			return false
		}
		tc.File = f
		p.Tests = append(p.Tests, tc)
		return true
	}); err != nil {
		return nil, err
	}
	if err := loadDir(root, DefectDir, func(f string) bool {
		var d Defect
		if !decodeInto(root, f, &d, p) {
			return false
		}
		d.File = f
		p.Defects = append(p.Defects, d)
		return true
	}); err != nil {
		return nil, err
	}
	return p, nil
}

// loadDir llama a load con la ruta relativa de cada *.yaml de dir, en orden.
func loadDir(root, dir string, load func(rel string) bool) error {
	entries, err := os.ReadDir(filepath.Join(root, dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".yaml") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	for _, n := range names {
		load(dir + "/" + n)
	}
	return nil
}

// decodeFile decodifica rel en v si existe; un archivo ausente no es error.
func decodeFile(root, rel string, v any, p *Project) error {
	if _, err := os.Stat(filepath.Join(root, rel)); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	decodeInto(root, rel, v, p)
	return nil
}

// decodeInto decodifica estrictamente (sin campos desconocidos) y registra
// cualquier fallo como LoadError. Devuelve si tuvo éxito.
func decodeInto(root, rel string, v any, p *Project) bool {
	f, err := os.Open(filepath.Join(root, rel))
	if err == nil {
		defer f.Close()
		dec := yaml.NewDecoder(f)
		dec.KnownFields(true)
		err = dec.Decode(v)
		if errors.Is(err, io.EOF) {
			err = nil // archivo vacío
		}
	}
	if err != nil {
		id := strings.TrimSuffix(filepath.Base(rel), ".yaml")
		p.LoadErrors = append(p.LoadErrors, Finding{Error, id, fmt.Sprintf("%s: no se puede leer: %v", rel, err)})
		return false
	}
	return true
}
