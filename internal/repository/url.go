package repository

import (
	"context"
	"errors"

	"github.com/go-sql-driver/mysql"
	"github.com/john-peter/url-shortener-backend/internal/model"
	"gorm.io/gorm"
)

var (
	ErrDuplicateShortCode = errors.New("short code already exists")
	ErrNotFound           = errors.New("short code not found")
)

type URLRepository interface {
	Create(ctx context.Context, url *model.URL) error
	UpdateShortCode(ctx context.Context, id uint, shortCode string) error
	ExistsByShortCode(ctx context.Context, shortCode string) (bool, error)
	FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error)
	DeleteByShortCode(ctx context.Context, shortCode string) error
	FindAllShortCodes(ctx context.Context) ([]string, error)
	Transact(ctx context.Context, fn func(tx URLRepository) error) error
}

type urlRepository struct {
	db *gorm.DB
}

func NewURLRepository(db *gorm.DB) URLRepository {
	return &urlRepository{db: db}
}

func (r *urlRepository) Create(ctx context.Context, url *model.URL) error {
	return r.db.WithContext(ctx).Create(url).Error
}

func (r *urlRepository) UpdateShortCode(ctx context.Context, id uint, shortCode string) error {
	err := r.db.WithContext(ctx).
		Model(&model.URL{}).
		Where("id = ?", id).
		Update("short_code", shortCode).Error
	if err != nil {
		if isDuplicateKeyError(err) {
			return ErrDuplicateShortCode
		}
		return err
	}
	return nil
}

func (r *urlRepository) ExistsByShortCode(ctx context.Context, shortCode string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&model.URL{}).
		Where("short_code = ?", shortCode).
		Count(&count).Error
	return count > 0, err
}

func (r *urlRepository) FindByShortCode(ctx context.Context, shortCode string) (*model.URL, error) {
	var url model.URL
	err := r.db.WithContext(ctx).
		Where("short_code = ?", shortCode).
		First(&url).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	return &url, err
}

func (r *urlRepository) DeleteByShortCode(ctx context.Context, shortCode string) error {
	result := r.db.WithContext(ctx).
		Where("short_code = ?", shortCode).
		Delete(&model.URL{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// TODO: add pagination
func (r *urlRepository) FindAllShortCodes(ctx context.Context) ([]string, error) {
	var codes []string
	err := r.db.WithContext(ctx).
		Model(&model.URL{}).
		Where("short_code IS NOT NULL").
		Pluck("short_code", &codes).Error
	return codes, err
}

func (r *urlRepository) Transact(ctx context.Context, fn func(tx URLRepository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return fn(&urlRepository{db: tx})
	})
}

func isDuplicateKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
