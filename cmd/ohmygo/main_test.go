package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestScaffoldAuditEndToEnd(t *testing.T) {
	dir := t.TempDir()
	for _, kind := range []string{"cli", "lib", "service", "workspace"} {
		var out, errb bytes.Buffer
		if code := run([]string{"new", kind, "demo-" + kind, "--cwd", dir}, &out, &errb); code != 0 {
			t.Fatalf("new %s: code %d: %s", kind, code, errb.String())
		}
		out.Reset()
		if code := run([]string{"audit", "--cwd", dir + "/demo-" + kind}, &out, &errb); code != 0 {
			t.Fatalf("audit %s: code %d: %s", kind, code, out.String())
		}
	}
}

func TestUnknownCommandAndHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if run([]string{"bogus"}, &out, &errb) != 2 {
		t.Fatal("unknown command must exit 2")
	}
	out.Reset()
	if run([]string{"help"}, &out, &errb) != 0 || !strings.Contains(out.String(), "Usage:") {
		t.Fatal("help must print usage")
	}
}
