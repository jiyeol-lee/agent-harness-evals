package main

import (
	"fmt"
	"io"
	"os"

	"example.com/tally/inventory"
	"example.com/tally/stock"
)

func runSheet(file string, s *stock.Stock, cmd string, args []string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: %s FILE", cmd)
	}
	input, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer input.Close()
	if cmd == "audit" {
		if err := inventory.Audit(s, input, out); err != nil {
			return fmt.Errorf("audit %s: %w", args[0], err)
		}
		return nil
	}

	receipt, err := inventory.Receive(s, input)
	if err != nil {
		return fmt.Errorf("receive %s: %w", args[0], err)
	}
	if err := s.Save(file); err != nil {
		return err
	}
	if err := receipt.WriteCSV(out); err != nil {
		return fmt.Errorf("stock saved but receipt failed: %w", err)
	}
	return nil
}
