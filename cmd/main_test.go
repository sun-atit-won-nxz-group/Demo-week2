package main_test

import (
	main "demo-week2/cmd"
	"testing"
)

func TestSumnNumber(t *testing.T) {
	// result := SumNumber(10, 20)
	// expected := 30

	// if result != expected {
	// 	t.Errorf("expected %v, but got %v", expected, result)
	// }

	tt := []struct {
		Name     string
		x        int
		y        int
		Expected int
	}{
		{"case 1", 10, 20, 35},
		{"case 2", 10, 30, 40},
	}

	for _, d := range tt {
		t.Run(d.Name, func(t *testing.T) {
			result := main.SumNumber(d.x, d.y)
			if result != d.Expected {
				t.Errorf("expected %v, but got %v", d.Expected, result)
			}
		})
	}

	// if diff := cmp.Diff(expected, result); diff != "" {
	// 	t.Errorf("expected %v, but got %v", expected, result)
	// }
}
