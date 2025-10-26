package dns

import (
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"
)

func LookupHandler(c *fiber.Ctx) error {
	name := c.Query("name")
	typ := strings.ToUpper(c.Query("type", "A"))
	if name == "" {
		return c.Status(400).JSON(fiber.Map{"error":"use ?name=example.com&type=A|AAAA|MX|TXT|NS|CNAME"})
	}

	switch typ {
	case "A":
		ips, err := net.LookupIP(name)
		if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }
		var out []string
		for _, ip := range ips {
			if ip.To4() != nil { out = append(out, ip.String()) }
		}
		return c.JSON(fiber.Map{"A": out})

	case "AAAA":
		ips, err := net.LookupIP(name)
		if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }
		var out []string
		for _, ip := range ips {
			if ip.To16() != nil && ip.To4() == nil { out = append(out, ip.String()) }
		}
		return c.JSON(fiber.Map{"AAAA": out})

	case "MX":
		mx, err := net.LookupMX(name)
		if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }
		return c.JSON(mx)

	case "TXT":
		txt, err := net.LookupTXT(name)
		if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }
		return c.JSON(txt)

	case "NS":
		ns, err := net.LookupNS(name)
		if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }
		return c.JSON(ns)

	case "CNAME":
		cn, err := net.LookupCNAME(name)
		if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }
		return c.JSON(fiber.Map{"CNAME": cn})
	}

	return c.Status(400).JSON(fiber.Map{"error":"unsupported type"})
}

func ReverseHandler(c *fiber.Ctx) error {
	ip := c.Query("ip")
	if ip == "" {
		return c.Status(400).JSON(fiber.Map{"error":"use ?ip=8.8.8.8"})
	}
	ptr, err := net.LookupAddr(ip)
	if err != nil { return c.Status(500).JSON(fiber.Map{"error": err.Error()}) }
	return c.JSON(ptr)
}
