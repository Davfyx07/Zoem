package zoem

import (
	"strings"
	"sync"
	"testing"
	"time"
)

var fixedNow = time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)

func TestNewRequirementNumbering(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/requisitos/REQ-FUN-001.yaml", validReq("REQ-FUN-001", "Borrador"))
	writeFile(t, root, "zoem/requisitos/REQ-FUN-003.yaml", validReq("REQ-FUN-003", "Borrador"))
	rel, err := NewRequirement(root, "FUN", "Login", fixedNow)
	if err != nil || rel != "zoem/requisitos/REQ-FUN-004.yaml" {
		t.Fatalf("rel=%s err=%v", rel, err)
	}
	rel, err = NewRequirement(root, "NFR", "TLS", fixedNow)
	if err != nil || rel != "zoem/requisitos/REQ-NFR-001.yaml" {
		t.Fatalf("rel=%s err=%v", rel, err)
	}
}

func TestNewRequirementSkeletonLoads(t *testing.T) {
	root := t.TempDir()
	if _, err := NewRequirement(root, "FUN", "Login", fixedNow); err != nil {
		t.Fatal(err)
	}
	p, err := Load(root)
	if err != nil || len(p.LoadErrors) != 0 || len(p.Reqs) != 1 {
		t.Fatalf("err=%v loadErrors=%v", err, p.LoadErrors)
	}
	r := p.Reqs[0]
	if r.Status != "Borrador" || r.Version != "0.1" || r.Date != "2026-12-04" || r.Type != "Funcional" || r.Title != "Login" {
		t.Fatalf("%+v", r)
	}
}

func TestNewTestCaseLetters(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/requisitos/REQ-FUN-001.yaml", validReq("REQ-FUN-001", "Aprobado"))
	for _, want := range []string{"zoem/pruebas/TC-FUN-001-A.yaml", "zoem/pruebas/TC-FUN-001-B.yaml"} {
		rel, err := NewTestCase(root, "REQ-FUN-001", "Caso")
		if err != nil || rel != want {
			t.Fatalf("rel=%s want=%s err=%v", rel, want, err)
		}
	}
}

func TestSuffix(t *testing.T) {
	for n, want := range map[int]string{0: "A", 25: "Z", 26: "AA", 27: "AB", 701: "ZZ"} {
		if got := suffix(n); got != want {
			t.Errorf("suffix(%d)=%s want %s", n, got, want)
		}
	}
}

func TestNewTestCaseMissingReq(t *testing.T) {
	_, err := NewTestCase(t.TempDir(), "REQ-FUN-009", "Caso")
	if err == nil || !strings.Contains(err.Error(), "no existe: REQ-FUN-009") {
		t.Fatal(err)
	}
}

func TestNewDefectNumbering(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/requisitos/REQ-FUN-001.yaml", validReq("REQ-FUN-001", "Aprobado"))
	writeFile(t, root, "zoem/pruebas/TC-FUN-001-A.yaml", validTC("TC-FUN-001-A", "REQ-FUN-001", false, ""))
	rel, err := NewDefect(root, "TC-FUN-001-A", "falla")
	if err != nil || rel != "zoem/defectos/BUG-001.yaml" {
		t.Fatalf("rel=%s err=%v", rel, err)
	}
	p, _ := Load(root)
	if p.Defects[0].Status != "Abierto" || p.Defects[0].Case != "TC-FUN-001-A" {
		t.Fatalf("%+v", p.Defects[0])
	}
}

func TestNewRequirementConcurrent(t *testing.T) {
	root := t.TempDir()
	var wg sync.WaitGroup
	var mu sync.Mutex
	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rel, err := NewRequirement(root, "FUN", "x", fixedNow)
			if err != nil {
				t.Error(err)
				return
			}
			mu.Lock()
			seen[rel] = true
			mu.Unlock()
		}()
	}
	wg.Wait()
	if len(seen) != 20 || !seen["zoem/requisitos/REQ-FUN-020.yaml"] {
		t.Fatalf("got %d distinct: %v", len(seen), seen)
	}
}
