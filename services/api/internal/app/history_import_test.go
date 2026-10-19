package app

import (
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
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

func TestHistoryWorkerHeadersIncludeExpandedNames(t *testing.T) {
	headers := map[string]string{
		"Aniket Chavan":         "aniket",
		"Babu Solankar":         "babu",
		"Swapnil Shelar":        "swapnil",
		"Onkar Shelvane":        "onkar",
		"Rushi Chavan":          "rushi",
		"Nilesh Solankar":       "nilesh",
		"Pinu Solankar":         "pinu",
		"Prasad Dombale":        "prasad",
		"Ram Pawar":             "ram",
		"Pravin Chavan":         "pravin",
		"Mithu Shelvane":        "mithu",
		"Pappu Shelvane":        "pappu",
		"Vishal Manik Shelvane": "vishal-m",
		"Ashru Kakde":           "ashru",
		"Mauli Chavan":          "mauli",
		"Bandu Kakde":           "bandu",
		"Suraj Solankar":        "suraj",
		"Rohan Bhore":           "rohan",
		"Vishal Vaman Shelvane": "vishal-v",
		"Gaju Shelvane":         "gaju",
		"Diga Shelvane":         "diga",
		"Ganesh Chavan":         "ganesh",
		"Datta Lohar":           "datta",
	}
	for header, want := range headers {
		if got := historyHeaderKey[normName(header)]; got != want {
			t.Errorf("historyHeaderKey[%q] = %q, want %q", header, got, want)
		}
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
