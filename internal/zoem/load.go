package zoem

import (
	"bytes"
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

// FindRoot sube desde start y se detiene en el primer directorio que sea
// un proyecto Zoem (tiene un zoem/ con contenido de Zoem) o un repo git
// (.git, que en los worktrees es un archivo). Si no hay ninguno, devuelve
// start. Un paquete Go o un binario llamado zoem no cuentan.
func FindRoot(start string) string {
	for d := start; ; d = filepath.Dir(d) {
		if isZoemDir(filepath.Join(d, Dir)) {
			return d
		}
		if _, err := os.Stat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return start
		}
	}
}

func isZoemDir(dir string) bool {
	for _, name := range []string{"requisitos", "pruebas", "defectos", "config.yaml", "zoem.lock", "resultados.yaml"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			return true
		}
	}
	return false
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
		if !decodeMarkdown(root, f, &r, &r.Body, p) {
			return false
		}
		r.File = f
		p.Reqs = append(p.Reqs, r)
		return true
	}); err != nil {
		return nil, err
	}
	if err := loadDir(root, StoryDir, func(f string) bool {
		var s Story
		if !decodeMarkdown(root, f, &s, &s.Body, p) {
			return false
		}
		s.File = f
		p.Stories = append(p.Stories, s)
		return true
	}); err != nil {
		return nil, err
	}
	if err := loadDir(root, TestDir, func(f string) bool {
		var tc TestCase
		if !decodeMarkdown(root, f, &tc, &tc.Body, p) {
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
		if !decodeMarkdown(root, f, &d, &d.Body, p) {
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

// loadDir llama a load con la ruta relativa de cada *.md de dir, en orden.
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
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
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
		id := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
		p.LoadErrors = append(p.LoadErrors, Finding{Error, id, fmt.Sprintf("%s: no se puede leer: %v", rel, err)})
		return false
	}
	return true
}

// decodeMarkdown lee un .md: decodifica estrictamente su bloque de
// propiedades en v y guarda el cuerpo libre en body.
func decodeMarkdown(root, rel string, v any, body *string, p *Project) bool {
	data, err := os.ReadFile(filepath.Join(root, rel))
	var front []byte
	if err == nil {
		front, *body, err = splitFrontMatter(data)
	}
	if err == nil {
		dec := yaml.NewDecoder(bytes.NewReader(front))
		dec.KnownFields(true)
		if err = dec.Decode(v); errors.Is(err, io.EOF) {
			err = nil
		}
	}
	if err != nil {
		id := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
		p.LoadErrors = append(p.LoadErrors, Finding{Error, id, fmt.Sprintf("%s: no se puede leer: %v", rel, err)})
		return false
	}
	return true
}
