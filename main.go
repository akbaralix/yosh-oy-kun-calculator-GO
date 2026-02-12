package main

import (
	"fmt"
	"time"
)

func main() {
	var name string
	var years, oy, kun int

	fmt.Println("Ismingizni kiriting:")
	fmt.Scan(&name)

	fmt.Println("Tug'ilgan yilingizni kiriting:")
	fmt.Scan(&years)

	fmt.Println("Tug'ilgan oyingiz (1-12):")
	fmt.Scan(&oy)

	fmt.Println("Tug'ilgan kuningizni kiriting:")
	fmt.Scan(&kun)

	hozir := time.Now()
	hozirgiYil := hozir.Year()
	hozirgiOY := int(hozir.Month())
	hozirgiKun := hozir.Day()

	yoshYil := hozirgiYil - years
	if hozirgiOY < oy || (hozirgiOY == oy && hozirgiKun < kun) {
		yoshYil--
	}

	oylar := hozirgiOY - oy
	if hozirgiKun < kun {
		oylar--
	}
	if oylar < 0 {
		oylar += 12
	}

	kunlar := hozirgiKun - kun
	if kunlar < 0 {
		oldingiOy := hozir.AddDate(0, -1, 0)
		kunlar += daysInMonth(oldingiOy.Year(), int(oldingiOy.Month()))
	}

	totalDays := yoshYil*365 + oylar*30 + kunlar

	fmt.Printf("%s, siz hozir %d yosh, %d oy, %d kunliksiz\n", name, yoshYil, oylar, kunlar)
	fmt.Printf("Jami kunlarda: %d kun\n", totalDays)
}

func daysInMonth(year int, month int) int {
	t := time.Date(year, time.Month(month+1), 0, 0, 0, 0, 0, time.UTC)
	return t.Day()
}
