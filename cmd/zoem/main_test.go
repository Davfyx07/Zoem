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
