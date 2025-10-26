package nettools

import (
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v2"
)

type scanResult struct {
	Port  int    `json:"port"`
	State string `json:"state"`
}

func TCPScanHandler(c *fiber.Ctx) error {
	host := c.Query("host")
	ports := c.Query("ports", "1-1024")
	timeout := time.Duration(c.QueryInt("timeout_ms", 300)) * time.Millisecond
	if host == "" { return c.Status(400).JSON(fiber.Map{"error":"use ?host=scanme.nmap.org&ports=1-1024"}) }

	list, err := expandPorts(ports)
	if err != nil { return c.Status(400).JSON(fiber.Map{"error": err.Error()}) }

	results := make([]scanResult, 0, len(list))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, 200) // concurrency limit

	for _, p := range list {
		wg.Add(1)
		go func(port int) {
			defer wg.Done()
			sem <- struct{}{}
			defer func(){ <-sem }()
			conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, strconv.Itoa(port)), timeout)
			state := "closed"
			if err == nil {
				state = "open"
				conn.Close()
			}
			mu.Lock()
			results = append(results, scanResult{Port: port, State: state})
			mu.Unlock()
		}(p)
	}
	wg.Wait()

	sort.Slice(results, func(i, j int) bool { return results[i].Port < results[j].Port })
	return c.JSON(fiber.Map{"host": host, "results": results})
}

func expandPorts(spec string) ([]int, error) {
	var out []int
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			r := strings.SplitN(part, "-", 2)
			start, err1 := strconv.Atoi(r[0])
			end, err2 := strconv.Atoi(r[1])
			if err1 != nil || err2 != nil || start < 1 || end < start { return nil, fiber.NewError(400, "invalid port range") }
			for p := start; p <= end; p++ { out = append(out, p) }
		} else {
			p, err := strconv.Atoi(part)
			if err != nil || p < 1 { return nil, fiber.NewError(400, "invalid port") }
			out = append(out, p)
		}
	}
	return out, nil
}
