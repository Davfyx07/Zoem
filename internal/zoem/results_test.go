package zoem

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func resultsProject(t *testing.T) *Project {
	return project(t, map[string]string{
		reqPath:                          validReq("REQ-FUN-001", "Aprobado"),
		tcPath:                           validTC("TC-FUN-001-A", "REQ-FUN-001", true, "tests/a_test.go"),
		"zoem/pruebas/TC-FUN-001-B.yaml": validTC("TC-FUN-001-B", "REQ-FUN-001", true, "tests/b_test.go"),
		"zoem/pruebas/TC-FUN-001-C.yaml": validTC("TC-FUN-001-C", "REQ-FUN-001", false, ""),
		"zoem/pruebas/TC-FUN-001-D.yaml": validTC("TC-FUN-001-D", "REQ-FUN-001", true, "tests/d_test.go"),
		ResultsFile:                      "TC-FUN-001-C:\n  estado: Aprobado / Pass\n  fuente: excel\n",
	})
}

func TestRecordAggregates(t *testing.T) {
	p := resultsProject(t)
	sum := RecordResults(p, []Case{
		{Name: "TestTC_FUN_001_A_1", Status: "pass"},
		{Name: "TestTC_FUN_001_A_2", Status: "fail", Message: "boom"},
		{Name: "TestTC_FUN_001_B", Status: "skip"},
	}, "junit:x", fixedNow)
	if p.Results["TC-FUN-001-A"].Status != "Fallido / Fail" || p.Results["TC-FUN-001-A"].Actual != "boom" {
		t.Fatalf("%+v", p.Results["TC-FUN-001-A"])
	}
	if p.Results["TC-FUN-001-B"].Status != "Bloqueado" {
		t.Fatalf("%+v", p.Results["TC-FUN-001-B"])
	}
	if sum.Pass != 0 || sum.Fail != 1 || sum.Blocked != 1 {
		t.Fatalf("%+v", sum)
	}
	if r := p.Results["TC-FUN-001-A"]; r.Source != "junit:x" || r.Owner != "zoem resultados" || r.Date != fixedNow.Format("2006-01-02T15:04:05Z07:00") {
		t.Fatalf("%+v", r)
	}
}

func TestRecordKeepsManualAndReportsMissingUnknown(t *testing.T) {
	p := resultsProject(t)
	sum := RecordResults(p, []Case{
		{Name: "TestTC_FUN_001_A", Status: "pass"},
		{Name: "TestTC_FUN_001_B", Status: "pass"},
		{Name: "TestTC_FUN_099_A", Status: "pass"},
	}, "junit:x", fixedNow)
	if p.Results["TC-FUN-001-C"].Source != "excel" {
		t.Fatal("manual result overwritten")
	}
	if p.Results["TC-FUN-001-A"].Actual != "ok (1 tests)" {
		t.Fatalf("%+v", p.Results["TC-FUN-001-A"])
	}
	if strings.Join(sum.Missing, ",") != "TC-FUN-001-D" || strings.Join(sum.Unknown, ",") != "TC-FUN-099-A" {
		t.Fatalf("%+v", sum)
	}
}

func TestSaveResultsRoundTrip(t *testing.T) {
	p := resultsProject(t)
	RecordResults(p, []Case{{Name: "TestTC_FUN_001_A", Status: "pass"}}, "junit:x", fixedNow)
	if err := SaveResults(p.Root, p.Results); err != nil {
		t.Fatal(err)
	}
	if reload(t, p).Results["TC-FUN-001-A"].Status != "Aprobado / Pass" {
		t.Fatal("not saved")
	}
}

func TestRunTestsRequiresFreshJUnit(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "zoem/.junit.xml", "<testsuite/>")
	_, err := RunTests(root, TestsConfig{Command: "true", JUnit: "zoem/.junit.xml"}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "el comando no generó") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, "zoem/.junit.xml")); err == nil {
		t.Fatal("stale junit must be deleted")
	}
}

func TestRunTestsWritesJUnit(t *testing.T) {
	root := t.TempDir()
	path, err := RunTests(root, TestsConfig{Command: "mkdir -p zoem && echo '<testsuite/>' > zoem/.junit.xml; exit 1", JUnit: "zoem/.junit.xml"}, &strings.Builder{})
	if err != nil || path != filepath.Join(root, "zoem/.junit.xml") {
		t.Fatalf("path=%s err=%v", path, err)
	}
}

func TestRunTestsMissingConfig(t *testing.T) {
	_, err := RunTests(t.TempDir(), TestsConfig{}, &strings.Builder{})
	if err == nil || !strings.Contains(err.Error(), "falta pruebas.comando") {
		t.Fatal(err)
	}
}

func TestRecordPassPlusSkipIsBlocked(t *testing.T) {
	p := resultsProject(t)
	RecordResults(p, []Case{{Name: "TestTC_FUN_001_B_1", Status: "pass"}, {Name: "TestTC_FUN_001_B_2", Status: "skip"}}, "junit:x", fixedNow)
	if p.Results["TC-FUN-001-B"].Status != "Bloqueado" {
		t.Fatalf("%+v", p.Results["TC-FUN-001-B"])
	}
}

func TestRecordMissingResetsStalePass(t *testing.T) {
	p := resultsProject(t)
	p.Results["TC-FUN-001-D"] = Result{Status: "Aprobado / Pass", Source: "junit:viejo"}
	RecordResults(p, nil, "junit:x", fixedNow)
	if r := p.Results["TC-FUN-001-D"]; r.Status != "Pendiente" || r.Actual != "sin testcase en el JUnit" || r.Source != "junit:x" {
		t.Fatalf("%+v", r)
	}
}
