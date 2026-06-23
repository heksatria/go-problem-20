package main

import (
	"errors"
	"fmt"
)

func calculate(a, b float64, op string) (float64, string, error) {
	switch op {
	case "+":
		return a + b, "Penjumlahan berhasil", nil
	case "-":
		return a - b, "Pengurangan berhasil", nil
	case "x":
		return a * b, "Perkalian berhasil", nil
	case ":":
		if b == 0 {
			return 0, "", errors.New("tidak boleh bagi dengan nol")
		}
		return a / b, "Pembagian berhasil", nil
	default:
		return 0, "", errors.New("operator tidak dikenal")
	}
}

func tampil(a, b float64, op string) {
	hasil, penjelasan, err := calculate(a, b, op)
	if err != nil {
		fmt.Printf("%.0f %s %.0f = error: %v\n", a, op, b, err)
	} else {
		fmt.Printf("%.0f %s %.0f = %.2f | %s\n", a, op, b, hasil, penjelasan)
	}
}

func problem06() {
	tampil(15, 5, "+")
	tampil(15, 0, ":")
	tampil(15, 5, "x")
}