package inventory

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"

	"example.com/tally/sheet"
	"example.com/tally/stock"
)

// Audit compares only items on the sheet. An omitted item wasn't counted,
// while a zero means the shelf was empty.
func Audit(s *stock.Stock, r io.Reader, w io.Writer) error {
	rows, err := sheet.Read(r)
	if err != nil {
		return err
	}
	seen := make(map[string]int)
	records := [][]string{{"name", "on_hand", "counted", "status"}}
	for _, row := range rows {
		if first, ok := seen[row.Name]; ok {
			return fmt.Errorf("line %d: %q already counted on line %d", row.Line, row.Name, first)
		}
		seen[row.Name] = row.Line
		onHand := s.Count(row.Name)
		status := "match"
		if row.Qty < onHand {
			status = "short"
		} else if row.Qty > onHand {
			status = "surplus"
		}
		records = append(records, []string{row.Name, strconv.Itoa(onHand), strconv.Itoa(row.Qty), status})
	}
	return csv.NewWriter(w).WriteAll(records)
}
