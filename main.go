package main

import (
	"context"
	"fmt"
	"gmauto/internal/commands"
	"gmauto/internal/config"
	"gmauto/internal/fs"
	"gmauto/internal/styles"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {

	// Always check that app-credentials file is present, even before init or help
	if !fs.FileExists(config.AppCredentialsFile) {
		fmt.Print(styles.Error)
		fmt.Print(" app-credentials.json file not found. Visit https://github.com/acgar/gmauto/blob/master/README.md for help instructions.\n")
		os.Exit(1)
	}

	cmd := &cli.Command{
		Name:  "gmauto",
		Usage: "cli application for gmail automatization",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "settings-path",
				Aliases: []string{"s"},
				Usage:   "Path of settings directory",
			},
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			config.LoadConfigFromCliFlags(cmd)
			return nil, nil
		},
		Commands: []*cli.Command{
			{
				Name:    "init",
				Aliases: []string{"i"},
				Usage:   "Set up gmauto and fix errors",
				Description: "Set up gmauto for your first usage or fix your current configuration.\n" +
					"This command will:\n\n" +
					"  - Create your settings directory structure\n" +
					"  - Configure access permissions to your gmail account\n" +
					"  - Create on your gmail account a few labels and filters that\n" +
					"    gmauto uses to work with your incoming mails\n\n" +
					"None of the above actions will be executed if they are already performed, so you can use this\n" +
					"command anytime you want to check and fix gmauto setup.",
				Action: commands.InitCommand,
			},
			{
				Name:    "show",
				Aliases: []string{"ls"},
				Usage:   "Displays information",
				Before:  commands.HealthCheckCommand,
				Commands: []*cli.Command{
					{
						Name:    "labels",
						Aliases: []string{"l"},
						Usage:   "Show current available gmail labels",
						Action:  commands.ShowLabelsCommand,
					},
					{
						Name:    "tags",
						Aliases: []string{"t"},
						Usage:   "Show user's gmauto defined tag rules",
						Action:  commands.ShowRulesCommand,
					},
					{
						Name:    "policies",
						Aliases: []string{"p"},
						Usage:   "Show users's gmauto defined policies",
						Action:  commands.ShowPoliciesCommand,
					},
				},
			},
			{
				Name:    "exec",
				Aliases: []string{"x"},
				Usage:   "Executes actions",
				Before:  commands.HealthCheckCommand,
				Commands: []*cli.Command{
					{
						Name:   "tag",
						Usage:  "Executes tag rules. Tag mails with user defined tag rules",
						Action: commands.TagCommand,
					},
					{
						Name:   "read",
						Usage:  "Executes read policy. Mark messages as read.",
						Action: commands.ExecReadPolicyCommand,
					},
					{
						Name:   "trash",
						Usage:  "Executes trash policy. Deletes messages.",
						Action: commands.ExecTrashPolicyCommand,
					},
				},
			},
		},
	}

	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}
