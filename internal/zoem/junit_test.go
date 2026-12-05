package zoem

import (
	"strings"
	"testing"
)

func TestCaseID(t *testing.T) {
	cases := map[string]string{
		"TestTC_FUN_001_A_login": "TC-FUN-001-A",
		"test_tc_fun_001_a":      "TC-FUN-001-A",
		"TC-NFR-002-B: tls":      "TC-NFR-002-B",
		"TestTC_INT_010_AB":      "TC-INT-010-AB",
		"TestTCFUN001Alogin":     "",
		"TestLogin":              "",
	}
	for in, want := range cases {
		got, ok := CaseID(in)
		if (want == "") == ok || got != want {
			t.Errorf("CaseID(%q) = %q,%v want %q", in, got, ok, want)
		}
	}
}

func TestParseJUnitNested(t *testing.T) {
	xml := `<testsuites><testsuite name="a"><testsuite name="b">
<testcase name="TestTC_FUN_001_A_ok" classname="pkg"/>
<testcase name="TestTC_FUN_001_B_bad" classname="pkg"><failure message="boom">trace</failure></testcase>
<testcase name="TestTC_FUN_001_C_skip" classname="pkg"><skipped/></testcase>
</testsuite></testsuite></testsuites>`
	cs, err := ParseJUnit(strings.NewReader(xml))
	if err != nil || len(cs) != 3 {
		t.Fatalf("err=%v cases=%+v", err, cs)
	}
	if cs[0].Status != "pass" || cs[1].Status != "fail" || cs[1].Message != "boom" || cs[2].Status != "skip" {
		t.Fatalf("%+v", cs)
	}
}

func TestParseJUnitSingleSuiteRoot(t *testing.T) {
	xml := `<?xml version="1.0"?><testsuite name="pytest"><testcase classname="tests.test_login" name="test_tc_fun_001_a"><error message="err"/></testcase></testsuite>`
	cs, err := ParseJUnit(strings.NewReader(xml))
	if err != nil || len(cs) != 1 || cs[0].Status != "fail" {
		t.Fatalf("err=%v %+v", err, cs)
	}
}

func TestParseJUnitTestsuitesInsideTestsuites(t *testing.T) {
	xml := `<testsuites><testsuites><testsuite><testcase name="TestTC_FUN_001_A"><failure message="x"/></testcase></testsuite></testsuites></testsuites>`
	cs, err := ParseJUnit(strings.NewReader(xml))
	if err != nil || len(cs) != 1 || cs[0].Status != "fail" {
		t.Fatalf("err=%v %+v", err, cs)
	}
}
