package scategory

import (
	"context"
	"fmt"
	"time"

	"github.com/gofrs/uuid"

	"github.com/mahkamovvlad/catalog-service/internal/app/entity"
	"github.com/mahkamovvlad/catalog-service/internal/app/repository"
	"github.com/mahkamovvlad/catalog-service/internal/app/service"
)

type srv struct {
	repoCategory repository.Category
	repoProduct  repository.Product
}

func NewService(repoCategory repository.Category, repoProduct repository.Product) service.Category {
	return &srv{
		repoCategory: repoCategory,
		repoProduct:  repoProduct,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestCategoryCreate) (entity.Category, error) {
	var result entity.Category

	err := s.repoCategory.InsideTx(ctx, func(ctx context.Context) error {
		existing, err := s.repoCategory.List(ctx, &req.Name)
		if err != nil {
			return fmt.Errorf("failed to check category existence: %w", err)
		}
		if len(existing) > 0 {
			return entity.ErrAlreadyExists
		}

		now := time.Now()
		category := entity.Category{
			GUID:      uuid.Must(uuid.NewV4()),
			Name:      req.Name,
			CreatedAt: now,
			UpdatedAt: now,
		}

		if err := s.repoCategory.Create(ctx, category); err != nil {
			return fmt.Errorf("failed to create category in DB: %w", err)
		}

		result = category
		return nil
	})
	if err != nil {
		return entity.Category{}, err
	}
	return result, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Category, error) {
	return s.repoCategory.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestCategoryUpdate) (entity.Category, error) {
	var result entity.Category

	err := s.repoCategory.InsideTx(ctx, func(ctx context.Context) error {
		existing, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{guid})
		if err != nil {
			return fmt.Errorf("failed to get category by GUID: %w", err)
		}
		if len(existing) == 0 {
			return entity.ErrNotFound
		}

		category := existing[0]
		if req.Name != "" && req.Name != category.Name {
			byName, err := s.repoCategory.List(ctx, &req.Name)
			if err != nil {
				return fmt.Errorf("failed to check category name uniqueness: %w", err)
			}
			if len(byName) > 0 {
				return entity.ErrAlreadyExists
			}
			category.Name = req.Name
		}

		category.UpdatedAt = time.Now()

		if err := s.repoCategory.Update(ctx, category); err != nil {
			return fmt.Errorf("failed to update category in DB: %w", err)
		}

		result = category
		return nil
	})
	if err != nil {
		return entity.Category{}, err
	}
	return result, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	err := s.repoCategory.InsideTx(ctx, func(ctx context.Context) error {
		existing, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{guid})
		if err != nil {
			return fmt.Errorf("failed to get category by GUID: %w", err)
		}
		if len(existing) == 0 {
			return entity.ErrNotFound
		}

		products, err := s.repoProduct.List(ctx, nil, &guid, nil, nil)
		if err != nil {
			return err
		}
		if len(products) > 0 {
			return entity.ErrCategoryHasProducts
		}

		return s.repoCategory.Delete(ctx, guid)
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *srv) List(ctx context.Context) ([]entity.Category, error) {
	return s.repoCategory.List(ctx, nil)
}
