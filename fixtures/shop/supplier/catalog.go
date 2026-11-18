// Package supplier reads the warehouse's replenishment rules.
package supplier

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

var ErrUnknownSupplier = errors.New("unknown supplier")

type Product struct {
	Supplier  string
	Item      string
	PackSize  int
	ReorderAt int
	Target    int
}

type Catalog struct {
	products []Product
}

// ReadCatalog accepts one supply rule per item, even across suppliers.
func ReadCatalog(r io.Reader) (Catalog, error) {
	reader := csv.NewReader(r)
	header, err := reader.Read()
	if err != nil {
		return Catalog{}, fmt.Errorf("read catalog header: %w", err)
	}
	want := []string{"supplier", "item", "pack_size", "reorder_at", "target"}
	if !slices.Equal(header, want) {
		return Catalog{}, fmt.Errorf("expected catalog header %s", strings.Join(want, ","))
	}

	var products []Product
	seen := make(map[string]bool)
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return Catalog{}, err
		}
		line, _ := reader.FieldPos(0)
		product, err := parseProduct(row)
		if err != nil {
			return Catalog{}, fmt.Errorf("line %d: %w", line, err)
		}
		if seen[product.Item] {
			return Catalog{}, fmt.Errorf("line %d: duplicate item %q", line, product.Item)
		}
		seen[product.Item] = true
		products = append(products, product)
	}
	slices.SortFunc(products, func(a, b Product) int {
		if a.Supplier != b.Supplier {
			return strings.Compare(a.Supplier, b.Supplier)
		}
		return strings.Compare(a.Item, b.Item)
	})
	return Catalog{products: products}, nil
}

func parseProduct(row []string) (Product, error) {
	p := Product{Supplier: strings.TrimSpace(row[0]), Item: strings.TrimSpace(row[1])}
	if p.Supplier == "" || p.Item == "" {
		return Product{}, errors.New("supplier and item are required")
	}
	var err error
	p.PackSize, err = strconv.Atoi(row[2])
	if err != nil || p.PackSize <= 0 {
		return Product{}, errors.New("pack_size must be a positive integer")
	}
	p.ReorderAt, err = strconv.Atoi(row[3])
	if err != nil || p.ReorderAt < 0 {
		return Product{}, errors.New("reorder_at must be a nonnegative integer")
	}
	p.Target, err = strconv.Atoi(row[4])
	if err != nil || p.Target <= p.ReorderAt {
		return Product{}, errors.New("target must be an integer above reorder_at")
	}
	return p, nil
}

// Products returns a copy ordered by supplier and item. An empty name selects all suppliers.
func (c Catalog) Products(name string) ([]Product, error) {
	if name == "" {
		return slices.Clone(c.products), nil
	}
	var products []Product
	for _, p := range c.products {
		if p.Supplier == name {
			products = append(products, p)
		}
	}
	if len(products) == 0 {
		return nil, fmt.Errorf("%w: %q", ErrUnknownSupplier, name)
	}
	return products, nil
}
