package main

import (
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gofiber/fiber/v2"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "9000"
	}

	listenAndServe(":" + addr)
}

func listenAndServe(address string) {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	app.Static("/", "./static")
	app.Get("*", func(c *fiber.Ctx) error {
		return c.SendFile("./static/index.html")
	})

	fmt.Println("*** Go exercise lib UI ***")
	fmt.Println("http://" + formatAddress(address))

	quit := make(chan os.Signal, 1)

	go func() {
		if err := app.Listen(address); err != nil {
			fmt.Println("server listening err:", err.Error())

			quit <- syscall.SIGINT
		}
	}()

	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	<-quit

	if err := app.Shutdown(); err != nil {
		fmt.Println("shutdown err:", err.Error())
	}
}

func formatAddress(address string) string {
	if parts := strings.SplitN(address, ":", 2); len(parts) == 2 && parts[0] == "" {
		return "localhost:" + parts[1]
	}

	return address
}
