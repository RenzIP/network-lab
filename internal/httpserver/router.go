package httpserver

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/renzip/network-lab/internal/dns"
	"github.com/renzip/network-lab/internal/ip"
	"github.com/renzip/network-lab/internal/nettools"
	"github.com/renzip/network-lab/internal/whois"
	"github.com/renzip/network-lab/internal/ws"
)

func RegisterRoutes(app *fiber.App) {
	// Static & index
	app.Static("/static", "./web/static")
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendFile("./web/templates/index.html")
	})

	api := app.Group("/api")

	// IP & CIDR
	api.Get("/ip/cidr", ip.CIDRCalcHandler)
	api.Get("/ip/me", ip.MyIPHandler)

	// DNS
	api.Get("/dns/lookup", dns.LookupHandler)
	api.Get("/dns/reverse", dns.ReverseHandler)

	// WHOIS
	api.Get("/whois", whois.Handler)

	// Net tools
	api.Get("/net/ping", nettools.PingHandler)
	api.Get("/net/traceroute", nettools.TracerouteHandler)
	api.Get("/net/bw/download", nettools.BandwidthDownloadHandler)
	api.Post("/net/bw/upload", nettools.BandwidthUploadHandler)

	// Scan
	api.Get("/scan/tcp", nettools.TCPScanHandler)

	// HTTP inspector
	api.All("/http/inspect", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"method": c.Method(),
			"ip":     c.IP(),
			"ips":    c.IPs(),
			"ua":     string(c.Request().Header.UserAgent()),
			"headers": c.GetReqHeaders(),
		})
	})

	// WebSocket
	app.Get("/ws/echo", websocket.New(ws.Echo))
}
