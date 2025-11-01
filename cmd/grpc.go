package cmd

import (
	"log"

	"github.com/mvr-garcia/go-grpc/config"
	"github.com/mvr-garcia/go-grpc/internal/infra"
	"github.com/mvr-garcia/go-grpc/internal/ui/grpc"
	"github.com/spf13/cobra"
)

var grpcCmd = &cobra.Command{
	Use:   "grpc-api",
	Short: "Start the grpc api server",
	Run: func(cmd *cobra.Command, args []string) {
		// Load config
		config := config.LoadConfig()

		// Get DB connection
		db, err := infra.GetDB(config.Database.Driver, config.Database.DSN)
		if err != nil {
			log.Fatal("failed to connect to db:", err)
		}

		// Initialize repositories
		categoryRepo := infra.NewCategoryAdapter(db)
		courseRepo := infra.NewCourseAdapter(db)

		// Start gRPC server
		grpc.RunServer(config, courseRepo, categoryRepo)
	},
}

func init() {
	rootCmd.AddCommand(grpcCmd)
}
