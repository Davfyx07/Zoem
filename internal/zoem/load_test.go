package zoem

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadReadsAllKinds(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/requisitos/REQ-FUN-001.yaml", validReq("REQ-FUN-001", "Aprobado"))
	writeFile(t, root, "zoem/pruebas/TC-FUN-001-A.yaml", validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""))
	writeFile(t, root, "zoem/defectos/BUG-001.yaml", "id: BUG-001\ncaso: TC-FUN-001-A\nresumen: falla\nestado: Abierto\n")
	writeFile(t, root, "zoem/resultados.yaml", "TC-FUN-001-A:\n  estado: Aprobado / Pass\n  fuente: excel\n")
	writeFile(t, root, "zoem/config.yaml", "pruebas:\n  comando: go test ./...\n  junit: zoem/.junit.xml\n")

	p, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Reqs) != 1 || len(p.Tests) != 1 || len(p.Defects) != 1 {
		t.Fatalf("reqs=%d tests=%d defects=%d", len(p.Reqs), len(p.Tests), len(p.Defects))
	}
	if p.Results["TC-FUN-001-A"].Status != "Aprobado / Pass" {
		t.Fatalf("results=%v", p.Results)
	}
	if p.Config.Tests.Command == "" {
		t.Fatal("config not loaded")
	}
	if p.Reqs[0].File != "zoem/requisitos/REQ-FUN-001.yaml" {
		t.Fatal(p.Reqs[0].File)
	}
	if len(p.LoadErrors) != 0 {
		t.Fatal(p.LoadErrors)
	}
}

func TestLoadUnknownFieldIsLoadError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/requisitos/REQ-FUN-001.yaml", "id: REQ-FUN-001\ndeclaración: x\n")
	p, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.LoadErrors) != 1 || p.LoadErrors[0].Severity != Error {
		t.Fatalf("%+v", p.LoadErrors)
	}
	msg := p.LoadErrors[0].Msg
	if !strings.Contains(msg, "zoem/requisitos/REQ-FUN-001.yaml") || !strings.Contains(msg, "declaración") {
		t.Fatal(msg)
	}
	if len(p.Reqs) != 0 {
		t.Fatal("broken file must not be loaded")
	}
}

func TestLoadMissingDirIsEmptyProject(t *testing.T) {
	p, err := Load(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Reqs)+len(p.Tests)+len(p.Defects)+len(p.Results)+len(p.LoadErrors) != 0 {
		t.Fatalf("%+v", p)
	}
	if !reflect.DeepEqual(p.Catalogs, DefaultCatalogs()) {
		t.Fatal("catalogs differ from defaults")
	}
}

func TestConfigOverridesCatalog(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/config.yaml", "catalogos:\n  riesgo: [Crítico, Alto]\n")
	p, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p.Catalogs["riesgo"], []string{"Crítico", "Alto"}) {
		t.Fatal(p.Catalogs["riesgo"])
	}
	if !reflect.DeepEqual(p.Catalogs["nivel"], DefaultCatalogs()["nivel"]) {
		t.Fatal("other catalogs must keep defaults")
	}
}

func TestConfigUnknownCatalogIsLoadError(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/config.yaml", "catalogos:\n  colores: [x]\n")
	p, _ := Load(root)
	if len(p.LoadErrors) != 1 || !strings.Contains(p.LoadErrors[0].Msg, "catálogo desconocido: colores") {
		t.Fatalf("%+v", p.LoadErrors)
	}
}

func TestFindRootWalksUpToZoemDir(t *testing.T) {
	root := t.TempDir()
	deep := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(filepath.Join(root, "zoem", "requisitos"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(deep, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := FindRoot(deep); got != root {
		t.Fatalf("got %s want %s", got, root)
	}
}

func TestFindRootFallsBackToGit(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "x")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := FindRoot(sub); got != root {
		t.Fatalf("got %s want %s", got, root)
	}
}

func TestFindRootDefaultsToStart(t *testing.T) {
	start := t.TempDir()
	if got := FindRoot(start); got != start {
		t.Fatalf("got %s", got)
	}
}

func TestFindRootIgnoresFileNamedZoem(t *testing.T) {
	root := t.TempDir()
	proj := filepath.Join(root, "proj")
	if err := os.MkdirAll(filepath.Join(proj, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "zoem", "binario") // un archivo, no el directorio zoem/
	if got := FindRoot(proj); got != proj {
		t.Fatalf("got %s want %s", got, proj)
	}
}

func TestFindRootPrefersNearestGitOverDistantZoem(t *testing.T) {
	src := t.TempDir()
	app := filepath.Join(src, "myapp")
	writeFile(t, src, "zoem/requisitos/REQ-FUN-001.yaml", "id: REQ-FUN-001\n") // p. ej. un clon del repo zoem al lado
	if err := os.MkdirAll(filepath.Join(app, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if got := FindRoot(app); got != app {
		t.Fatalf("got %s want %s", got, app)
	}
}

func TestFindRootIgnoresGoPackageNamedZoem(t *testing.T) {
	repo := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, repo, "internal/zoem/model.go", "package zoem\n")
	if got := FindRoot(filepath.Join(repo, "internal")); got != repo {
		t.Fatalf("got %s want %s", got, repo)
	}
}
