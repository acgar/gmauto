package main

import (
	"context"
	"gmauto/internal/commands"
	"gmauto/internal/config"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

func main() {

	cmd := &cli.Command{
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "settings-path",
				Aliases: []string{"s"},
				Usage:   "Path to settings directory",
			},
		},
		Before: func(ctx context.Context, cmd *cli.Command) (context.Context, error) {
			config.LoadConfigFromCliFlags(cmd)
			// health check (Skip this if current command is init command or help command)
			if len(os.Args) > 1 && os.Args[1] != "init" && os.Args[1] != "help" {
				commands.CheckIfEverythingIsConfigured()
			}
			return nil, nil
		},
		Commands: []*cli.Command{
			{
				Name:  "init",
				Usage: "Set up gmauto",
				Description: "Set up gmauto for your first usage or fix your current configuration.\n" +
					"This command will:\n\n" +
					"  - Create your settings directory structure\n" +
					"  - Configure access permissions to your gmail account\n" +
					"  - Create on your gmail account a few labels and filters that\n" +
					"    gmauto uses to work with your incoming mails\n\n" +
					"None of the above actions will be performed if they are already performed, so you can use this\n" +
					"command anytime you want to check and fix gmauto set up.",
				Action: commands.InitCommand,
			},
			{
				Name:  "login",
				Usage: "Login commands",
				Commands: []*cli.Command{
					{
						Name:    "check",
						Aliases: []string{"c"},
						Usage:   "Show current login status",
						Action:  commands.CheckLoginCommand,
					},
				},
			},
			{
				Name:    "show",
				Aliases: []string{"ls"},
				Usage:   "Displays information",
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
