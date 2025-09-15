package services

import (
	"fmt"
	"os"
	"path/filepath"

	"auto-price-query-system/internal/models"
	"github.com/xuri/excelize/v2"
)

func GenerateExcel(products []models.Product, filePath string) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	f := excelize.NewFile()
	
	sheetName := "Products"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return err
	}
	
	headers := []string{"序号", "产品名称", "价格(元)", "平台", "店铺", "销量", "描述", "链接"}
	for i, header := range headers {
		cell := fmt.Sprintf("%c1", 'A'+i)
		f.SetCellValue(sheetName, cell, header)
	}
	
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 12,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#E0E0E0"},
			Pattern: 1,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
	})
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "H1", headerStyle)
	}
	
	for i, product := range products {
		row := i + 2
		f.SetCellValue(sheetName, fmt.Sprintf("A%d", row), i+1)
		f.SetCellValue(sheetName, fmt.Sprintf("B%d", row), product.Name)
		f.SetCellValue(sheetName, fmt.Sprintf("C%d", row), product.Price)
		f.SetCellValue(sheetName, fmt.Sprintf("D%d", row), product.Platform)
		f.SetCellValue(sheetName, fmt.Sprintf("E%d", row), product.Shop)
		f.SetCellValue(sheetName, fmt.Sprintf("F%d", row), product.Sales)
		f.SetCellValue(sheetName, fmt.Sprintf("G%d", row), product.Description)
		f.SetCellValue(sheetName, fmt.Sprintf("H%d", row), product.URL)
	}
	
	f.SetColWidth(sheetName, "A", "A", 8)
	f.SetColWidth(sheetName, "B", "B", 40)
	f.SetColWidth(sheetName, "C", "C", 12)
	f.SetColWidth(sheetName, "D", "D", 10)
	f.SetColWidth(sheetName, "E", "E", 20)
	f.SetColWidth(sheetName, "F", "F", 10)
	f.SetColWidth(sheetName, "G", "G", 30)
	f.SetColWidth(sheetName, "H", "H", 50)
	
	f.SetActiveSheet(index)
	
	if err := f.SaveAs(filePath); err != nil {
		return err
	}
	
	return nil
}