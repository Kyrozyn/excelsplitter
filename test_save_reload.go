package main

import (
	"fmt"
	"github.com/xuri/excelize/v2"
)

func main() {
	f := excelize.NewFile()
	
	f.SetCellValue("Sheet1", "A1", "Hello")
	f.SetCellValue("Sheet1", "B1", 123)
	f.SetCellValue("Sheet1", "C1", 456.78)
	f.SetCellValue("Sheet1", "D1", "") // Empty
	
	if err := f.SaveAs("test.xlsx"); err != nil {
		panic(err)
	}
	f.Close()

	f2, err := excelize.OpenFile("test.xlsx")
	if err != nil {
		panic(err)
	}
	defer f2.Close()

	for _, col := range []string{"A1", "B1", "C1", "D1"} {
		t, _ := f2.GetCellType("Sheet1", col)
		val, _ := f2.GetCellValue("Sheet1", col)
		fmt.Printf("Cell %s: type=%v, val=%q\n", col, t, val)
	}
}
