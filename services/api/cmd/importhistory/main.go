package main

import (
	"flag"
	"fmt"
	"log"
	"path/filepath"

	"github.com/shivraje/platform/api/internal/app"
	"github.com/shivraje/platform/api/internal/config"
	"github.com/shivraje/platform/api/internal/store"
)

func main() {
	path := flag.String("file", filepath.Join("..", "..", "docs", "Till_April_Payments.xlsx"), "installation workbook")
	flag.Parse()
	cfg := config.Load()
	st, err := store.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()
	res, err := app.ImportHistory(st.DB, *path)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("employees created %d\nemployees updated %d\nsites created %d\nsites matched %d\nassignments %d\nassignments updated %d\npayments %d\nskipped %d\n",
		res.EmployeesCreated, res.EmployeesUpdated, res.SitesCreated, res.SitesMatched, res.Assignments, res.AssignmentsUpdated, res.Payments, res.Skipped)
}
