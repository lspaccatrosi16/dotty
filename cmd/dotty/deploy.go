package main

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/lspaccatrosi16/dotty/internal/linker"
	"github.com/lspaccatrosi16/dotty/internal/model"
	"github.com/lspaccatrosi16/dotty/internal/parser"
	"github.com/urfave/cli/v3"
)

func deploy() *cli.Command {
	return &cli.Command{
		Name:  "deploy",
		Usage: "deploys dotfile config",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:  "preview",
				Usage: "preview changes without writing anything to the system",
			},
		},
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "profiles",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, c *cli.Command) error {
			cfgPath := c.String("config")
			cf, err := parser.Parse(cfgPath)
			if err != nil {
				return errors.Join(fmt.Errorf("error parsing config file"), err)
			}

			profiles := c.StringArgs("profiles")

			errs := []error{}

			pfls := []*model.Profile{}

			for _, p := range profiles {
				if idx := slices.IndexFunc(cf, func(prf *model.Profile) bool {
					return p == prf.Name
				}); idx == -1{
					errs = append(errs, fmt.Errorf("profile %s is not defined", p))
				} else {
					pfls = append(pfls, cf[idx])
				}
			}

			if len(errs) > 0 {
				return errors.Join(errs...)
			}

			preview := c.Bool("preview")

			if err = linker.Link(pfls, preview, cfgPath); err != nil {
				return err
			}

			return nil
		},
	}
}
