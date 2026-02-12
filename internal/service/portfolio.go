package service

import (
	"CryptoPortfolio/internal/clients"
	"CryptoPortfolio/internal/domain"
	"CryptoPortfolio/internal/repository"
	"fmt"
)

type Service struct {
	repo repository.Repository
	cg   *clients.Client
}

func NewPortfolioService(r repository.Repository, c *clients.Client) *Service {
	return &Service{r, c}
}

func (s *Service) GetFullPortfolio() (domain.Portfolio, error) {
	assets, err := s.repo.GetAll()
	if err != nil {
		return domain.Portfolio{}, fmt.Errorf("get assets from repository: %w", err)
	}
	var p domain.Portfolio
	ids := make([]string, 0)
	for _, name := range assets {
		ids = append(ids, name.CoinGeckoID)
	}
	prices, err := s.cg.GetPrice(ids)
	for i := range assets {
		if value, ok := prices[assets[i].CoinGeckoID]; ok {
			assets[i].CurrentPrice = value
		}
		p.TotalValue += assets[i].CurrentPrice * assets[i].Amount
		p.TotalCost += assets[i].BuyPrice * assets[i].Amount
	}
	p.PnL = p.TotalValue - p.TotalCost
	p.Assets = assets
	if p.TotalCost <= 0 {
		return domain.Portfolio{}, fmt.Errorf("you don`t have assets")
	}
	p.PnLPercent = p.PnL / p.TotalCost * 100
	return p, nil
}

func (s *Service) AddAsset(a domain.Asset) error {
	return s.repo.Save(a)
}
