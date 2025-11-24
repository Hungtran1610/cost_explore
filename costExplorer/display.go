package CostExplorer

import (
	"fmt"
	"log"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/costexplorer"
)

func DisplayCostSummary(response *costexplorer.GetCostAndUsageOutput) {
	if response == nil || len(response.ResultsByTime) == 0 {
		fmt.Println("No valid data received.")
		return
	}

	fmt.Println("\n--- AWS Cost Summary ---")

	// Iterate through the time periods returned
	for _, timeResult := range response.ResultsByTime {
		start := aws.ToString(timeResult.TimePeriod.Start)
		end := aws.ToString(timeResult.TimePeriod.End)

		fmt.Printf("\nPeriod: %s to %s\n", start, end)

		// Iterate through the groups (e.g., services) within that time period
		for _, group := range timeResult.Groups {
			// The name of the group dimension (e.g., 'Amazon EC2')
			groupName := ""
			if len(group.Keys) > 0 {
				groupName = group.Keys[0]
			}

			// Extract the cost metric
			metric, ok := group.Metrics["BlendedCost"]
			if !ok {
				continue // Skip if BlendedCost is missing
			}

			costAmountStr := aws.ToString(metric.Amount)
			costUnit := aws.ToString(metric.Unit)

			// Convert cost amount string to float for formatting
			costAmount, err := strconv.ParseFloat(costAmountStr, 64)
			if err != nil {
				log.Printf("Warning: Could not parse cost amount %s: %v", costAmountStr, err)
				costAmount = 0.0
			}

			fmt.Printf("  - %s: %.2f %s\n", groupName, costAmount, costUnit)
		}
	}

	fmt.Println("\n--- End of Summary ---")
}
