package app

import (
	"strings"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/shivraje/platform/api/internal/models"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
)

func TestHistorySiteDetailsFromRowMapsExpandedColumns(t *testing.T) {
	headers := []string{
		"Project", "Beneficiary Name", "Customer Name", "Contact", "City",
		"Tehsil", "Address", "Date", "Pump", "Price",
	}
	row := []string{
		"3023", "MK2501168050", "Madhukar Eknath Hivare", "8888327859",
		"Dharashiv", "PARANDA", "Vill- Anala Taluka- Paranda Dist-Dharashiv",
		"2025-12-19", "3HP", "2000",
	}
	columns := make(map[string]int, len(headers))
	for i, header := range headers {
		columns[normName(header)] = i
	}

	got := historySiteDetailsFromRow("Total_sites", columns, row)
	if got.beneficiaryID != "MK2501168050" || got.siteID != "MK2501168050" {
		t.Errorf("beneficiary id = %q, site id = %q", got.beneficiaryID, got.siteID)
	}
	if got.projectNo != "3023" || got.name != "Madhukar Eknath Hivare" {
		t.Errorf("project/name = %q / %q", got.projectNo, got.name)
	}
	if got.contactNo != "8888327859" || got.city != "Dharashiv" || got.tehsil != "PARANDA" {
		t.Errorf("contact/city/tehsil = %q / %q / %q", got.contactNo, got.city, got.tehsil)
	}
	if got.address != row[6] || got.pump != "3HP" {
		t.Errorf("address/pump = %q / %q", got.address, got.pump)
	}
	if got.when == nil || !got.when.Equal(time.Date(2025, 12, 19, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("completion date = %v", got.when)
	}
}

func TestFindHistoryEmployeeUsesDirectoryName(t *testing.T) {
	employees := map[string][]models.Employee{
		"alex worker":    {{FullName: "Alex Worker"}},
		"duplicate name": {{FullName: "Duplicate Name"}, {FullName: "Duplicate Name"}},
	}
	if got, err := findHistoryEmployee(employees, "  ALEX   Worker ", "Total_sites employee column"); err != nil || got.FullName != "Alex Worker" {
		t.Fatalf("findHistoryEmployee match = %q, %v", got.FullName, err)
	}
	if _, err := findHistoryEmployee(employees, "Unknown Worker", "Payments row 4"); err == nil || !strings.Contains(err.Error(), "create the employee manually") {
		t.Fatalf("missing employee error = %v, expected instructions to add the employee", err)
	}
	if _, err := findHistoryEmployee(employees, "Duplicate Name", "Payments row 5"); err == nil || !strings.Contains(err.Error(), "make employee names unique") {
		t.Fatalf("duplicate employee error = %v, expected unique-name instruction", err)
	}
}

func TestBuildEmployeeRowsUsesEmployeesSheetValues(t *testing.T) {
	rows := [][]string{
		{"Employee Code", "Full Name", "Mobile", "Role"},
		{"EMP-01", "Custom Employee", "9000000001", "technician"},
		{"", "Missing Code", "9000000002", "helper"},
	}
	got, err := buildEmployeeRows(rows)
	if err != nil {
		t.Fatalf("buildEmployeeRows error: %v", err)
	}
	if len(got) != 1 || got[0].code != "EMP-01" || got[0].name != "Custom Employee" {
		t.Fatalf("employee rows = %#v, want only workbook-provided employee", got)
	}
}

func TestFindHistoryAdminAcceptsAdminRole(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open in-memory database: %v", err)
	}
	if err := db.Exec("CREATE TABLE users (id TEXT PRIMARY KEY, role TEXT NOT NULL)").Error; err != nil {
		t.Fatalf("create users table: %v", err)
	}
	adminID := "a1ec7a06-ac52-407a-9b3b-8ce26b305e52"
	if err := db.Exec("INSERT INTO users (id, role) VALUES (?, ?)", adminID, "admin").Error; err != nil {
		t.Fatalf("insert admin: %v", err)
	}

	got, err := findHistoryAdmin(db)
	if err != nil {
		t.Fatalf("findHistoryAdmin error: %v", err)
	}
	if got.ID.String() != adminID || got.Role != "admin" {
		t.Fatalf("admin = %s (%s), want %s (admin)", got.ID, got.Role, adminID)
	}
}

func TestHistoryHasSheet(t *testing.T) {
	book := excelize.NewFile()
	defer book.Close()

	if historyHasSheet(book, "Payments") {
		t.Fatal("new workbook unexpectedly has Payments sheet")
	}
	if _, err := book.NewSheet("Payments"); err != nil {
		t.Fatalf("create Payments sheet: %v", err)
	}
	if !historyHasSheet(book, "Payments") {
		t.Fatal("Payments sheet was not detected")
	}
}
