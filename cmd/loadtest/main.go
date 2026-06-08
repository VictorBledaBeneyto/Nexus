// Command loadtest spawns N concurrent WebSocket clients and measures
// throughput, latency, and error rate. No third-party load frameworks —
// just goroutines and channels.
//
// Usage:
//
//	go run ./cmd/loadtest \
//	  -url ws://localhost:8080/ws \
//	  -token <jwt> \
//	  -clients 1000 \
//	  -channel <channelId> \
//	  -duration 60s
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/url"
	"os"
	"sync"
	"sync/atomic"
	"time"

	gorilla "github.com/gorilla/websocket"

	proto "github.com/vicbl/pulsar/pkg/proto"
)

func main() {
	wsURL := flag.String("url", "ws://localhost:8080/ws", "WebSocket server URL")
	token := flag.String("token", "", "JWT access token")
	numClients := flag.Int("clients", 100, "number of concurrent clients")
	channelID := flag.String("channel", "", "channel ID to join and send messages to")
	duration := flag.Duration("duration", 60*time.Second, "test duration")
	flag.Parse()

	if *token == "" {
		fmt.Fprintln(os.Stderr, "error: -token is required")
		os.Exit(1)
	}
	if *channelID == "" {
		fmt.Fprintln(os.Stderr, "error: -channel is required")
		os.Exit(1)
	}

	u, err := url.Parse(*wsURL)
	if err != nil {
		log.Fatalf("invalid url: %v", err)
	}
	q := u.Query()
	q.Set("token", *token)
	u.RawQuery = q.Encode()

	var (
		totalSent   atomic.Int64
		totalErrors atomic.Int64
		latencies   = make([]int64, 0, 1024)
		latMu       sync.Mutex
	)

	stop := make(chan struct{})
	time.AfterFunc(*duration, func() { close(stop) })

	var wg sync.WaitGroup
	for i := 0; i < *numClients; i++ {
		wg.Add(1)
		go func(clientIdx int) {
			defer wg.Done()
			runClient(u.String(), *channelID, stop, &totalSent, &totalErrors, &latencies, &latMu)
		}(i)
		time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond) // stagger to avoid thundering-herd
	}

	ticker := time.NewTicker(10 * time.Second)
	go func() {
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				sent := totalSent.Load()
				errs := totalErrors.Load()
				latMu.Lock()
				lat := make([]int64, len(latencies))
				copy(lat, latencies)
				latencies = latencies[:0]
				latMu.Unlock()

				p50, p95, p99 := percentiles(lat)
				fmt.Printf("[stats] sent=%d errors=%d p50=%dms p95=%dms p99=%dms\n",
					sent, errs, p50, p95, p99)
			}
		}
	}()

	wg.Wait()
	ticker.Stop()

	sent := totalSent.Load()
	errs := totalErrors.Load()
	fmt.Printf("\n[final] total_sent=%d total_errors=%d error_rate=%.2f%%\n",
		sent, errs, float64(errs)/float64(max(sent, 1))*100)
}

func runClient(wsURL, channelID string, stop <-chan struct{},
	sent *atomic.Int64, errs *atomic.Int64, latencies *[]int64, latMu *sync.Mutex) {

	conn, _, err := gorilla.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		errs.Add(1)
		return
	}
	defer conn.Close()

	join, _ := json.Marshal(&proto.ClientMessage{
		JoinChannel: &proto.JoinChannel{ChannelID: channelID},
	})
	if err := conn.WriteMessage(gorilla.TextMessage, join); err != nil {
		errs.Add(1)
		return
	}

	// Drain inbound messages in a goroutine so the send loop doesn't block.
	go func() {
		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				return
			}
		}
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			start := time.Now()
			msg, _ := json.Marshal(&proto.ClientMessage{
				SendMessage: &proto.SendMessage{
					ChannelID: channelID,
					Content:   fmt.Sprintf("load test message at %s", time.Now().Format(time.RFC3339)),
				},
			})
			if err := conn.WriteMessage(gorilla.TextMessage, msg); err != nil {
				errs.Add(1)
				continue
			}
			latMu.Lock()
			*latencies = append(*latencies, time.Since(start).Milliseconds())
			latMu.Unlock()
			sent.Add(1)
		}
	}
}

func percentiles(lats []int64) (p50, p95, p99 int64) {
	if len(lats) == 0 {
		return 0, 0, 0
	}
	sorted := make([]int64, len(lats))
	copy(sorted, lats)
	// simple insertion sort — latency arrays are small
	for i := 1; i < len(sorted); i++ {
		for j := i; j > 0 && sorted[j-1] > sorted[j]; j-- {
			sorted[j-1], sorted[j] = sorted[j], sorted[j-1]
		}
	}
	n := len(sorted)
	p50 = sorted[n*50/100]
	p95 = sorted[n*95/100]
	p99 = sorted[n*99/100]
	return
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
