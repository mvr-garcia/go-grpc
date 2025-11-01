package handlers

import (
	"context"

	"github.com/mvr-garcia/go-grpc/internal/domain"
	"github.com/mvr-garcia/go-grpc/internal/ui/grpc/proto/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CategoryServer struct {
	pb.UnimplementedCategoryServiceServer
	repository domain.CategoryRepository
}

func NewCategoryServer(repo domain.CategoryRepository) pb.CategoryServiceServer {
	return &CategoryServer{repository: repo}
}

func (s *CategoryServer) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.Category, error) {
	// Prepare input data
	var description *string
	if req.GetDescription() != "" {
		desc := req.GetDescription()
		description = &desc
	}

	category := domain.Category{
		Name:        req.GetName(),
		Description: description,
	}

	// Create category
	createdCategory, err := s.repository.Create(category)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create category: %v", err)
	}

	// Prepare response
	descriptionValue := ""
	if createdCategory.Description != nil {
		descriptionValue = *createdCategory.Description
	}

	return &pb.Category{
		Id:          createdCategory.ID,
		Name:        createdCategory.Name,
		Description: descriptionValue,
	}, nil
}
