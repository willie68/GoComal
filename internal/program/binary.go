package program

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ccml ist die binäre Programmdatei. Der Speicher bleibt Text:
// jede Zeile liegt als Nummer und Quelltext vor.

const (
	binaryMagic   = "CCML"
	binaryVersion = 1
	maxLineBytes  = 1024 * 1024
)

// IsBinaryPath erkennt die Endung .ccml.
func IsBinaryPath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".ccml")
}

// EncodeBinary schreibt die Zeilen als ccml-Datei.
func EncodeBinary(lines []Line) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString(binaryMagic)
	b.WriteByte(binaryVersion)
	if len(lines) > 9999 {
		return nil, fmt.Errorf("zu viele Zeilen")
	}
	var hdr [2]byte
	binary.BigEndian.PutUint16(hdr[:], uint16(len(lines)))
	b.Write(hdr[:])
	for _, ln := range lines {
		if ln.Number < 1 || ln.Number > 9999 {
			return nil, fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
		}
		src := []byte(ln.Source)
		if len(src) == 0 || len(src) > maxLineBytes {
			return nil, fmt.Errorf("Zeile %d: ungültige Länge", ln.Number)
		}
		var num [2]byte
		binary.BigEndian.PutUint16(num[:], uint16(ln.Number))
		b.Write(num[:])
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(src)))
		b.Write(n[:])
		b.Write(src)
	}
	return b.Bytes(), nil
}

// DecodeBinary liest eine ccml-Datei zurück in Quellzeilen.
func DecodeBinary(data []byte) ([]Line, error) {
	if len(data) < 7 || string(data[:4]) != binaryMagic {
		return nil, fmt.Errorf("keine ccml-Datei")
	}
	if data[4] != binaryVersion {
		return nil, fmt.Errorf("ccml-Version %d wird nicht unterstützt", data[4])
	}
	count := int(binary.BigEndian.Uint16(data[5:7]))
	rest := data[7:]
	lines := make([]Line, 0, count)
	seen := map[int]struct{}{}
	for i := 0; i < count; i++ {
		if len(rest) < 6 {
			return nil, fmt.Errorf("ccml-Datei ist unvollständig")
		}
		num := int(binary.BigEndian.Uint16(rest[:2]))
		n := int(binary.BigEndian.Uint32(rest[2:6]))
		rest = rest[6:]
		if num < 1 || num > 9999 {
			return nil, fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
		}
		if _, ok := seen[num]; ok {
			return nil, fmt.Errorf("Zeile %d kommt doppelt vor", num)
		}
		if n <= 0 || n > maxLineBytes || n > len(rest) {
			return nil, fmt.Errorf("ccml-Datei ist unvollständig")
		}
		seen[num] = struct{}{}
		lines = append(lines, Line{Number: num, Source: string(rest[:n])})
		rest = rest[n:]
	}
	if len(rest) != 0 {
		return nil, fmt.Errorf("ccml-Datei ist unvollständig")
	}
	return lines, nil
}

// ReadBinary liest eine ccml-Datei.
func ReadBinary(path string) ([]Line, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("Datei %s: %w", path, err)
	}
	lines, err := DecodeBinary(b)
	if err != nil {
		return nil, fmt.Errorf("Datei %s: %w", path, err)
	}
	return lines, nil
}

// WriteBinary schreibt eine ccml-Datei.
func WriteBinary(path string, lines []Line) error {
	b, err := EncodeBinary(lines)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return fmt.Errorf("Datei %s: %w", path, err)
	}
	return nil
}
