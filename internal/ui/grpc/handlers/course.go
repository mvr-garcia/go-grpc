package handlers

import (
	"context"

	"github.com/mvr-garcia/go-grpc/internal/domain"
	"github.com/mvr-garcia/go-grpc/internal/ui/grpc/proto/pb"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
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
		CategoryID:  req.GetCategoryId(),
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
		CategoryId:  createdCourse.CategoryID,
	}, nil
}

func (s *CourseServer) ListCourses(_ *emptypb.Empty, stream pb.CourseService_ListCoursesServer) error {
	courses, err := s.repository.FindAll()
	if err != nil {
		return status.Errorf(codes.Internal, "failed to list courses: %v", err)
	}

	for _, course := range courses {
		descriptionValue := ""
		if course.Description != nil {
			descriptionValue = *course.Description
		}

		err := stream.Send(&pb.Course{
			Id:          course.ID,
			Name:        course.Name,
			Description: descriptionValue,
			CategoryId:  course.CategoryID,
		})
		if err != nil {
			return status.Errorf(codes.Internal, "failed to send course: %v", err)
		}
	}

	return nil
}
