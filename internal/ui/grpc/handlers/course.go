package handlers

import (
	"context"

	"github.com/mvr-garcia/go-grpc/internal/domain"
	"github.com/mvr-garcia/go-grpc/internal/ui/grpc/proto/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CourseServer struct {
	pb.UnimplementedCourseServiceServer
	repository domain.CourseRepository
}

func NewCourseServer(repo domain.CourseRepository) pb.CourseServiceServer {
	return &CourseServer{repository: repo}
}

func (s *CourseServer) CreateCourse(ctx context.Context, req *pb.CreateCourseRequest) (*pb.Course, error) {
	// Prepare input data
	var description *string
	if req.GetDescription() != "" {
		desc := req.GetDescription()
		description = &desc
	}

	course := domain.Course{
		Name:        req.GetName(),
		Description: description,
	}

	// Create course
	createdCourse, err := s.repository.Create(course)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to create course: %v", err)
	}

	// Prepare response
	descriptionValue := ""
	if createdCourse.Description != nil {
		descriptionValue = *createdCourse.Description
	}

	return &pb.Course{
		Id:          createdCourse.ID,
		Name:        createdCourse.Name,
		Description: descriptionValue,
	}, nil
}
