package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/miekg/unbound"
	"github.com/timtadh/getopt"
)

type (
	Result struct {
		Domain       string
		OriginalLine string
		Addresses    []string
		Err          error
	}

	DNSServerRing struct {
		index   int
		servers []string
	}
)

const (
	MaxAttempts       = 3
	Concurrency       = 250
	LookupTimeoutSecs = 5
)

var (
	domainCleanerRe = regexp.MustCompile(`^([0-9]+,)?([^\/]*)(?:\/.*)?$`)
	preserveInput   = false
	outputLock      sync.Mutex
	ch              = make(chan Result, Concurrency)
	unboundInst     = unbound.New()
)

func init() {
	unboundInst.ResolvConf("/etc/resolv.conf")
}

func (r *DNSServerRing) Next() string {
	if r.index < 0 || r.index+1 >= len(r.servers) {
		r.index = 0
	} else {
		r.index++
	}
	return r.servers[r.index]
}

// Load DNS servers from file, fallback to defaults if file missing or empty
func LoadDNSServers(filename string) *DNSServerRing {
	var servers []string
	file, err := os.Open(filename)
	if err == nil {
		defer file.Close()
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			s := strings.TrimSpace(scanner.Text())
			if s != "" {
				servers = append(servers, s)
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "warning: reading %s failed: %v\n", filename, err)
		}
	}

	if len(servers) == 0 {
		servers = []string{"8.8.8.8", "8.8.4.4", "1.1.1.1", "1.0.0.1"}
	}
	return &DNSServerRing{index: -1, servers: servers}
}

func resolve(line string, attempt int, ring *DNSServerRing) {
	domain := domainCleanerRe.ReplaceAllString(line, "$2")
	cleanLine := domainCleanerRe.ReplaceAllString(line, "$1$2")
	var addresses []string
	var err error

	done := make(chan error)
	go func() {
		addresses, err = unboundInst.LookupHost(domain)
		done <- err
	}()

	select {
	case err = <-done:
		if err != nil && attempt < MaxAttempts {
			resolve(line, attempt+1, ring)
			return
		}
	case <-time.After(LookupTimeoutSecs * time.Second):
		err = fmt.Errorf("timed out for \"%s\" after %d seconds", domain, LookupTimeoutSecs)
	}

	ch <- Result{Domain: domain, OriginalLine: cleanLine, Addresses: addresses, Err: err}
}

func worker(tasks chan string, ring *DNSServerRing, wg *sync.WaitGroup) {
	defer wg.Done()
	for line := range tasks {
		resolve(line, 1, ring)
	}
}

func SyncPrint(msg string, args ...interface{}) {
	outputLock.Lock()
	fmt.Printf(msg, args...)
	os.Stdout.Sync()
	outputLock.Unlock()
}

func main() {
	defer unboundInst.Destroy()

	leftovers, opts, err := getopt.GetOpt(os.Args[1:], "p", []string{"preserve"})
	if err != nil {
		SyncPrint("error: %v\n", err)
		return
	} else if len(leftovers) > 0 {
		SyncPrint("error: unrecognized parameter: %s\n", leftovers)
		return
	}

	if len(opts) > 0 && opts[0].Opt() == "-p" {
		preserveInput = true
	}

	ring := LoadDNSServers("dns_servers.txt")

	lines := ReadLines(func(line string) string {
		return strings.TrimSpace(line)
	})

	taskChan := make(chan string, Concurrency)
	wg := new(sync.WaitGroup)

	for i := 0; i < Concurrency; i++ {
		wg.Add(1)
		go worker(taskChan, ring, wg)
	}

	// Goroutine to read results from channel
	go func(numLines int) {
		count := 0
		for res := range ch {
			if res.Err != nil {
				SyncPrint("failed :: domain=%s :: error=%s\n", res.Domain, res.Err)
			}
			output := res.Addresses
			if preserveInput {
				SyncPrint("%s %s\n", res.OriginalLine, strings.Join(output, " "))
			} else {
				SyncPrint("%s %s\n", res.Domain, strings.Join(output, " "))
			}
			count++
			if count >= numLines {
				break
			}
		}
	}(len(lines))

	for _, line := range lines {
		taskChan <- line
	}
	close(taskChan)
	wg.Wait()
}
