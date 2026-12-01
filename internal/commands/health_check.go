package commands

import (
	"context"
	"fmt"
	"gmauto/internal/config"
	"gmauto/internal/fs"
	"gmauto/internal/gmail"
	"gmauto/internal/styles"
	"os"

	"github.com/urfave/cli/v3"
)

func HealthCheckCommand(ctx context.Context, cmd *cli.Command) (context.Context, error) {
	// 1. Check settings directory
	if !fs.IsDir(config.GetSettingsPath()) {
		fmt.Print(styles.Error)
		fmt.Printf(" settings directory (%s) not found. Set your settings directory using --setings-path flag or call init command to create your settings directory.\n", config.GetSettingsPath())
		os.Exit(1)
	}
	// 2. Check settings directory structure
	settingsPaths := config.GetSettingsAllDirectoriesPaths()
	if !fs.AreDirs(settingsPaths[:]) {
		fmt.Print(styles.Error)
		fmt.Println(" some settings directories are missing. Call init command to fix it")
		os.Exit(1)
	}
	// 3. Check gmail access token
	if !fs.FileExists(config.GetCredentialsTokenFilePath()) {
		fmt.Print(styles.Error)
		fmt.Println(" Gmail access token not found. Call init command to fix it.")
		os.Exit(1)
	}
	// 4. Check gmail access connection
	srv := gmail.GetGmailService(context.TODO())
	email := gmail.GetProfileEmail(srv)
	if email == "" {
		fmt.Print(styles.Error)
		fmt.Printf(" Gmail access error. Check network connection. If problem persist, delete access token (%s) and call init command to fix it.\n", config.GetCredentialsTokenFilePath())
		os.Exit(1)
	}
	// 5. Check InboxTag exists
	labels := gmail.GetLabelsIds(srv)
	if _, inboxLabelExist := labels[gmail.InboxTag]; !inboxLabelExist {
		fmt.Print(styles.Warning)
		fmt.Println(" Gmauto inbox label not found. Call init command to fix it.")
	}
	// 6. Check incoming mail filter
	if filter := gmail.GetFilterForInboxMail(srv); filter == nil {
		fmt.Print(styles.Warning)
		fmt.Println(" Gmauto inbox filter not found. Call init command to fix it.")
	}
	// 7. Check all gmauto labels exist on gmail
	gmautoLabels := getAllGmautoLabels()
	for _, gmautoLabel := range gmautoLabels {
		if _, exist := labels[gmautoLabel]; !exist {
			fmt.Print(styles.Warning)
			fmt.Printf(" Label '%s' does not exist on gmail. Call init command to fix it.\n", gmautoLabel)
		}
	}

	return nil, nil
}
