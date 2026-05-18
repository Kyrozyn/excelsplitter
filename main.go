package main

import (
	"fmt"
	"image/color"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/xuri/excelize/v2"
)

// ─── Custom Dark Theme ───────────────────────────────────────────────────────

type splitterTheme struct{}

func (t *splitterTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 0x12, G: 0x12, B: 0x1A, A: 0xFF} // Deep dark blue-black
	case theme.ColorNameButton:
		return color.NRGBA{R: 0x2A, G: 0x2D, B: 0x3E, A: 0xFF} // Muted slate
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 0x6C, G: 0x5C, B: 0xE7, A: 0xFF} // Vibrant purple
	case theme.ColorNameForeground:
		return color.NRGBA{R: 0xE8, G: 0xE8, B: 0xF0, A: 0xFF} // Soft white
	case theme.ColorNameInputBackground:
		return color.NRGBA{R: 0x1E, G: 0x1E, B: 0x2E, A: 0xFF} // Dark input bg
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 0x6C, G: 0x6C, B: 0x80, A: 0xFF} // Muted placeholder
	case theme.ColorNameDisabled:
		return color.NRGBA{R: 0x44, G: 0x44, B: 0x55, A: 0xFF}
	case theme.ColorNameHover:
		return color.NRGBA{R: 0x7C, G: 0x6C, B: 0xF7, A: 0xFF} // Lighter purple hover
	}
	return theme.DefaultTheme().Color(name, variant)
}

func (t *splitterTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t *splitterTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t *splitterTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameText:
		return 14
	case theme.SizeNameHeadingText:
		return 22
	case theme.SizeNameSubHeadingText:
		return 16
	case theme.SizeNameInputBorder:
		return 2
	case theme.SizeNameInnerPadding:
		return 12
	}
	return theme.DefaultTheme().Size(name)
}

// ─── Helper: copy a single cell preserving type, formula, and style ──────────

