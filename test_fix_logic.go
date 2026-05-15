package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"github.com/xuri/excelize/v2"
)

func copyCellPreserved(
	srcFile, dstFile *excelize.File,
	srcSheet, srcCell,
	dstSheet, dstCell string,
) {
	cellType, _ := srcFile.GetCellType(srcSheet, srcCell)

	switch cellType {
	case excelize.CellTypeNumber, excelize.CellTypeUnset:
		raw, _ := srcFile.GetCellValue(srcSheet, srcCell)
		if raw == "" {
			break
		}
		if val, err := strconv.ParseFloat(raw, 64); err == nil {
			if val == math.Trunc(val) && !strings.Contains(raw, ".") {
				dstFile.SetCellValue(dstSheet, dstCell, int64(val))
			} else {
				dstFile.SetCellValue(dstSheet, dstCell, val)
			}
		} else {
			dstFile.SetCellValue(dstSheet, dstCell, raw)
		}

	case excelize.CellTypeBool:
		raw, _ := srcFile.GetCellValue(srcSheet, srcCell)
		dstFile.SetCellValue(dstSheet, dstCell, strings.EqualFold(raw, "TRUE") || raw == "1")

	case excelize.CellTypeFormula:
		formula, _ := srcFile.GetCellFormula(srcSheet, srcCell)
		if formula != "" {
			dstFile.SetCellFormula(dstSheet, dstCell, formula)
		} else {
			raw, _ := srcFile.GetCellValue(srcSheet, srcCell)
			dstFile.SetCellValue(dstSheet, dstCell, raw)
		}

	case excelize.CellTypeSharedString, excelize.CellTypeInlineString:
		raw, _ := srcFile.GetCellValue(srcSheet, srcCell)
		dstFile.SetCellValue(dstSheet, dstCell, raw)

	default:
		raw, _ := srcFile.GetCellValue(srcSheet, srcCell)
		dstFile.SetCellValue(dstSheet, dstCell, raw)
	}
}

func main() {
	src := excelize.NewFile()
	src.SetCellValue("Sheet1", "A1", "Text")
	src.SetCellValue("Sheet1", "B1", 999)
	src.SetCellValue("Sheet1", "C1", 3.14)
	src.SetCellValue("Sheet1", "D1", "") // Empty
	src.SaveAs("src.xlsx")
	src.Close()

	fSrc, _ := excelize.OpenFile("src.xlsx")
	fDst := excelize.NewFile()

	for _, cell := range []string{"A1", "B1", "C1", "D1"} {
		copyCellPreserved(fSrc, fDst, "Sheet1", cell, "Sheet1", cell)
	}
	
	fDst.SaveAs("dst.xlsx")
	fDst.Close()
	fSrc.Close()

	fCheck, _ := excelize.OpenFile("dst.xlsx")
	defer fCheck.Close()

	for _, cell := range []string{"A1", "B1", "C1", "D1"} {
		t, _ := fCheck.GetCellType("Sheet1", cell)
		val, _ := fCheck.GetCellValue("Sheet1", cell)
		fmt.Printf("Destination Cell %s: type=%v, val=%q\n", cell, t, val)
	}
}
