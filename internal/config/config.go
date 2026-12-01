package config

import (
	"github.com/urfave/cli/v3"
)

const DefaultSettingsPath = "./settings"
const AppCredentialsFile = "./app-credentials.json"

var settingsPath string = DefaultSettingsPath

func LoadConfigFromCliFlags(cmd *cli.Command) {
	// SettingsPath
	if cmd.String("settings-path") != "" {
		settingsPath = cmd.String("settings-path")
	}
}

func GetSettingsPath() string {
	return settingsPath
}

func GetSettingsCredentialsPath() string {
	return settingsPath + "/credentials"
}

func GetCredentialsTokenFilePath() string {
	return settingsPath + "/credentials/token.json"
}

func GetSettingsReadPoliciesPath() string {
	return settingsPath + "/policies/read"
}

func GetSettingsTrashPoliciesPath() string {
	return settingsPath + "/policies/trash"
}

func GetSettingsTagsPath() string {
	return settingsPath + "/tags"
}

func GetSettingsAllDirectoriesPaths() [4]string {
	return [4]string{
		GetSettingsCredentialsPath(),
		GetSettingsReadPoliciesPath(),
		GetSettingsTrashPoliciesPath(),
		GetSettingsTagsPath(),
	}
}
