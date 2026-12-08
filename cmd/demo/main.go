package main

import (
	"fmt"
	"log"

	"github.com/simoouahbiGHALINOA/eco-marine-analytics-engine/internal/analyticsengine"
)

func main() {
	result, err := analyticsengine.Execute([]analyticsengine.Command{
		{ID: "primary", Action: "port-event", Priority: 5},
		{ID: "secondary", Action: "port-event", Priority: 2},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Marine operations: %v\n", result.Accepted)
}
