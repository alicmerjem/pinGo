package main

import (
	"fmt"
	"os"
	"time"
	"sync"

	"github.com/jackpal/gateway"
	probing "github.com/prometheus-community/pro-bing"
)

// ping sends one ping and returns how long it took, or ok=false if it failed
func ping(target string) (time.Duration, bool) {
	pinger, err := probing.NewPinger(target)

	if err != nil {
		return 0, false
	}

	pinger.Count = 1
	pinger.Timeout = time.Second
	pinger.SetPrivileged(true) // needed for windows

	if err := pinger.Run(); err != nil {
		return 0, false
	}

	stats := pinger.Statistics()
	if stats.PacketsRecv == 0 {
		return 0, false
	}
	return stats.AvgRtt, true
} 

type result struct {
	latency time.Duration
	ok		bool
}

// pingAll pings every target at the same time and waits for all of them
func pingAll(targets []string) []result {
	results := make([]result, len(targets))
	var wg sync.WaitGroup

	for i, t := range targets {
		wg.Go(func() {
			lat, ok := ping(t)
			results[i] = result{lat, ok}
		})
	}

	wg.Wait()
	return results
}

func main() {
	router, err := gateway.DiscoverGateway()
	if err != nil {
		fmt.Println("could not find your router:", err)
		os.Exit(1)
	}

	fmt.Println("pinGo")
	fmt.Println("router:", router)

	targets := []string{router.String(), "1.1.1.1", "8.8.8.8"}
	labels := []string{"router", "1.1.1.1", "8.8.8.8"}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		results := pingAll(targets)

		fmt.Print(time.Now().Format("15:04:05"), "  ")
		for i, r := range results {
			if r.ok {
				fmt.Printf("%s %dms   ", labels[i], r.latency.Milliseconds())
			} else {
				fmt.Printf("%s FAIL   ", labels[i])
			}
		}
		fmt.Println()

		<-ticker.C
	}
}