package gmail

import (
	"context"
	"encoding/json"
	gmautoConfig "gmauto/internal/config"
	"log"
	"net/http"
	"os"

	"golang.org/x/oauth2"
	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

func GetGmailService(ctx context.Context) *gmail.Service {
	client := getClient(appConfig())

	srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Unable to retrieve Gmail client: %v", err)
	}

	return srv
}

// Retrieve a token from file, then returns the generated client.
func getClient(config *oauth2.Config) *http.Client {
	// The file token.json stores the user's access and refresh tokens, and is
	// created automatically when the authorization flow completes for the first
	// time.
	tok, err := tokenFromFile(gmautoConfig.GetCredentialsTokenFilePath())
	if err != nil {
		log.Fatalf("Unable to load token file: %v", err)
	}

	return config.Client(context.Background(), tok)
}

func GetAuthURL() string {
	return appConfig().AuthCodeURL("state-token", oauth2.AccessTypeOffline)
}

func SaveAuthToken(authCode string) {
	token, err := appConfig().Exchange(context.TODO(), authCode)
	if err != nil {
		log.Fatalf("Unable to save token file: %v", err)
	}
	saveToken(gmautoConfig.GetCredentialsTokenFilePath(), token)
}

// Retrieves a token from a local file.
func tokenFromFile(file string) (*oauth2.Token, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tok := &oauth2.Token{}
	err = json.NewDecoder(f).Decode(tok)
	return tok, err
}

// Saves a token to a file path.
func saveToken(path string, token *oauth2.Token) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		log.Fatalf("Unable to cache oauth token: %v", err)
	}
	defer f.Close()
	json.NewEncoder(f).Encode(token)
}
