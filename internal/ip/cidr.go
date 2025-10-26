package ip

import (
	"net"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type CIDRResp struct {
	IP           string `json:"ip"`
	Network      string `json:"network"`
	Broadcast    string `json:"broadcast"`
	FirstHost    string `json:"first_host"`
	LastHost     string `json:"last_host"`
	Mask         string `json:"mask"`
	Prefix       int    `json:"prefix"`
	TotalHosts   uint32 `json:"total_hosts"`
	UsableHosts  uint32 `json:"usable_hosts"`
}

func CIDRCalcHandler(c *fiber.Ctx) error {
	cidr := c.Query("cidr")
	if cidr == "" || !strings.Contains(cidr, "/") {
		return c.Status(400).JSON(fiber.Map{"error": "use ?cidr=192.168.1.10/24"})
	}
	ip, ipnet, err := net.ParseCIDR(cidr)
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": err.Error()})
	}

	mask := net.IP(ipnet.Mask).String()
	network := ipnet.IP

	// broadcast = network | ^mask
	var broadcast net.IP
	if ip4 := network.To4(); ip4 != nil {
		b := make(net.IP, len(ip4))
		for i := 0; i < 4; i++ {
			b[i] = ip4[i] | ^ipnet.Mask[i]
		}
		broadcast = b
	}

	first := incIP(network)
	last := decIP(broadcast)

	ones, bits := ipnet.Mask.Size()
	total := uint32(1) << uint32(bits-ones)
	usable := uint32(0)
	if bits == 32 && ones <= 30 {
		usable = total - 2
	}

	resp := CIDRResp{
		IP:         ip.String(),
		Network:    network.String(),
		Broadcast:  broadcast.String(),
		FirstHost:  first.String(),
		LastHost:   last.String(),
		Mask:       mask,
		Prefix:     ones,
		TotalHosts: total,
		UsableHosts: usable,
	}
	return c.JSON(resp)
}

func incIP(ip net.IP) net.IP {
	out := make(net.IP, len(ip.To4()))
	copy(out, ip.To4())
	for i := len(out)-1; i >= 0; i-- {
		out[i]++
		if out[i] != 0 { break }
	}
	return out
}
func decIP(ip net.IP) net.IP {
	out := make(net.IP, len(ip.To4()))
	copy(out, ip.To4())
	for i := len(out)-1; i >= 0; i-- {
		if out[i] > 0 {
			out[i]--
			break
		}
		out[i] = 255
	}
	return out
}

func MyIPHandler(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{"ip": c.IP(), "ips": c.IPs()})
}
