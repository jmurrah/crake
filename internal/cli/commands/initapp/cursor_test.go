package initapp

import (
	"os"
	"testing"
)

func TestFormCursor(t *testing.T) {
	output, err := os.CreateTemp(t.TempDir(), "cursor")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	cursor := &formCursor{File: output}
	if err := cursor.hide(); err != nil {
		t.Fatal(err)
	}
	if err := cursor.hide(); err != nil {
		t.Fatal(err)
	}
	if _, err := cursor.Write([]byte("option" + showTerminalCursor + querySyncOutput + queryUnicodeMode)); err != nil {
		t.Fatal(err)
	}
	cursor.restore()
	cursor.restore()
	data, err := os.ReadFile(output.Name())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := string(data), hideTerminalCursor+"option"+hideTerminalCursor+showTerminalCursor; got != want {
		t.Fatalf("cursor output = %q, want %q", got, want)
	}
}
