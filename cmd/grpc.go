package cmd

import (
	"fmt"
	"log"

	"github.com/mvr-garcia/go-grpc/config"
	"github.com/mvr-garcia/go-grpc/internal/infra"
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
		_ = infra.NewCategoryAdapter(db)
		_ = infra.NewCourseAdapter(db)

		// Start gRPC server
		fmt.Println("todo")
	},
}

func init() {
	rootCmd.AddCommand(grpcCmd)
}
