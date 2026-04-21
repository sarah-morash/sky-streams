package main

import (
	"context"
	"fmt"
	"time"

	"github.com/sarah-morash/sky-streams/module/1/cmd/sky-streams/internal/poller"
)

func main() {
	fmt.Println("Hello, World!")

	pollChan := make(chan string)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	p := poller.New("https://opensky-network.org/api/flights/all")
	go p.Start(ctx, 1*time.Second, pollChan)

	for data := range pollChan {
		fmt.Println(data)
	}

	// Create a  basic Go application that listens on port 7000 and has a status endpoint
	// Its common for Go to put binaries under a cmd directory
	// Create a process to consume the wikipedia recent changes stream https://stream.wikimedia.org/v2/stream/recentchange and log these to stdout. (You can apply the content-type: application/json headers to work with json if you want to)
	// Replace the logs, with an in-memory /stats endpoint that a user can hit to get the latest stats on what we’ve processed

	// Create tests for your application (if you didn’t already)
	// Run tests with the race detector on (-race)
}
