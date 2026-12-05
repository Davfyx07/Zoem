package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunNoArgsPrintsUsage(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errb.String(), "uso: zoem <comando>") {
		t.Fatal(errb.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run([]string{"volar"}, &out, &errb); code != 2 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(errb.String(), `comando desconocido: "volar"`) {
		t.Fatal(errb.String())
	}
}

func TestRunHelp(t *testing.T) {
	for _, arg := range []string{"--help", "-h", "ayuda"} {
		var out, errb bytes.Buffer
		if code := run([]string{arg}, &out, &errb); code != 0 || !strings.Contains(out.String(), "uso: zoem <comando>") {
			t.Fatalf("%s: code=%d out=%q", arg, code, out.String())
		}
	}
}
