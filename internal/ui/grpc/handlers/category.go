package handlers

import (
	"context"

	"github.com/mvr-garcia/go-grpc/internal/domain"
	"github.com/mvr-garcia/go-grpc/internal/ui/grpc/proto/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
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

func (s *CategoryServer) ListCategories(_ *emptypb.Empty, stream pb.CategoryService_ListCategoriesServer) error {
	categories, err := s.repository.FindAll()
	if err != nil {
		return status.Errorf(codes.Internal, "failed to list categories: %v", err)
	}

	for _, category := range categories {
		descriptionValue := ""
		if category.Description != nil {
			descriptionValue = *category.Description
		}

		err := stream.Send(&pb.Category{
			Id:          category.ID,
			Name:        category.Name,
			Description: descriptionValue,
		})
		if err != nil {
			return status.Errorf(codes.Internal, "failed to send category: %v", err)
		}
	}

	return nil
}
