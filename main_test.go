package main

import "testing"

func TestConvertHex(t *testing.T) {
	result := convertHex("1E")

	if result != "30" {
		t.Errorf("Attendu 30, obtenu %s", result)
	}
}

func TestConvertBin(t *testing.T) {
	result := convertBin("10")

	if result != "2" {
		t.Errorf("Attendu 2, obtenu %s", result)
	}
}

func TestProcessUp(t *testing.T) {
	result := processUp("go (up)!")

	if result != "GO!" {
		t.Errorf("Attendu GO!, obtenu %s", result)
	}
}
