package CostExplorer

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials" // <--- New Import for static credentials
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
)

// AWS_REGION is the region to use for the Cost Explorer client.
// Cost Explorer is generally global, but the SDK requires a region specification.
const AWS_REGION = "us-east-1" 
const DATE_FORMAT = "2006-01-02" // Go's required reference time for date formatting

func GetAWSCostData(ctx context.Context, daysLookback int, granularity types.Granularity, groupByDimensions []string) (*costexplorer.GetCostAndUsageOutput, error) {
	
	// --- IAM Credential Loading Logic ---
	accessKeyID := os.Getenv("AWS_ACCESS_KEY_ID")
	secretAccessKey := os.Getenv("AWS_SECRET_ACCESS_KEY")

	var cfg aws.Config
	var err error

	if accessKeyID != "" && secretAccessKey != "" {
		// 1. Explicitly use credentials found in environment variables
		log.Println("Using explicit IAM credentials (AWS_ACCESS_KEY_ID/AWS_SECRET_ACCESS_KEY) from environment variables.")
		
		// Create a static credentials provider
		creds := credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, "")
		
		// Load configuration, overriding the credentials provider
		cfg, err = config.LoadDefaultConfig(ctx, 
			config.WithRegion(AWS_REGION),
			config.WithCredentialsProvider(creds),
		)
	} else {
		// 1. Fallback to default AWS Configuration chain
		log.Println("Explicit IAM credentials not found. Falling back to default configuration chain (e.g., shared config, IAM role).")
		cfg, err = config.LoadDefaultConfig(ctx, config.WithRegion(AWS_REGION))
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS configuration: %w", err)
	}
	// --- End of Credential Loading Logic ---

	// 2. Initialize the AWS client for Cost Explorer (CE)
	client := costexplorer.NewFromConfig(cfg)

	// 3. Define the time period
	// End date is today (exclusive, per CE API documentation)
	endDate := time.Now().Format(DATE_FORMAT) 
	// Start date is 'daysLookback' days ago (inclusive)
	startDate := time.Now().AddDate(0, 0, -daysLookback).Format(DATE_FORMAT)

	fmt.Printf("Querying costs from %s to %s...\n", startDate, endDate)

	// 4. Define the group-by configuration
	var groupByConfig []types.GroupDefinition
	for _, dim := range groupByDimensions {
		groupByConfig = append(groupByConfig, types.GroupDefinition{
			Type: types.GroupDefinitionTypeDimension,
			Key:  aws.String(dim),
		})
	}

	// 5. Construct the API input
	input := &costexplorer.GetCostAndUsageInput{
		TimePeriod: &types.DateInterval{
			Start: aws.String(startDate),
			End:   aws.String(endDate),
		},
		Granularity: granularity,
		Metrics: []string{
			"BlendedCost", // Common cost metric. Other options: "UnblendedCost", "UsageQuantity"
		},
		GroupBy: groupByConfig,
	}

	// 6. Call the Cost Explorer API
	response, err := client.GetCostAndUsage(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("error calling GetCostAndUsage: %w", err)
	}

	return response, nil
}

