// Package stock tracks how many units of each item are on hand.
package stock

import "errors"

// ErrUnknownItem is returned when an item has never been stocked.
var ErrUnknownItem = errors.New("unknown item")

// ErrInsufficientStock is returned when a removal exceeds the units on hand.
var ErrInsufficientStock = errors.New("insufficient stock")

// Stock maps item names to the units on hand.
type Stock struct {
	qty map[string]int
}

// New returns an empty Stock.
func New() *Stock {
	return &Stock{qty: map[string]int{}}
}

// Add puts qty units of name into stock.
func (s *Stock) Add(name string, qty int) {
	s.qty[name] += qty
}

// Remove takes qty units of name out of stock, or returns an error and leaves
// s unchanged.
func (s *Stock) Remove(name string, qty int) error {
	onHand, ok := s.qty[name]
	if !ok {
		return ErrUnknownItem
	}
	if qty > onHand {
		return ErrInsufficientStock
	}
	s.qty[name] -= qty
	return nil
}

// Count returns the units of name on hand, or 0 for an unknown item.
func (s *Stock) Count(name string) int {
	return s.qty[name]
}
