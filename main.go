package main

import(
  "context"
  "fmt"
  "os"

  "github.com/aws_audit/costExplorer"
  
  "github.com/aws/aws-sdk-go-v2/service/costexplorer/types"
)

func main() {
	// Use a background context for the API call
	ctx := context.Background()

	// --- Example Usage ---
	// Fetch daily costs aggregated by service for the last 7 days
	costData, err := CostExplorer.GetAWSCostData(
		ctx,
		30,                          // daysLookback
		types.GranularityDaily,     // granularity
		[]string{"SERVICE"},        // groupByDimensions
	)

	if err != nil {
		fmt.Printf("Failed to crawl AWS Cost Data: %v\n", err)
		// Exit with a non-zero status code on error
		os.Exit(1) 
	}
	
	// Process and display the results
  CostExplorer.DisplayCostSummary(costData)
}
