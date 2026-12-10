package service

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const MaxPDFSize int64 = 2 * 1024 * 1024

var ErrInvalidPDF = errors.New("lampiran harus berupa PDF valid maksimal 2 MB")

type StoredAttachment struct {
	Path string
	Name string
	Size int64
}

func ValidatePDF(originalName string, content []byte) error {
	if int64(len(content)) == 0 || int64(len(content)) > MaxPDFSize {
		return ErrInvalidPDF
	}
	if !strings.EqualFold(filepath.Ext(strings.ReplaceAll(originalName, `\`, `/`)), ".pdf") {
		return ErrInvalidPDF
	}
	if !bytes.HasPrefix(content, []byte("%PDF-")) {
		return ErrInvalidPDF
	}
	return nil
}

func StorePDF(uploadDir, originalName string, content []byte) (StoredAttachment, error) {
	if err := ValidatePDF(originalName, content); err != nil {
		return StoredAttachment{}, err
	}
	randomName := make([]byte, 16)
	if _, err := rand.Read(randomName); err != nil {
		return StoredAttachment{}, fmt.Errorf("generate attachment name: %w", err)
	}
	filename := hex.EncodeToString(randomName) + ".pdf"
	if err := os.MkdirAll(uploadDir, 0700); err != nil {
		return StoredAttachment{}, fmt.Errorf("create upload directory: %w", err)
	}
	path := filepath.Join(uploadDir, filename)
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return StoredAttachment{}, fmt.Errorf("create attachment file: %w", err)
	}
	if _, err := file.Write(content); err != nil {
		file.Close()
		os.Remove(path)
		return StoredAttachment{}, fmt.Errorf("write attachment: %w", err)
	}
	if err := file.Close(); err != nil {
		os.Remove(path)
		return StoredAttachment{}, fmt.Errorf("close attachment file: %w", err)
	}

	name := filepath.Base(strings.ReplaceAll(originalName, `\`, `/`))
	return StoredAttachment{Path: path, Name: name, Size: int64(len(content))}, nil
}

func RemoveAttachment(path string) error {
	if path == "" {
		return nil
	}
	err := os.Remove(path)
	if os.IsNotExist(err) {
		return nil
	}
	return err
}
