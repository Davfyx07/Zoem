package zoem

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func frozenProject(t *testing.T) *Project {
	t.Helper()
	return project(t, map[string]string{
		reqPath:           validReq("REQ-FUN-001", "Aprobado"),
		tcPath:            validTC("TC-FUN-001-A", "REQ-FUN-001", true, "tests/a_test.go"),
		"tests/a_test.go": "package a\n",
	})
}

func mustFreeze(t *testing.T, p *Project, scope []string) []string {
	t.Helper()
	changes, problems, err := Freeze(p, scope)
	if err != nil || len(problems) != 0 {
		t.Fatalf("err=%v problems=%+v", err, problems)
	}
	return changes
}

func reload(t *testing.T, p *Project) *Project {
	t.Helper()
	np, err := Load(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	return np
}

func appendTo(t *testing.T, p *Project, rel, s string) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(p.Root, rel), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(s)
	f.Close()
}

func TestFreezeWritesSortedLock(t *testing.T) {
	p := frozenProject(t)
	changes := mustFreeze(t, p, nil)
	data, err := os.ReadFile(filepath.Join(p.Root, LockFile))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	want := []string{"tests/a_test.go", "zoem/pruebas/TC-FUN-001-A.yaml", "zoem/requisitos/REQ-FUN-001.yaml"}
	if len(lines) != 3 {
		t.Fatalf("%q", lines)
	}
	re := regexp.MustCompile(`^[0-9a-f]{64}  (.+)$`)
	for i, l := range lines {
		m := re.FindStringSubmatch(l)
		if m == nil || m[1] != want[i] {
			t.Fatalf("line %d = %q", i, l)
		}
	}
	if !strings.Contains(strings.Join(changes, "\n"), "nuevo: zoem/requisitos/REQ-FUN-001.yaml") {
		t.Fatal(changes)
	}
	if fs := Validate(reload(t, p), Options{}); HasErrors(fs) {
		t.Fatalf("%+v", fs)
	}
}

func TestFreezeRefusesDraft(t *testing.T) {
	p := project(t, map[string]string{reqPath: validReq("REQ-FUN-001", "Borrador"), tcPath: validTC("TC-FUN-001-A", "REQ-FUN-001", false, "")})
	_, problems, _ := Freeze(p, nil)
	if len(problems) == 0 || !strings.Contains(problems[0].Msg, "Borrador") {
		t.Fatalf("%+v", problems)
	}
	if _, err := os.Stat(filepath.Join(p.Root, LockFile)); err == nil {
		t.Fatal("lock must not be written")
	}
}

func TestFreezeRefusesNoCases(t *testing.T) {
	p := project(t, map[string]string{reqPath: validReq("REQ-FUN-001", "Aprobado")})
	_, problems, _ := Freeze(p, nil)
	if len(problems) == 0 || !strings.Contains(problems[0].Msg, "sin casos de prueba") {
		t.Fatalf("%+v", problems)
	}
}

func TestValidateDetectsModifiedTest(t *testing.T) {
	p := frozenProject(t)
	mustFreeze(t, p, nil)
	appendTo(t, p, "tests/a_test.go", "// cambio\n")
	if fs := Validate(reload(t, p), Options{}); !has(fs, Error, "TC-FUN-001-A", "prueba congelada modificada: tests/a_test.go") {
		t.Fatalf("%+v", fs)
	}
}

func TestValidateDetectsModifiedReq(t *testing.T) {
	p := frozenProject(t)
	mustFreeze(t, p, nil)
	appendTo(t, p, reqPath, "observaciones: cambio\n")
	if fs := Validate(reload(t, p), Options{}); !has(fs, Error, "REQ-FUN-001", "requisito modificado tras congelar") {
		t.Fatalf("%+v", fs)
	}
}

func TestRefreezeReportsChanged(t *testing.T) {
	p := frozenProject(t)
	mustFreeze(t, p, nil)
	appendTo(t, p, "tests/a_test.go", "// cambio\n")
	changes := mustFreeze(t, reload(t, p), nil)
	if !strings.Contains(strings.Join(changes, "\n"), "cambiado: tests/a_test.go") {
		t.Fatal(changes)
	}
}

func TestFreezeScopeKeepsOthers(t *testing.T) {
	p := project(t, map[string]string{
		reqPath:                            validReq("REQ-FUN-001", "Aprobado"),
		tcPath:                             validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""),
		"zoem/requisitos/REQ-FUN-002.yaml": validReq("REQ-FUN-002", "Aprobado"),
		"zoem/pruebas/TC-FUN-002-A.yaml":   validTC("TC-FUN-002-A", "REQ-FUN-002", false, ""),
	})
	mustFreeze(t, p, []string{"REQ-FUN-001"})
	mustFreeze(t, reload(t, p), []string{"REQ-FUN-002"})
	lock, err := readLock(p.Root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := lock[reqPath]; !ok || len(lock) != 4 {
		t.Fatalf("%v", lock)
	}
}
