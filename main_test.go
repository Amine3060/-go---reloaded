package main

import "testing"

func TestConvertHex(t *testing.T) {
	result := convertHex("1E")

	if result != "30" {
		t.Errorf("Attendu 30, obtenu %s", result)
	}
}
