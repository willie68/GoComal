package program

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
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
	return decodeBinary(bytes.NewReader(data))
}

func decodeBinary(r io.Reader) ([]Line, error) {
	// Vorzeitiges Dateiende ist ein Formatfehler; andere Lesefehler bleiben sichtbar.
	read := func(dst []byte, msg string) error {
		_, err := io.ReadFull(r, dst)
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			return fmt.Errorf("%s", msg)
		}
		return err
	}
	var header [7]byte
	if err := read(header[:], "keine ccml-Datei"); err != nil {
		return nil, err
	}
	if string(header[:4]) != binaryMagic {
		return nil, fmt.Errorf("keine ccml-Datei")
	}
	if header[4] != binaryVersion {
		return nil, fmt.Errorf("ccml-Version %d wird nicht unterstützt", header[4])
	}
	count := int(binary.BigEndian.Uint16(header[5:]))
	if count > 9999 {
		return nil, fmt.Errorf("zu viele Zeilen")
	}
	lines := make([]Line, 0, count)
	seen := map[int]struct{}{}
	var record [6]byte
	var buf []byte
	for i := 0; i < count; i++ {
		if err := read(record[:], "ccml-Datei ist unvollständig"); err != nil {
			return nil, err
		}
		num := int(binary.BigEndian.Uint16(record[:2]))
		n := int(binary.BigEndian.Uint32(record[2:]))
		if num < 1 || num > 9999 {
			return nil, fmt.Errorf("Zeilennummer muss zwischen 1 und 9999 liegen")
		}
		if _, ok := seen[num]; ok {
			return nil, fmt.Errorf("Zeile %d kommt doppelt vor", num)
		}
		if n <= 0 || n > maxLineBytes {
			return nil, fmt.Errorf("ccml-Datei ist unvollständig")
		}
		if cap(buf) < n {
			buf = make([]byte, n)
		}
		if err := read(buf[:n], "ccml-Datei ist unvollständig"); err != nil {
			return nil, err
		}
		seen[num] = struct{}{}
		lines = append(lines, Line{Number: num, Source: string(buf[:n])})
	}
	if _, err := io.ReadFull(r, record[:1]); err != io.EOF {
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("ccml-Datei enthält zusätzliche Daten")
	}
	return lines, nil
}

// ReadBinary liest eine ccml-Datei.
func ReadBinary(path string) ([]Line, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("Datei %s: %w", path, err)
	}
	defer f.Close()
	lines, err := decodeBinary(bufio.NewReader(f))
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
