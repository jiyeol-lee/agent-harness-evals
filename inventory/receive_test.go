package inventory

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"example.com/tally/stock"
)

func TestReceiptGroupsByFirstAppearance(t *testing.T) {
	s := stock.New()
	s.Add("apple", 3)
	input := "name,qty\n\"pear, red\",4\napple,2\n\"pear, red\",1\n"
	receipt, err := Receive(s, strings.NewReader(input))
	if err != nil {
		t.Fatal(err)
	}
	var output strings.Builder
	if err := receipt.WriteCSV(&output); err != nil {
		t.Fatal(err)
	}
	want := "name,received,on_hand\n\"pear, red\",5,5\napple,2,5\n"
	if got := output.String(); got != want {
		t.Fatalf("receipt = %q, want %q", got, want)
	}
}

func TestRejectWholeShipment(t *testing.T) {
	max := strconv.Itoa(math.MaxInt)
	for _, tail := range []string{
		"plum,zero",
		"plum,0",
		"plum,-1",
		"pear," + max,
		"apple," + max,
	} {
		t.Run(tail, func(t *testing.T) {
			s := stock.New()
			s.Add("pear", 1)
			_, err := Receive(s, strings.NewReader("name,qty\napple,2\n"+tail+"\n"))
			if err == nil {
				t.Fatal("accepted invalid shipment")
			}
			if s.Count("apple") != 0 || s.Count("pear") != 1 || s.Count("plum") != 0 {
				t.Fatal("rejected shipment changed stock")
			}
		})
	}
}
