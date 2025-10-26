package nettools

import (
    "bytes"
    "strconv"
    "time"

    "github.com/gofiber/fiber/v2"
)

// BandwidthDownloadHandler streams a payload of size_mb megabytes
// to help the client measure download throughput.
func BandwidthDownloadHandler(c *fiber.Ctx) error {
    sizeMB := c.QueryInt("size_mb", 10)
    if sizeMB < 1 { sizeMB = 1 }
    if sizeMB > 200 { sizeMB = 200 } // hard cap to avoid excessive memory
    total := sizeMB * 1024 * 1024

    c.Set("Content-Type", "application/octet-stream")
    c.Set("Cache-Control", "no-store")
    c.Set("Content-Length", strconv.Itoa(total))

    // Allocate a buffer once, then send it.
    // Keep it simple and compatible across platforms.
    payload := bytes.Repeat([]byte{0xAA}, total)
    return c.SendStream(bytes.NewReader(payload))
}

// BandwidthUploadHandler reads request body to help measure upload throughput.
func BandwidthUploadHandler(c *fiber.Ctx) error {
    start := time.Now()
    body := c.Body() // Fiber buffers body; good enough for timing
    n := len(body)
    dur := time.Since(start).Seconds()
    // Protect against division by zero on extremely fast paths
    if dur <= 0 { dur = 0.000001 }
    mbit := (float64(n) * 8.0) / 1_000_000.0 / dur
    return c.JSON(fiber.Map{
        "bytes_received": n,
        "seconds": dur,
        "mbit_per_sec": mbit,
    })
}

