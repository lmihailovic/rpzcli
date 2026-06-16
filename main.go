package main

import (
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

func main() {
	baseUrl := flag.String("baseUrl", "https://servis.raf.edu.rs/rasporedi", "base url to check")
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
			panic(fmt.Sprintf("midterm exam order out of bounds: %d", *examOrder))
		}

	} else {
		examTypePath = "ispitni-rokovi"

		startYear, err := strconv.Atoi((*academicYear)[:4])
		if err != nil {
			panic(err)
		}

		endYear, err := strconv.Atoi((*academicYear)[5:])
		if err != nil {
			panic(err)
		}

		// format: 25-26
		finalExamYearPath = fmt.Sprintf("%d-%d", startYear-2000, endYear-2000)

		switch *examOrder {
		case 1:
			examOrderPath = "januarski-rok-" + finalExamYearPath
		case 2:
			examOrderPath = "februarski-rok-" + finalExamYearPath
		case 3:
			examOrderPath = "junski-rok-" + finalExamYearPath
		case 4:
			examOrderPath = "julski-rok-" + finalExamYearPath
		case 5:
			examOrderPath = "avgustovski-rok-" + finalExamYearPath
		case 6:
			examOrderPath = "septembarski-rok-" + finalExamYearPath
		default:
			panic(fmt.Sprintf("final exam order out of bounds: %d", *examOrder))
		}
	}

	//fullUrl := *baseUrl + "/" + examTypePath + "/" + examOrderPath

	fullUrl, err := url.JoinPath(*baseUrl, examTypePath, examOrderPath)
	if err != nil {
		panic(err)
	}

	print(fullUrl)

	resp, err := http.Get(fullUrl)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

}
