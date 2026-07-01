package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()

	original := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}

	os.Stdout = w
	fn()
	_ = w.Close()
	os.Stdout = original

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}

	return string(out)
}

func TestMainOutput(t *testing.T) {
	out := captureStdout(t, main)

	if !strings.Contains(out, "Exemplo de uso do go-cnpj") {
		t.Fatalf("expected header in output, got: %s", out)
	}
	if !strings.Contains(out, "Validacao") {
		t.Fatalf("expected validation section in output, got: %s", out)
	}
	if !strings.Contains(out, "->") {
		t.Fatalf("expected validation rows in output, got: %s", out)
	}
}
