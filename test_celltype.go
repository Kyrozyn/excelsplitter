package main

import (
	"fmt"
	"github.com/xuri/excelize/v2"
)

func main() {
	// Create a test file
	f := excelize.NewFile()
	defer f.Close()

	// Set values in A1, B1, C1
	f.SetCellValue("Sheet1", "A1", "Hello")
	f.SetCellValue("Sheet1", "B1", 123)
	f.SetCellValue("Sheet1", "C1", "World") // A string in 3rd column

	// Now, let's see what GetCellType returns
	for _, col := range []string{"A1", "B1", "C1"} {
		t, err := f.GetCellType("Sheet1", col)
		val, _ := f.GetCellValue("Sheet1", col)
		fmt.Printf("Cell %s: type=%v, val=%q, err=%v\n", col, t, val, err)
	}
}
