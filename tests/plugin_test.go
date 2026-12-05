// Package plugin_test comprueba los archivos del plugin de Claude Code.
package plugin_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const root = ".."

type hookFile struct {
	Hooks map[string][]struct {
		Matcher string `json:"matcher"`
		Hooks   []struct {
			Type, If, Command string
		} `json:"hooks"`
	} `json:"hooks"`
}

func readJSON(t *testing.T, rel string, v any) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
}

func TestPluginManifestsAreValidJSON(t *testing.T) {
	var plugin struct{ Name string }
	readJSON(t, ".claude-plugin/plugin.json", &plugin)
	if plugin.Name != "zoem" {
		t.Fatalf("name=%q", plugin.Name)
	}
	var mkt struct {
		Name    string
		Owner   struct{ Name string }
		Plugins []struct{ Name, Source string }
	}
	readJSON(t, ".claude-plugin/marketplace.json", &mkt)
	if mkt.Name == "" || mkt.Owner.Name == "" || len(mkt.Plugins) != 1 || mkt.Plugins[0].Source != "./" {
		t.Fatalf("%+v", mkt)
	}
}

func hooks(t *testing.T) hookFile {
	var h hookFile
	readJSON(t, "hooks/hooks.json", &h)
	return h
}

func TestHooksProtectCLIFiles(t *testing.T) {
	ifs := map[string]string{}
	bashIfs := 0
	for _, entry := range hooks(t).Hooks["PreToolUse"] {
		for _, h := range entry.Hooks {
			ifs[h.If] = h.Command
			if strings.HasPrefix(h.If, "Bash(") {
				bashIfs++
			}
		}
	}
	for _, f := range []string{"resultados.yaml", "zoem.lock", "config.yaml"} {
		for _, tool := range []string{"Edit", "Write"} {
			cmd, ok := ifs[tool+"(**/zoem/"+f+")"]
			if !ok {
				t.Fatalf("no hook for %s(**/zoem/%s)", tool, f)
			}
			out, err := exec.Command("sh", "-c", cmd).CombinedOutput()
			if ee, isExit := err.(*exec.ExitError); !isExit || ee.ExitCode() != 2 || !strings.Contains(string(out), "está protegido") || !strings.Contains(string(out), "config.yaml lo edita una persona") {
				t.Fatalf("%s hook: err=%v out=%q", f, err, out)
			}
		}
	}
	// Solo `git commit` dispara un hook de Bash: `zoem resultados` y `zoem congelar` nunca se bloquean.
	if _, ok := ifs["Bash(git commit*)"]; !ok || bashIfs != 1 {
		t.Fatalf("bash hooks: %v", ifs)
	}
}

func TestCommitHookBlocksInvalidProject(t *testing.T) {
	var cmd string
	for _, entry := range hooks(t).Hooks["PreToolUse"] {
		for _, h := range entry.Hooks {
			if h.If == "Bash(git commit*)" {
				cmd = h.Command
			}
		}
	}
	plugin := t.TempDir()
	abs, _ := filepath.Abs(filepath.Join(root, "cmd", "zoem"))
	if out, err := exec.Command("go", "build", "-o", filepath.Join(plugin, "bin", "zoem"), abs).CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	project := t.TempDir()
	os.MkdirAll(filepath.Join(project, ".git"), 0o755)
	os.MkdirAll(filepath.Join(project, "zoem", "pruebas"), 0o755)
	run := func() (int, string) {
		c := exec.Command("sh", "-c", cmd)
		c.Dir = project
		c.Env = append(os.Environ(), "CLAUDE_PLUGIN_ROOT="+plugin)
		out, err := c.CombinedOutput()
		if ee, ok := err.(*exec.ExitError); ok {
			return ee.ExitCode(), string(out)
		}
		return 0, string(out)
	}
	if code, out := run(); code != 0 {
		t.Fatalf("valid project blocked: %d %s", code, out)
	}
	os.WriteFile(filepath.Join(project, "zoem", "pruebas", "TC-FUN-001-A.md"), []byte("---\nid: TC-FUN-001-A\nrequisito: REQ-FUN-001\ntitulo: x\n---\n"), 0o644)
	if code, out := run(); code != 2 || !strings.Contains(out, "requisito inexistente") {
		t.Fatalf("invalid project not blocked: %d %s", code, out)
	}
}

func frontmatter(t *testing.T, path string) map[string]any {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.SplitN(string(data), "---\n", 3)
	if len(parts) < 3 || parts[0] != "" {
		t.Fatalf("%s: sin frontmatter", path)
	}
	fm := map[string]any{}
	for _, line := range strings.Split(parts[1], "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, " ") {
			fm[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	fm["_lines"] = strings.Count(string(data), "\n")
	return fm
}

func TestAgentsHaveFrontmatter(t *testing.T) {
	files, _ := filepath.Glob(filepath.Join(root, "agents", "*.md"))
	if len(files) != 2 {
		t.Fatalf("agents: %v", files)
	}
	for _, f := range files {
		fm := frontmatter(t, f)
		for _, k := range []string{"name", "description", "tools"} {
			if fm[k] == "" || fm[k] == nil {
				t.Errorf("%s: falta %s", f, k)
			}
		}
	}
}

func TestSkillsFrontmatterAndSize(t *testing.T) {
	want := []string{"construir", "desplegar", "dev", "diseno", "historias", "plan", "pruebas", "requisitos", "revisar", "ui"}
	dirs, _ := filepath.Glob(filepath.Join(root, "skills", "*", "SKILL.md"))
	var got []string
	for _, f := range dirs {
		name := filepath.Base(filepath.Dir(f))
		got = append(got, name)
		fm := frontmatter(t, f)
		if fm["name"] != name {
			t.Errorf("%s: name=%v", f, fm["name"])
		}
		if d, _ := fm["description"].(string); len(d) < 20 {
			t.Errorf("%s: description demasiado corta", f)
		}
		if n := fm["_lines"].(int); n >= 120 {
			t.Errorf("%s: %d líneas (máximo 119)", f, n)
		}
	}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("skills = %v want %v", got, want)
	}
}
