package main

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {
	cmd := &cli.Command{
		Name:                   "dotty",
		Usage:                  "manage dotfiles",
		UseShortOptionHandling: true,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "config",
				Usage:    "path to the dotty config file",
				Required: true,
				Aliases:  []string{"c"},
			},
		},
		Commands: []*cli.Command{
			deploy(),
			listProfile(),
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
