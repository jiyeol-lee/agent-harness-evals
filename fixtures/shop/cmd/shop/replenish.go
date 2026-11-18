package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"example.com/shop/replenishment"
	"example.com/shop/supplier"
)

func replenish(file string, args []string, out io.Writer) error {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("usage: replenish CSV [SUPPLIER]")
	}
	var name string
	if len(args) == 2 {
		name = args[1]
	}
	st, err := load(file)
	if err != nil {
		return err
	}
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	catalog, err := supplier.ReadCatalog(f)
	if err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	lines, err := replenishment.Plan(st, catalog, name)
	if err != nil {
		return err
	}

	w := csv.NewWriter(out)
	if err := w.Write([]string{"supplier", "item", "on_hand", "target", "pack_size", "packs", "units"}); err != nil {
		return err
	}
	for _, line := range lines {
		err := w.Write([]string{
			line.Supplier, line.Item, strconv.Itoa(line.OnHand), strconv.Itoa(line.Target),
			strconv.Itoa(line.PackSize), strconv.Itoa(line.Packs), strconv.Itoa(line.Units),
		})
		if err != nil {
			return err
		}
	}
	w.Flush()
	return w.Error()
}
