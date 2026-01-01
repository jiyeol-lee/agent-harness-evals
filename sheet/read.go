// Package sheet reads the shared name,qty format for deliveries and shelf counts.
package sheet

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Row struct {
	Line int
	Name string
	Qty  int
}

func Read(r io.Reader) ([]Row, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = 2
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("expected name,qty header: %w", err)
	}
	if header[0] != "name" || header[1] != "qty" {
		return nil, errors.New("expected name,qty header")
	}
	var rows []Row
	for {
		fields, err := reader.Read()
		if err == io.EOF {
			if len(rows) == 0 {
				return nil, errors.New("no items after name,qty header")
			}
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		line, _ := reader.FieldPos(0)
		if strings.TrimSpace(fields[0]) == "" || !utf8.ValidString(fields[0]) {
			return nil, fmt.Errorf("line %d: expected a nonblank UTF-8 item name", line)
		}
		qty, err := strconv.Atoi(fields[1])
		if err != nil || qty < 0 {
			return nil, fmt.Errorf("line %d: expected a nonnegative integer, got %q", line, fields[1])
		}
		rows = append(rows, Row{Line: line, Name: fields[0], Qty: qty})
	}
}
