package repository

import "CryptoPortfolio/internal/domain"

type Repository interface {
	GetAll() ([]domain.Asset, error)
	Save(asset domain.Asset) error
}
