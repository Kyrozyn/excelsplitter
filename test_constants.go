package main

import (
	"fmt"
	"github.com/xuri/excelize/v2"
)

func main() {
	fmt.Printf("CellTypeUnset: %d\n", excelize.CellTypeUnset)
	fmt.Printf("CellTypeBool: %d\n", excelize.CellTypeBool)
	fmt.Printf("CellTypeDate: %d\n", excelize.CellTypeDate)
	fmt.Printf("CellTypeError: %d\n", excelize.CellTypeError)
	fmt.Printf("CellTypeFormula: %d\n", excelize.CellTypeFormula)
	fmt.Printf("CellTypeInlineString: %d\n", excelize.CellTypeInlineString)
	fmt.Printf("CellTypeNumber: %d\n", excelize.CellTypeNumber)
	fmt.Printf("CellTypeSharedString: %d\n", excelize.CellTypeSharedString)
}
