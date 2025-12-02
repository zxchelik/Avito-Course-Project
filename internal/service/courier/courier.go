package courier

import (
	"context"
	"github.com/Avito-courses/course-go-avito-zxchelik.git/internal/model"
)

type CourierService struct {
	courierRepository courierRepository
}

func NewCourierService(courierRepository courierRepository) *CourierService {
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
		return nil, mapRepositoryError(err)
	}

	return created, nil
}

func (s *CourierService) Get(ctx context.Context, id int) (*model.CourierDB, error) {
	if id <= 0 {
		return nil, ErrInvalidId
	}

	courier, err := s.courierRepository.Get(ctx, id)
	if err != nil {
		return nil, mapRepositoryError(err)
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
		return nil, ErrInvalidId
	}

	courier := &model.CourierDB{
		ID:     data.ID,
		Name:   data.Name,
		Phone:  data.Phone,
		Status: data.Status,
	}

	updated, err := s.courierRepository.Update(ctx, courier)
	if err != nil {
		return nil, mapRepositoryError(err)
	}

	return updated, nil
}
