package nettools

import (
	"bytes"
	"os/exec"
	"runtime"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
)

func PingHandler(c *fiber.Ctx) error {
	host := c.Query("host")
	count := c.QueryInt("count", 3)
	if host == "" { return c.Status(400).JSON(fiber.Map{"error":"use ?host=1.1.1.1&count=3"}) }

	// Fallback via system ping (portable, no raw socket privileges needed)
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("ping", "-n", strconv.Itoa(count), host)
	} else {
		cmd = exec.Command("ping", "-c", strconv.Itoa(count), "-W", "2", host)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	_ = cmd.Run()

	return c.JSON(fiber.Map{
		"host": host,
		"count": count,
		"ts": time.Now().UTC(),
		"output": out.String(),
	})
}
