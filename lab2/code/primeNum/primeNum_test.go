package primenum

import "testing"

func TestCheckNumRec(t *testing.T) {
	inputs := []int{1, 2, 3, 5, 7, 9, 11, 13, 15, 19, 20}
	expected := []bool{false, true, true, true, true, false, true, true, false, true, false}
	for i := 0; i < len(inputs); i++ {
		if CheckNumRec(inputs[i]) != expected[i] {
			t.Errorf("Wrong output with num %d", inputs[i])
		}
	}
}

func TestCheckNumNonRec(t *testing.T) {
	inputs := []int{1, 2, 3, 5, 7, 9, 11, 13, 15, 19, 20}
	expected := []bool{false, true, true, true, true, false, true, true, false, true, false}
	for i := 0; i < len(inputs); i++ {
		if CheckNumNonRec(inputs[i]) != expected[i] {
			t.Errorf("Wrong output with num %d", inputs[i])
		}
	}
}
