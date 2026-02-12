package main

import (
	"CryptoPortfolio/internal/clients"
	"CryptoPortfolio/internal/handler"
	"CryptoPortfolio/internal/repository"
	"CryptoPortfolio/internal/service"
	"database/sql"
	"fmt"
	"net/http"

	_ "github.com/microsoft/go-mssqldb"
)

func main() {
	connString := "sqlserver://YOUR_LOGIN:YOUR_PASSWORDAa@localhost:1433?database=CryptoDB&encrypt=disable&trustServerCertificate=true"
	db, err := sql.Open("sqlserver", connString)
	if err != nil {
		fmt.Printf("Error with conection to db: %s", err)
		return
	}
	defer func() {
		if err := db.Close(); err != nil {
			fmt.Printf("Error closing database %s", err)
		}
	}()

	if err := db.Ping(); err != nil {
		fmt.Printf("isn`t conection to db: %s", err)
		return
	}
	coinGeckoClient := clients.NewClient()
	repo := repository.NewMSSQLRepo(db)
	srv := service.NewPortfolioService(repo, coinGeckoClient)
	h := handler.NewHandler(srv)
	http.HandleFunc("/portfolio", h.GetPortfolio)
	http.HandleFunc("/add", h.SaveAsset)
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Printf("error with conection: %s", err)
	}
}
