package services

import (
	models "pertemuan-2/model"
	"pertemuan-2/repositories"
)

type CategoriesService struct {
	repo *repositories.CategoriesRepository
}

func NewCategoriesService(repo *repositories.CategoriesRepository) *CategoriesService {
	return &CategoriesService{repo: repo}
}

func (s *CategoriesService) GetAll() ([]models.Categories, error) {
	return s.repo.GetAllCategories()
}

func (s *CategoriesService) Create(data *models.Categories) error {
	return s.repo.Create(data)
}

func (s *CategoriesService) GetByID(id int) (*models.Categories, error) {
	return s.repo.GetByID(id)
}

func (s *CategoriesService) Update(category *models.Categories) error {
	return s.repo.Update(category)
}

func (s *CategoriesService) Delete(id int) error {
	return s.repo.Delete(id)
}
