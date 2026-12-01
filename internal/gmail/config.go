package gmail

import (
	gmautoConfig "gmauto/internal/config"
	"log"
	"os"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/gmail/v1"
)

var _appConfig *oauth2.Config = nil

func appConfig() *oauth2.Config {
	if _appConfig == nil {
		// load google app credentials configuration from json file
		appCredentials, err := os.ReadFile(gmautoConfig.AppCredentialsFile)
		if err != nil {
			log.Fatalf("Unable to read client secret file: %v", err)
		}

		// If modifying these scopes, delete your previously saved token.json.
		config, err := google.ConfigFromJSON(appCredentials,
			gmail.GmailModifyScope,
			gmail.GmailSettingsBasicScope,
		)
		_appConfig = config
	}
	return _appConfig
}
