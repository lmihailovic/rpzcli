package main

import (
	"flag"
	"net/http"
	"strings"
)

func main() {
	url := flag.String("url", "https://servis.raf.edu.rs/rasporedi", "url to check")
	examType := flag.String("examType", "midterm", "final or midterm")
	examOrder := flag.Int("examOrder", 1, "exam order")
	academicYear := flag.String("academicYear", "2025/2026", "academic year")

	flag.Parse()

	var finalExamYearPath string
	var midtermExamYearPath string

	var examTypePath string
	var examOrderPath string

	if *examType == "midterm" {
		examTypePath = "kolokvijumske-nedelje"

		// format: 2025-2026
		midtermExamYearPath = strings.Replace(*academicYear, "/", "-", 1)

		switch *examOrder {
		case 1:
			examOrderPath = "i-kolokvijumska-nedelja-" + midtermExamYearPath
		case 2:
			examOrderPath = "ii-kolokvijumska-nedelja-" + midtermExamYearPath
		case 3:
			examOrderPath = "iii-kolokvijumska-nedelja-" + midtermExamYearPath
		case 4:
			examOrderPath = "iv-kolokvijumska-nedelja-" + midtermExamYearPath
		default:
			panic("invalid order for midterm exam")
		}

	} else {
		examTypePath = "ispitni-rokovi"

		// format: 2025-2026
		finalExamYearPath = // here be implementations...
	}

	resp, err := http.Get(*url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

}
