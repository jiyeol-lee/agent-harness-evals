package sheet

import (
	"slices"
	"strings"
	"testing"
)

func TestRead(t *testing.T) {
	got, err := Read(strings.NewReader("name,qty\r\n\"pear, red\",0\r\n\r\napple,12\r\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []Row{{2, "pear, red", 0}, {4, "apple", 12}}
	if !slices.Equal(got, want) {
		t.Fatalf("Read = %v, want %v", got, want)
	}
}

func TestRejectInvalidSheet(t *testing.T) {
	for _, input := range []string{
		"",
		"qty,name\napple,1\n",
		"name,qty\n",
		"name,qty\napple,1\npear\n",
		"name,qty\napple,1,2\n",
		"name,qty\n\"apple,1\n",
		"name,qty\n,2\n",
		"name,qty\n   ,2\n",
		"name,qty\n\xff,2\n",
		"name,qty\napple,1.5\n",
		"name,qty\npear,-1\n",
		"name,qty\npear,999999999999999999999\n",
	} {
		if _, err := Read(strings.NewReader(input)); err == nil {
			t.Errorf("accepted invalid sheet %q", input)
		}
	}
}
