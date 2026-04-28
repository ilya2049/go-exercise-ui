package main

import (
	"bufio"
	"embed"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gofiber/fiber/v2"
)

//go:embed index.html
var staticFiles embed.FS

var addr = flag.String("addr", ":9000", "listening address")

func main() {
	flag.Parse()

	exercises := newExerciseFs()
	if err := exercises.load(); err != nil {
		fmt.Println("load exercises:", err)
		return
	}
	if err := listenAndServe(*addr, exercises); err != nil {
		fmt.Println("listen and serve:", err)
	}
}

func listenAndServe(addr string, e *exerciseFs) error {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/", func(c *fiber.Ctx) error {
		h, err := staticFiles.ReadFile("index.html")
		if err != nil {
			return c.Status(500).SendString(err.Error())
		}
		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.Send(h)
	})
	app.Get("/api/sections", func(c *fiber.Ctx) error { return c.JSON(e.sectionNames()) })
	app.Get("/api/sections/:s", func(c *fiber.Ctx) error { return c.JSON(e.getBySectionName(c.Params("s"))) })
	fmt.Println("*** Go exercise lib UI ***\nhttp://" + formatAddress(addr))
	quit := make(chan os.Signal, 1)
	go func() {
		if err := app.Listen(addr); err != nil {
			fmt.Println("server listening err:", err)
			quit <- syscall.SIGINT
		}
	}()
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)
	<-quit
	return app.Shutdown()
}

func formatAddress(addr string) string {
	if p := strings.SplitN(addr, ":", 2); len(p) == 2 && p[0] == "" {
		return "localhost:" + p[1]
	}
	return addr
}

type exerciseFs struct{ sections map[string][]exercise }

func newExerciseFs() *exerciseFs { return &exerciseFs{sections: map[string][]exercise{}} }
func (fs *exerciseFs) sectionNames() (result []string) {
	for name := range fs.sections {
		result = append(result, name)
	}
	return
}
func (fs *exerciseFs) getBySectionName(name string) []exercise { return fs.sections[name] }
func (fs *exerciseFs) load() error {
	dir, err := os.ReadDir(".")
	if err != nil {
		return fmt.Errorf("parse lib dir: %w", err)
	}
	for _, file := range dir {
		if file.IsDir() {
			s, err := parseSection("./"+file.Name(), file.Name())
			if err != nil {
				return err
			}
			fs.sections[s.name] = s.exercise
		}
	}
	return nil
}

type section struct {
	name     string
	exercise []exercise
}

func parseSection(dir, name string) (section, error) {
	d, err := os.ReadDir(dir)
	if err != nil {
		return section{}, err
	}
	var ex []exercise
	for _, f := range d {
		if f.IsDir() {
			e, err := parseExercise(dir+"/"+f.Name()+"/main.go", dir+"/"+f.Name()+"/main_test.go")
			if err != nil {
				return section{}, err
			}
			ex = append(ex, e)
		}
	}
	return section{name: name, exercise: ex}, nil
}

type exercise struct {
	Code   string `json:"code"`
	Answer string `json:"answer"`
}

func parseExercise(codeFile, ansFile string) (exercise, error) {
	c, err := os.ReadFile(codeFile)
	if err != nil {
		return exercise{}, fmt.Errorf("read code: %w", err)
	}
	a, err := getAnswer(ansFile)
	if err != nil {
		return exercise{}, fmt.Errorf("read answer: %w", err)
	}
	return exercise{Code: string(c), Answer: a}, nil
}

func getAnswer(fn string) (string, error) {
	f, err := os.Open(fn)
	if err != nil {
		return "", err
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		if t := strings.TrimSpace(s.Text()); strings.HasPrefix(t, "// Output:") {
			return strings.TrimSpace(strings.TrimPrefix(t, "// Output:")), nil
		}
	}
	return "", fmt.Errorf("answer not found")
}
