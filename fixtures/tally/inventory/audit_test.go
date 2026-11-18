package inventory

import (
	"strings"
	"testing"

	"example.com/tally/stock"
)

func TestAuditComparesOnlyCountedItems(t *testing.T) {
	s := stock.New()
	s.Add("apple", 4)
	s.Add("pear", 3)
	s.Add("plum", 2)
	input := "name,qty\npear,3\n\"lime, green\",1\napple,0\n"
	var output strings.Builder
	if err := Audit(s, strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}
	want := "name,on_hand,counted,status\npear,3,3,match\n\"lime, green\",0,1,surplus\napple,4,0,short\n"
	if got := output.String(); got != want {
		t.Fatalf("audit = %q, want %q", got, want)
	}
	if s.Count("apple") != 4 || s.Count("lime, green") != 0 {
		t.Fatal("audit changed stock")
	}
}

func TestAuditRejectsDuplicateWithoutPartialReport(t *testing.T) {
	input := "name,qty\npear,4\napple,3\npear,5\n"
	var output strings.Builder
	if err := Audit(stock.New(), strings.NewReader(input), &output); err == nil {
		t.Error("accepted two counts for pear")
	}
	if output.Len() != 0 {
		t.Errorf("wrote partial report %q", output.String())
	}
}
