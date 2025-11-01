package grpc

import (
	"fmt"
	"log"
	"net"

	"github.com/mvr-garcia/go-grpc/config"
	"github.com/mvr-garcia/go-grpc/internal/domain"
	"github.com/mvr-garcia/go-grpc/internal/ui/grpc/handlers"
	"github.com/mvr-garcia/go-grpc/internal/ui/grpc/proto/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func RunServer(
	config *config.Config,
	courseRepo domain.CourseRepository,
	categoryRepo domain.CategoryRepository,
) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%s", config.GRPC.Port))
	if err != nil {
		panic(err)
	}

	server := grpc.NewServer()

	// Enable reflection for debugging (e.g., with Evans)
	reflection.Register(server)

	// inject category server
	categoryServer := handlers.NewCategoryServer(categoryRepo)
	pb.RegisterCategoryServiceServer(server, categoryServer)

	// inject course server
	courseServer := handlers.NewCourseServer(courseRepo)
	pb.RegisterCourseServiceServer(server, courseServer)

	// Start the gRPC server
	log.Printf("server grpc listening at %v", listener.Addr())
	if err := server.Serve(listener); err != nil {
		panic(err)
	}
}
