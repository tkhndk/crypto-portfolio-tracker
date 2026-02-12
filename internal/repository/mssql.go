package repository

import (
	"CryptoPortfolio/internal/domain"
	"database/sql"
	"fmt"

	_ "github.com/microsoft/go-mssqldb"
)

type MSSQLRepo struct {
	db *sql.DB
}

func NewMSSQLRepo(db *sql.DB) *MSSQLRepo {
	return &MSSQLRepo{db}
}

func (r *MSSQLRepo) GetAll() ([]domain.Asset, error) {
	query := "SELECT id, symbol, amount, buyPrice, CoinGeckoID FROM CryptoDB.dbo.Assets"
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("error with query: %w", err)
	}
	defer rows.Close()
	assets := make([]domain.Asset, 0)
	for rows.Next() {
		var a domain.Asset
		err := rows.Scan(&a.ID, &a.Symbol, &a.Amount, &a.BuyPrice, &a.CoinGeckoID)
		if err != nil {
			return nil, fmt.Errorf("error with scaning data: %w", err)
		}
		assets = append(assets, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error with data transfer: %w", err)
	}
	return assets, nil
}

func (r *MSSQLRepo) Save(a domain.Asset) error {
	query := "INSERT INTO Assets (symbol, amount, buyPrice, CoinGeckoID) VALUES (@symbol, @amount, @buyPrice, @CoinGeckoID)"
	_, err := r.db.Exec(query,
		sql.Named("symbol", a.Symbol),
		sql.Named("amount", a.Amount),
		sql.Named("buyPrice", a.BuyPrice),
		sql.Named("CoinGeckoId", a.CoinGeckoID))
	if err != nil {
		return fmt.Errorf("save asset arror: %w", err)
	}
	return nil
}
