package base

import (
	"abstract-league/database"

	"gorm.io/gorm"
)

type model interface{}

type BaseRepository[M model] interface {
	Create(model *M) (M, error)
	Update(model *M) (M, error)
	Delete(model *M) (M, error)
	FindAll(model *M) ([]M, error)
	FindById(model *M, id int) (M, error)
	FindOne(model *M, params map[string]any) M
	ToRepository(model *M) *gorm.DB
}

type baseRepository[M model] struct {
	db *gorm.DB
}

func New[M model]() BaseRepository[M] {
	return &baseRepository[M]{
		db: database.GetDB(),
	}
}

func (r *baseRepository[M]) Create(model *M) (M, error) {
	err := r.db.Create(model)
	return *model, err.Error
}

func (r *baseRepository[M]) Update(model *M) (M, error) {
	err := r.db.Updates(model)
	return *model, err.Error
}

func (r *baseRepository[M]) Delete(model *M) (M, error) {
	err := r.db.Delete(model)
	return *model, err.Error
}

func (r *baseRepository[M]) FindAll(model *M) ([]M, error) {
	var models []M
	err := r.db.Find(&models).Error
	return models, err
}

func (r *baseRepository[M]) FindById(model *M, id int) (M, error) {
	err := r.db.First(&model, id).Error
	return *model, err
}

func (r *baseRepository[M]) FindOne(model *M, params map[string]any) M {
	r.db.Where(params).First(&model)
	return *model
}

func (r *baseRepository[M]) ToRepository(model *M) *gorm.DB {
	return r.db.Model(&model)
}
