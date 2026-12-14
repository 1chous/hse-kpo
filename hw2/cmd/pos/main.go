package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/1chous/kpo/hw2/internal/adapters/cli"
	csvadapter "github.com/1chous/kpo/hw2/internal/adapters/csv"
	"github.com/1chous/kpo/hw2/internal/adapters/memory"
	"github.com/1chous/kpo/hw2/internal/application"
	"github.com/1chous/kpo/hw2/internal/di"
	"github.com/1chous/kpo/hw2/internal/domain"
)

func main() {
	demo := flag.Bool("demo", false, "прогнать сквозной сценарий")
	output := flag.String("output", "results.csv", "новый CSV-файл для демонстрации")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "неизвестные аргументы; справка: -help")
		os.Exit(1)
	}
	container := buildContainer()
	console, err := container.Resolve[*cli.Console]()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка сборки приложения:", err)
		os.Exit(1)
	}
	if *demo {
		err = console.Demo(*output)
	} else {
		err = console.Run(os.Stdin)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Ошибка:", err)
		os.Exit(1)
	}
}

func buildContainer() *di.Container {
	container := di.New()
	container.Register[application.Repository](func(*di.Container) (application.Repository, error) {
		return memory.NewRepository(), nil
	})
	container.Register[application.Exporter](func(*di.Container) (application.Exporter, error) {
		return csvadapter.Exporter{}, nil
	})
	container.Register[*application.Service](func(c *di.Container) (*application.Service, error) {
		repository, err := c.Resolve[application.Repository]()
		if err != nil {
			return nil, err
		}
		exporter, err := c.Resolve[application.Exporter]()
		if err != nil {
			return nil, err
		}
		return application.NewService(repository, exporter,
			domain.NewTotalService(domain.MissingAsZero{}),
			domain.NewTotalService(domain.RequireComplete{})), nil
	})
	container.Register[*cli.Console](func(c *di.Container) (*cli.Console, error) {
		service, err := c.Resolve[*application.Service]()
		if err != nil {
			return nil, err
		}
		return cli.NewConsole(service, os.Stdout), nil
	})
	return container
}
