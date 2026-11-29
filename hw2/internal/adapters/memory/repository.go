package memory

import "github.com/1chous/kpo/hw2/internal/domain"

type Repository struct {
	gradebook *domain.Gradebook
}

func NewRepository() *Repository {
	return &Repository{gradebook: domain.NewGradebook()}
}

func (r *Repository) Load() (*domain.Gradebook, error) {
	return r.gradebook.Clone(), nil
}

func (r *Repository) Save(gradebook *domain.Gradebook) error {
	r.gradebook = gradebook.Clone()
	return nil
}
