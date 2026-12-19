package sproduct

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
	repoProduct  repository.Product
	repoCategory repository.Category
}

func NewService(repoProduct repository.Product, repoCategory repository.Category) service.Product {
	return &srv{
		repoProduct:  repoProduct,
		repoCategory: repoCategory,
	}
}

func (s *srv) Create(ctx context.Context, req entity.RequestProductCreate) (entity.Product, error) {
	var result entity.Product

	err := s.repoProduct.InsideTx(ctx, func(ctx context.Context) error {
		cats, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
		if err != nil {
			return fmt.Errorf("failed to get product by GUID: %w", err)
		}
		if len(cats) == 0 {
			return entity.ErrNotFound
		}

		byName, err := s.repoProduct.List(ctx, &req.Name, nil, nil, nil)
		if err != nil {
			return fmt.Errorf("failed to check product name uniqueness: %w", err)
		}
		if len(byName) > 0 {
			return entity.ErrAlreadyExists
		}

		now := time.Now()
		product := entity.Product{
			GUID:         uuid.Must(uuid.NewV4()),
			Name:         req.Name,
			Description:  req.Description,
			Price:        req.Price,
			CategoryGUID: req.CategoryGUID,
			CreatedAt:    now,
			UpdatedAt:    now,
		}

		if err := s.repoProduct.Create(ctx, product); err != nil {
			return fmt.Errorf("failed to create product in DB: %w", err)
		}

		result = product
		return nil
	})
	if err != nil {
		return entity.Product{}, err
	}
	return result, nil
}

func (s *srv) GetByGUIDs(ctx context.Context, guids []uuid.UUID) ([]entity.Product, error) {
	return s.repoProduct.GetByGUIDs(ctx, guids)
}

func (s *srv) Update(ctx context.Context, guid uuid.UUID, req entity.RequestProductUpdate) (entity.Product, error) {
	var result entity.Product

	err := s.repoProduct.InsideTx(ctx, func(ctx context.Context) error {
		existing, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
		if err != nil {
			return fmt.Errorf("failed to get product by GUID: %w", err)
		}
		if len(existing) == 0 {
			return entity.ErrNotFound
		}

		product := existing[0]

		if req.Name != "" && req.Name != product.Name {
			byName, err := s.repoProduct.List(ctx, &req.Name, nil, nil, nil)
			if err != nil {
				return fmt.Errorf("failed to check product name uniqueness: %w", err)
			}
			if len(byName) > 0 {
				return entity.ErrAlreadyExists
			}
			product.Name = req.Name
		}

		if !req.CategoryGUID.IsNil() && req.CategoryGUID != product.CategoryGUID {
			cats, err := s.repoCategory.GetByGUIDs(ctx, []uuid.UUID{req.CategoryGUID})
			if err != nil {
				return fmt.Errorf("failed to get category by GUID: %w", err)
			}
			if len(cats) == 0 {
				return entity.ErrNotFound
			}
			product.CategoryGUID = req.CategoryGUID
		}

		if req.Description != nil {
			product.Description = req.Description
		}
		if req.Price > 0 {
			product.Price = req.Price
		}

		product.UpdatedAt = time.Now()

		if err := s.repoProduct.Update(ctx, product); err != nil {
			return fmt.Errorf("failed to update product in DB: %w", err)
		}

		result = product
		return nil
	})
	if err != nil {
		return entity.Product{}, err
	}
	return result, nil
}

func (s *srv) Delete(ctx context.Context, guid uuid.UUID) error {
	err := s.repoProduct.InsideTx(ctx, func(ctx context.Context) error {
		existing, err := s.repoProduct.GetByGUIDs(ctx, []uuid.UUID{guid})
		if err != nil {
			return fmt.Errorf("failed to get product by GUID: %w", err)
		}
		if len(existing) == 0 {
			return entity.ErrNotFound
		}

		return s.repoProduct.Delete(ctx, guid)
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *srv) List(ctx context.Context, req entity.RequestProductList) ([]entity.Product, error) {
	return s.repoProduct.List(ctx, nil, req.CategoryGUID, req.MinPrice, req.MaxPrice)
}
