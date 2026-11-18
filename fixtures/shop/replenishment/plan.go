// Package replenishment plans supplier deliveries from the warehouse's stock.
package replenishment

import (
	"fmt"
	"math"

	"example.com/shop/stock"
	"example.com/shop/supplier"
)

type Line struct {
	Supplier string
	Item     string
	OnHand   int
	Target   int
	PackSize int
	Packs    int
	Units    int
}

// Plan recommends whole packs for items at or below their reorder point.
// Missing items start at zero; negative counts represent outstanding demand.
func Plan(st *stock.Stock, catalog supplier.Catalog, name string) ([]Line, error) {
	products, err := catalog.Products(name)
	if err != nil {
		return nil, err
	}
	counts := st.Items()
	var lines []Line
	for _, p := range products {
		onHand := counts[p.Item]
		if onHand > p.ReorderAt {
			continue
		}
		if onHand < p.Target-math.MaxInt {
			return nil, fmt.Errorf("%s: shortage exceeds quantity limit", p.Item)
		}
		shortage := p.Target - onHand
		packs := 1 + (shortage-1)/p.PackSize
		if packs > math.MaxInt/p.PackSize {
			return nil, fmt.Errorf("%s: whole packs exceed quantity limit", p.Item)
		}
		lines = append(lines, Line{
			Supplier: p.Supplier,
			Item:     p.Item,
			OnHand:   onHand,
			Target:   p.Target,
			PackSize: p.PackSize,
			Packs:    packs,
			Units:    packs * p.PackSize,
		})
	}
	return lines, nil
}
