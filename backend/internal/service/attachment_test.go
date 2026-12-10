package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidatePDF(t *testing.T) {
	tests := []struct {
		name      string
		filename  string
		content   []byte
		wantValid bool
	}{
		{name: "valid PDF", filename: "medical.pdf", content: []byte("%PDF-1.7\ncontent"), wantValid: true},
		{name: "wrong extension", filename: "medical.jpg", content: []byte("%PDF-1.7\ncontent")},
		{name: "wrong magic bytes", filename: "medical.pdf", content: []byte("not a PDF")},
		{name: "incomplete PDF header", filename: "medical.pdf", content: []byte("%PDF")},
		{name: "empty file", filename: "medical.pdf", content: nil},
		{name: "oversized file", filename: "medical.pdf", content: append([]byte("%PDF"), make([]byte, MaxPDFSize-3)...)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidatePDF(tt.filename, tt.content)
			if (err == nil) != tt.wantValid {
				t.Fatalf("ValidatePDF() error = %v, wantValid=%v", err, tt.wantValid)
			}
		})
	}
}

func TestStorePDFUsesRandomNameAndCanBeRemoved(t *testing.T) {
	dir := t.TempDir()
	content := []byte("%PDF-1.7\ncontent")
	first, err := StorePDF(dir, "..\\medical.pdf", content)
	if err != nil {
		t.Fatalf("StorePDF() error = %v", err)
	}
	second, err := StorePDF(dir, "medical.pdf", content)
	if err != nil {
		t.Fatalf("StorePDF() second error = %v", err)
	}
	if first.Path == second.Path || filepath.Base(first.Path) == "medical.pdf" {
		t.Fatalf("attachment paths are not randomized: %q, %q", first.Path, second.Path)
	}
	if first.Name != "medical.pdf" || first.Size != int64(len(content)) {
		t.Fatalf("stored metadata = %+v", first)
	}
	if err := RemoveAttachment(first.Path); err != nil {
		t.Fatalf("RemoveAttachment() error = %v", err)
	}
	if _, err := os.Stat(first.Path); !os.IsNotExist(err) {
		t.Fatalf("attachment still exists after removal: %v", err)
	}
	if err := RemoveAttachment(first.Path); err != nil {
		t.Fatalf("RemoveAttachment() should ignore missing file: %v", err)
	}
}
