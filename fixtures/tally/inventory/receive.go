// Package inventory processes shipments and physical counts against stock.
package inventory

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"

	"example.com/tally/sheet"
	"example.com/tally/stock"
)

type Receipt []Delivery

type Delivery struct {
	Name     string
	Received int
	OnHand   int
}

// Receive applies the entire shipment or leaves s unchanged. Repeated items
// share a receipt line in order of first appearance.
func Receive(s *stock.Stock, r io.Reader) (Receipt, error) {
	rows, err := sheet.Read(r)
	if err != nil {
		return nil, err
	}
	positions := make(map[string]int)
	var receipt Receipt
	for _, row := range rows {
		if row.Qty == 0 {
			return nil, fmt.Errorf("line %d: shipment quantity must be positive", row.Line)
		}
		i, found := positions[row.Name]
		if !found {
			i = len(receipt)
			positions[row.Name] = i
			receipt = append(receipt, Delivery{Name: row.Name, OnHand: s.Count(row.Name)})
		}
		item := &receipt[i]
		if item.Received > math.MaxInt-row.Qty || item.OnHand > math.MaxInt-row.Qty {
			return nil, fmt.Errorf("line %d: quantity overflow for %q", row.Line, row.Name)
		}
		item.Received += row.Qty
		item.OnHand += row.Qty
	}
	for _, item := range receipt {
		s.Add(item.Name, item.Received)
	}
	return receipt, nil
}

func (receipt Receipt) WriteCSV(w io.Writer) error {
	records := [][]string{{"name", "received", "on_hand"}}
	for _, item := range receipt {
		records = append(records, []string{item.Name, strconv.Itoa(item.Received), strconv.Itoa(item.OnHand)})
	}
	return csv.NewWriter(w).WriteAll(records)
}
