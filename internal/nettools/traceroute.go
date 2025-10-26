package nettools

import (
	"bytes"
	"os/exec"
	"runtime"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

func TracerouteHandler(c *fiber.Ctx) error {
	host := c.Query("host")
	max := c.QueryInt("max", 20)
	if host == "" { return c.Status(400).JSON(fiber.Map{"error":"use ?host=1.1.1.1&max=20"}) }

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("tracert", "-h", strconv.Itoa(max), host)
	} else {
		// try traceroute, fallback to tracepath
		cmd = exec.Command("sh", "-c", "command -v traceroute >/dev/null && traceroute -m "+strconv.Itoa(max)+" "+host+" || tracepath -m "+strconv.Itoa(max)+" "+host)
	}
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	_ = cmd.Run()

	return c.SendString(out.String())
}
