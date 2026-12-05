package zoem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSplitFrontMatter(t *testing.T) {
	front, body, err := splitFrontMatter([]byte("---\nid: X\n---\n## Notas\ntexto\n---\nmás"))
	if err != nil || string(front) != "id: X\n" || body != "## Notas\ntexto\n---\nmás" {
		t.Fatalf("front=%q body=%q err=%v", front, body, err)
	}
}

func TestSplitFrontMatterMissing(t *testing.T) {
	if _, _, err := splitFrontMatter([]byte("id: X\n")); err == nil || !strings.Contains(err.Error(), "falta el bloque de propiedades") {
		t.Fatal(err)
	}
	if _, _, err := splitFrontMatter([]byte("---\nid: X\n")); err == nil || !strings.Contains(err.Error(), "falta el '---' que cierra") {
		t.Fatal(err)
	}
}

func TestLoadMarkdownKeepsBody(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, reqPath, validReq("REQ-FUN-001", "Aprobado")+"\n## Notas\nlo hablado\n")
	p, err := Load(root)
	if err != nil || len(p.LoadErrors) != 0 || !strings.Contains(p.Reqs[0].Body, "## Notas") {
		t.Fatalf("err=%v loadErrors=%v reqs=%+v", err, p.LoadErrors, p.Reqs)
	}
}

func TestLoadMarkdownWithoutFrontMatterIsLoadError(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, ReqDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, reqPath), []byte("id: REQ-FUN-001\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p, _ := Load(root)
	if len(p.LoadErrors) != 1 || !strings.Contains(p.LoadErrors[0].Msg, reqPath) {
		t.Fatalf("%+v", p.LoadErrors)
	}
}

func TestNewRequirementWritesMarkdown(t *testing.T) {
	root := t.TempDir()
	rel, err := NewRequirement(root, "FUN", "Login", fixedNow)
	if err != nil || !strings.HasSuffix(rel, ".md") {
		t.Fatalf("rel=%s err=%v", rel, err)
	}
	data, _ := os.ReadFile(filepath.Join(root, rel))
	if !strings.HasPrefix(string(data), "---\n") || !strings.Contains(string(data), "## Notas") {
		t.Fatalf("%q", data)
	}
}
