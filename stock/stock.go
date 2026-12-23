// Package stock tracks how many units of each item are on hand.
package stock

import "errors"

var (
	// ErrUnknownItem is returned when an item has never been stocked.
	ErrUnknownItem = errors.New("unknown item")
	// ErrInsufficientStock is returned when a removal exceeds the units on hand.
	ErrInsufficientStock = errors.New("insufficient stock")
)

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

// Remove takes qty units of name out of stock. It changes nothing and returns
// ErrInsufficientStock when fewer than qty units are on hand.
func (s *Stock) Remove(name string, qty int) error {
	have, ok := s.qty[name]
	if !ok {
		return ErrUnknownItem
	}
	if qty > have {
		return ErrInsufficientStock
	}
	s.qty[name] = have - qty
	return nil
}

// Count returns the units of name on hand, or 0 for an unknown item.
func (s *Stock) Count(name string) int {
	return s.qty[name]
}
