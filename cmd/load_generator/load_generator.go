package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
)

func main() {
	// Config flags
	serverAddr := flag.String("addr", "127.0.0.1:12345", "UDP server address")
	numClients := flag.Int("clients", 1, "Number of concurrent clients")
	packetsPerSec := flag.Int("pps", 1, "Packets per second per client")
	packetSize := flag.Int("size", 128, "Packet size in bytes")
	numPackets := flag.Int("packets", 10, "Number of packets per client")
	flag.Parse()

	fmt.Printf(
		"🚀 Starting load test:\n"+
			"----------------------------------------------------\n"+
			"   Server Address: %s\n"+
			"   Clients:        %d\n"+
			"   Packets/sec:    %d\n"+
			"   Packet Size:    %d bytes\n"+
			"   Packets/Client: %d\n"+
			"----------------------------------------------------\n",
		*serverAddr, *numClients, *packetsPerSec, *packetSize, *numPackets,
	)

	// init variables
	conns := make([]net.Conn, *numClients)
	stop := make(chan struct{})
	rec := make([]int, *numClients)
	sent := make([]int, *numClients)
	interval := time.Second / time.Duration(*packetsPerSec)
	packet := make([]byte, *packetSize)
	rand.Read(packet)

	fmt.Print("Press enter to init connections...")
	fmt.Scanln()
	// init connections
	for i := range *numClients {
		conn, err := net.Dial("udp", *serverAddr)
		if err != nil {
			fmt.Println("failed to initialize clients")
			return
		}
		defer conn.Close()
		conns[i] = conn
	}

	var wg sync.WaitGroup
	wg.Add(*numClients)

	fmt.Print("Press enter to start listeners...")
	fmt.Scanln()
	// start listeners
	for i := range *numClients {
		conn := conns[i]
		go func() {
			buffer := make([]byte, 2048)
			for {
				select {
				case <-stop:
					wg.Done()
					return
				default:
					conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
					n, err := conn.Read(buffer)
					if err == nil && n > 0 {
						rec[i]++
					} else if ne, ok := err.(net.Error); ok && !ne.Timeout() {
						log.Println(err)
					}
				}
			}
		}()
	}

	fmt.Print("Press enter to start generators...")
	fmt.Scanln()
	// start generating
	for i := range *numClients {
		conn := conns[i]
		go func() {
			for range *numPackets {
				_, err := conn.Write(packet)
				if err != nil {
					continue
				}
				sent[i]++
				time.Sleep(interval)
			}
		}()
	}

	fmt.Println("Press Ctrl+C to stop listeners and close connections...")
	fmt.Print("----------------------------------------------------\n")
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	sigint := make(chan os.Signal, 1) // channel for OS signals
	signal.Notify(sigint, syscall.SIGINT)
	fmt.Print(strings.Repeat("\n", *numClients))

loop1:
	for {
		select {
		case <-ticker.C:
			fmt.Printf("\033[%dA\r", *numClients)
			for i := range *numClients {
				fmt.Printf("C%d - S: %d - R: %d\n", i, sent[i], rec[i])
			}
		case <-sigint:
			break loop1
		}
	}

	close(stop)
	wg.Wait()

	for i := range *numClients {
		log.Printf("C%d - S: %d - R: %d", i, sent[i], rec[i])
	}

}

// func main() {
// 	for i := range 10 {
// 		a := i
// 		go func() {
// 			time.Sleep(1 * time.Second)
// 			fmt.Println(a)
// 		}()
// 	}
// 	time.Sleep(5 * time.Second)
// }
