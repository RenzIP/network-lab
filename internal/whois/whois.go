package whois

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
)

func query(server, q string) (string, error) {
	conn, err := net.DialTimeout("tcp", server+":43", 5*time.Second)
	if err != nil { return "", err }
	defer conn.Close()
	_, _ = conn.Write([]byte(q + "\r\n"))
	var b strings.Builder
	sc := bufio.NewScanner(conn)
	for sc.Scan() {
		b.WriteString(sc.Text()+"\n")
	}
	return b.String(), sc.Err()
}

func Handler(c *fiber.Ctx) error {
	q := c.Query("query")
	if q == "" { return c.Status(400).JSON(fiber.Map{"error":"use ?query=example.com or IP"}) }

	// Step 1: ask IANA for referral
	resp, err := query("whois.iana.org", q)
	if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }

	server := "whois.iana.org"
	for _, line := range strings.Split(resp, "\n") {
		if strings.HasPrefix(strings.ToLower(line), "refer:") || strings.Contains(strings.ToLower(line), "whois:") {
			f := strings.Fields(line)
			if len(f) > 1 { server = strings.TrimSpace(f[len(f)-1]); break }
		}
	}
	// Step 2: ask referred server
	resp2, _ := query(server, q)
	out := fmt.Sprintf("## Server: %s\n\n%s", server, resp2)
	return c.SendString(out)
}
