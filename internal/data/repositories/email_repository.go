package repositories

import (
	"EmailSender/internal/data/models"

	"gorm.io/gorm"
)

type EmailRepository interface {
	Save(email models.Email) (models.Email, error)
	FindById(id uint) (*models.Email, error)
	UpdateStatus(id uint, status string) error
	IncrementRetryCount(id uint) error
}

type emailRepository struct {
	db *gorm.DB
}

func NewEmailRepository(db *gorm.DB) EmailRepository {
	return &emailRepository{
		db: db,
	}
}
func (repo *emailRepository) Save(email models.Email) (models.Email, error) {
	result := repo.db.Create(&email)
	if result.Error != nil {
		return models.Email{}, result.Error
	}
	return email, nil
}
func (repo *emailRepository) FindById(id uint) (*models.Email, error) {
	var email models.Email
	err := repo.db.First(&email, id).Error
	if err != nil {
		return nil, err
	}
	return &email, nil
}
func (repo *emailRepository) UpdateStatus(id uint, status string) error {
	return repo.db.Model(&models.Email{}).Where("id = ?", id).Update("status", status).Error
}
func (repo *emailRepository) IncrementRetryCount(id uint) error {
	return repo.db.Model(&models.Email{}).Where("id = ?", id).
		UpdateColumn("retry_count", gorm.Expr("retry_count + ?", 1)).Error
}
