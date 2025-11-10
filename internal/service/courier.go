package service

import (
	"context"
	"errors"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/repository"
)

type CourierService struct {
	courierRepository CourierRepository
}

func NewCourierService(courierRepository CourierRepository) *CourierService {
	return &CourierService{courierRepository: courierRepository}
}

func (s *CourierService) Create(ctx context.Context, data model.CourierCreate) (*model.CourierDB, error) {
	if data.Name == "" || data.Phone == "" {
		return nil, ErrArgumentMissing
	}

	courier := &model.CourierDB{
		Name:   data.Name,
		Phone:  data.Phone,
		Status: model.CourierStatusAvailable,
	}

	created, err := s.courierRepository.Create(ctx, courier)
	if err != nil {
		if errors.Is(err, repository.ErrPhoneExists) {
			return nil, ErrPhoneExists
		}
		return nil, err
	}

	return created, nil
}

func (s *CourierService) Get(ctx context.Context, id int) (*model.CourierDB, error) {
	if id <= 0 {
		return nil, ErrInvalidId
	}

	courier, err := s.courierRepository.Get(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrCourierNotFound) {
			return nil, ErrCourierNotFound
		}
		return nil, err
	}

	return courier, nil
}

func (s *CourierService) GetAll(ctx context.Context) ([]*model.CourierDB, error) {
	couriers, err := s.courierRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	return couriers, nil
}

func (s *CourierService) Update(ctx context.Context, data model.CourierUpdate) (*model.CourierDB, error) {
	if data.ID <= 0 {
		return nil, errors.New("invalid id")
	}

	courier := &model.CourierDB{
		ID:     data.ID,
		Name:   data.Name,
		Phone:  data.Phone,
		Status: data.Status,
	}

	updated, err := s.courierRepository.Update(ctx, courier)
	if err != nil {
		return nil, err
	}

	return updated, nil
}
