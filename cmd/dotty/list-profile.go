package main

import (
	"context"
	"log"
	"strings"

	"github.com/lspaccatrosi16/dotty/internal/parser"
	"github.com/urfave/cli/v3"
)

func listProfile() *cli.Command {
	return &cli.Command{
		Name:  "list-profiles",
		Usage: "lists all availible profiles",
		Action: func(ctx context.Context, c *cli.Command) error {
			cfgPath := c.String("config")

			cf, err := parser.Parse(cfgPath)
			if err != nil {
				return err
			}

			els := []string{}

			for _, p := range cf {
				els = append(els, p.Name)
			}

			log.Println(strings.Join(els, ", "))

			return nil
		},
	}
}