func copyCellPreserved(
	srcFile, dstFile *excelize.File,
	srcSheet, srcCell,
	dstSheet, dstCell string,
	styleCache map[int]int,
) {
	// 1. Determine cell type
	cellType, _ := srcFile.GetCellType(srcSheet, srcCell)

	// 2. Write value based on type
	switch cellType {
	case excelize.CellTypeNumber, excelize.CellTypeUnset:
		raw, _ := srcFile.GetCellValue(srcSheet, srcCell)
		if raw == "" {
			// Empty cell — nothing to write, but we still copy style below
			break
		}
		if val, err := strconv.ParseFloat(raw, 64); err == nil {
			// Preserve integer values without floating point noise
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
			// Fallback: write the computed value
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

	// 3. Copy cell style
	srcStyleID, err := srcFile.GetCellStyle(srcSheet, srcCell)
	if err != nil || srcStyleID == 0 {
		return
	}
	dstStyleID, ok := styleCache[srcStyleID]
	if !ok {
		srcStyle, err := srcFile.GetStyle(srcStyleID)
		if err == nil && srcStyle != nil {
			newID, err := dstFile.NewStyle(srcStyle)
			if err == nil {
				dstStyleID = newID
			}
		}
		styleCache[srcStyleID] = dstStyleID
	}
	if dstStyleID != 0 {
		dstFile.SetCellStyle(dstSheet, dstCell, dstCell, dstStyleID)
	}
}

func main() {
	myApp := app.NewWithID("com.excelsplitter.app")
	myApp.Settings().SetTheme(&splitterTheme{})

	win := myApp.NewWindow("✂️ Excel Splitter")
	win.Resize(fyne.NewSize(620, 580))
	win.CenterOnScreen()

	// ─── State ───
	var selectedFilePath string

	// ─── Header ───
	titleLabel := canvas.NewText("Excel Splitter", color.NRGBA{R: 0x6C, G: 0x5C, B: 0xE7, A: 0xFF})
	titleLabel.TextSize = 28
	titleLabel.TextStyle = fyne.TextStyle{Bold: true}
	titleLabel.Alignment = fyne.TextAlignCenter

	subtitleLabel := canvas.NewText("Pisahkan file Excel besar menjadi beberapa file kecil", color.NRGBA{R: 0xA0, G: 0xA0, B: 0xB8, A: 0xFF})
	subtitleLabel.TextSize = 13
	subtitleLabel.Alignment = fyne.TextAlignCenter

	headerSection := container.NewVBox(
		layout.NewSpacer(),
		titleLabel,
		subtitleLabel,
		layout.NewSpacer(),
	)

	// ─── File Selection ───
	filePathLabel := widget.NewLabel("Belum ada file dipilih")
	filePathLabel.Wrapping = fyne.TextWrapWord

	browseBtn := widget.NewButtonWithIcon("📂 Pilih File Excel", theme.FolderOpenIcon(), func() {
		dialog.ShowFileOpen(func(reader fyne.URIReadCloser, err error) {
			if err != nil || reader == nil {
				return
			}
			selectedFilePath = reader.URI().Path()
			// On Windows, URI path may start with /, fix it
			if len(selectedFilePath) > 2 && selectedFilePath[0] == '/' && selectedFilePath[2] == ':' {
				selectedFilePath = selectedFilePath[1:]
			}
			reader.Close()
			filePathLabel.SetText("📄 " + filepath.Base(selectedFilePath))
		}, win)
	})

	fileSection := container.NewVBox(
		makeSectionLabel("📁 File Sumber"),
		browseBtn,
		filePathLabel,
	)

	// ─── Settings ───
	rowsEntry := widget.NewEntry()
	rowsEntry.SetPlaceHolder("Contoh: 100000")
	rowsEntry.SetText("100000")

	includeHeaderCheck := widget.NewCheck("Sertakan header (baris pertama) di setiap file output", nil)
	includeHeaderCheck.SetChecked(true)

	settingsSection := container.NewVBox(
		makeSectionLabel("⚙️ Pengaturan"),
		widget.NewLabel("Jumlah baris per file:"),
		rowsEntry,
		includeHeaderCheck,
	)

	// ─── Progress ───
	progressBar := widget.NewProgressBar()
	progressBar.Min = 0
	progressBar.Max = 1

	statusLabel := widget.NewLabel("Siap untuk memulai")
	statusLabel.Wrapping = fyne.TextWrapWord

	// ─── Log Area ───
	logText := widget.NewRichTextFromMarkdown("")
	logText.Wrapping = fyne.TextWrapWord
	logScroll := container.NewVScroll(logText)
	logScroll.SetMinSize(fyne.NewSize(0, 120))

	progressSection := container.NewVBox(
		makeSectionLabel("📊 Progress"),
		progressBar,
		statusLabel,
		logScroll,
	)

	// ─── Helper to append log ───
	var logEntries []string
	appendLog := func(msg string) {
		timestamp := time.Now().Format("15:04:05")
		entry := fmt.Sprintf("`[%s]` %s", timestamp, msg)
		logEntries = append(logEntries, entry)
		// Keep last 50 entries
		if len(logEntries) > 50 {
			logEntries = logEntries[len(logEntries)-50:]
		}
		logText.ParseMarkdown(strings.Join(logEntries, "\n\n"))
		logScroll.ScrollToBottom()
	}

	// ─── Split Button ───
	splitBtn := widget.NewButton("✂️  SPLIT FILE", nil)
	splitBtn.Importance = widget.HighImportance

	splitBtn.OnTapped = func() {
		// Validate
		if selectedFilePath == "" {
			dialog.ShowError(fmt.Errorf("pilih file Excel terlebih dahulu"), win)
			return
		}

		rowsPerFile, err := strconv.Atoi(strings.TrimSpace(rowsEntry.Text))
		if err != nil || rowsPerFile <= 0 {
			dialog.ShowError(fmt.Errorf("jumlah baris harus angka positif"), win)
			return
		}

		includeHeader := includeHeaderCheck.Checked

		// Disable button during processing
		splitBtn.Disable()
		progressBar.SetValue(0)
		logEntries = nil
		statusLabel.SetText("⏳ Sedang memproses...")
		appendLog("🚀 Memulai proses split...")
		appendLog(fmt.Sprintf("📄 File: **%s**", filepath.Base(selectedFilePath)))
		appendLog(fmt.Sprintf("📊 Baris per file: **%d**", rowsPerFile))

		go func() {
			defer func() {
				splitBtn.Enable()
			}()

			// Open Excel file
			appendLog("📖 Membuka file Excel...")
			f, err := excelize.OpenFile(selectedFilePath)
			if err != nil {
				statusLabel.SetText("❌ Gagal!")
				appendLog(fmt.Sprintf("❌ Error membuka file: %s", err.Error()))
				return
			}
			defer f.Close()

			// Get sheet name (preserve original name)
			sheetName := f.GetSheetName(0)
			if sheetName == "" {
				statusLabel.SetText("❌ Gagal!")
				appendLog("❌ Tidak ada sheet ditemukan")
				return
			}
			appendLog(fmt.Sprintf("📋 Sheet: **%s**", sheetName))

			// Get all rows (for structure and row count)
			appendLog("📖 Membaca semua baris...")
			rows, err := f.GetRows(sheetName)
			if err != nil {
				statusLabel.SetText("❌ Gagal!")
				appendLog(fmt.Sprintf("❌ Error membaca baris: %s", err.Error()))
				return
			}

			totalRows := len(rows)
			appendLog(fmt.Sprintf("✅ Total baris: **%d**", totalRows))

			if totalRows == 0 {
				statusLabel.SetText("⚠️ File kosong!")
				appendLog("⚠️ File tidak berisi data")
				return
			}

			// Find max number of columns across all rows
			maxCols := 0
			for _, row := range rows {
				if len(row) > maxCols {
					maxCols = len(row)
				}
			}

			// Determine data range
			dataStartRow := 0 // 0-indexed into rows slice
			if includeHeader && totalRows > 0 {
				dataStartRow = 1
				appendLog(fmt.Sprintf("📌 Header: %d kolom", len(rows[0])))
			}

			totalDataRows := totalRows - dataStartRow
			if totalDataRows == 0 {
				statusLabel.SetText("⚠️ Tidak ada data!")
				appendLog("⚠️ Tidak ada baris data (hanya header)")
				return
			}

			// Calculate number of parts
			numParts := (totalDataRows + rowsPerFile - 1) / rowsPerFile
			appendLog(fmt.Sprintf("📦 Akan dibuat **%d** file", numParts))

			// Get output directory and base name
			dir := filepath.Dir(selectedFilePath)
			ext := filepath.Ext(selectedFilePath)
			baseName := strings.TrimSuffix(filepath.Base(selectedFilePath), ext)

			// Read column widths from source
			colWidths := make(map[int]float64)
			for c := 1; c <= maxCols; c++ {
				colName, _ := excelize.ColumnNumberToName(c)
				width, err := f.GetColWidth(sheetName, colName)
				if err == nil && width > 0 {
					colWidths[c] = width
				}
			}

			startTime := time.Now()

			for part := 0; part < numParts; part++ {
				startIdx := part * rowsPerFile
				endIdx := startIdx + rowsPerFile
				if endIdx > totalDataRows {
					endIdx = totalDataRows
				}

				chunkSize := endIdx - startIdx
				partNum := part + 1

				appendLog(fmt.Sprintf("📝 Membuat file part %d/%d (%d baris)...", partNum, numParts, chunkSize))

				// Create new Excel file
				newFile := excelize.NewFile()

				// Rename default sheet to match source sheet name
				newFile.SetSheetName("Sheet1", sheetName)

				// Style cache for this output file (srcStyleID -> dstStyleID)
				styleCache := make(map[int]int)

				// Copy column widths
				for c := 1; c <= maxCols; c++ {
					if width, ok := colWidths[c]; ok {
						colName, _ := excelize.ColumnNumberToName(c)
						newFile.SetColWidth(sheetName, colName, colName, width)
					}
				}

				// Write header if needed (copy from source row 1 with original style)
				dstRow := 1
				if includeHeader && dataStartRow > 0 {
					for c := 1; c <= maxCols; c++ {
						srcRef, _ := excelize.CoordinatesToCellName(c, 1)
						dstRef, _ := excelize.CoordinatesToCellName(c, dstRow)
						copyCellPreserved(f, newFile, sheetName, srcRef, sheetName, dstRef, styleCache)
					}
					dstRow++
				}

				// Write data rows — copy cell-by-cell preserving types and styles
				for i := 0; i < chunkSize; i++ {
					srcExcelRow := dataStartRow + startIdx + i + 1 // 1-based Excel row in source

					for c := 1; c <= maxCols; c++ {
						srcRef, _ := excelize.CoordinatesToCellName(c, srcExcelRow)
						dstRef, _ := excelize.CoordinatesToCellName(c, dstRow)
						copyCellPreserved(f, newFile, sheetName, srcRef, sheetName, dstRef, styleCache)
					}
					dstRow++
				}

				// Save file
				outputPath := filepath.Join(dir, fmt.Sprintf("%s_part%d%s", baseName, partNum, ext))
				if err := newFile.SaveAs(outputPath); err != nil {
					appendLog(fmt.Sprintf("❌ Error menyimpan part %d: %s", partNum, err.Error()))
					newFile.Close()
					continue
				}
				newFile.Close()

				appendLog(fmt.Sprintf("✅ Part %d disimpan: **%s**", partNum, filepath.Base(outputPath)))

				// Update progress
				progress := float64(part+1) / float64(numParts)
				progressBar.SetValue(progress)
			}

			elapsed := time.Since(startTime)
			statusLabel.SetText(fmt.Sprintf("✅ Selesai! %d file dibuat dalam %s", numParts, elapsed.Round(time.Millisecond)))
			appendLog(fmt.Sprintf("🎉 **Selesai!** %d file berhasil dibuat dalam **%s**", numParts, elapsed.Round(time.Millisecond)))
			appendLog(fmt.Sprintf("📂 Output folder: `%s`", dir))
			progressBar.SetValue(1)
		}()
	}

	// ─── Separator ───
	separator := widget.NewSeparator()

	// ─── Main Layout ───
	content := container.NewVBox(
		headerSection,
		separator,
		fileSection,
		widget.NewSeparator(),
		settingsSection,
		widget.NewSeparator(),
		splitBtn,
		widget.NewSeparator(),
		progressSection,
	)

	scrollContent := container.NewVScroll(content)
	win.SetContent(container.NewPadded(scrollContent))
	win.ShowAndRun()
}

// makeSectionLabel creates a styled section header label
func makeSectionLabel(text string) *canvas.Text {
	label := canvas.NewText(text, color.NRGBA{R: 0x8C, G: 0x7C, B: 0xF7, A: 0xFF})
	label.TextSize = 16
	label.TextStyle = fyne.TextStyle{Bold: true}
	return label
}
