package commands

import (
	"context"
	"errors"
	"fmt"
	"gmauto/internal/config"
	"gmauto/internal/fs"
	"gmauto/internal/gmail"
	"gmauto/internal/policies"
	"gmauto/internal/rules"
	"gmauto/internal/styles"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
)

func InitCommand(ctx context.Context, cmd *cli.Command) error {
	fmt.Println(styles.Title.Render("Gmauto Init"))
	prepareSettings()
	prepareGmailAccess(ctx)
	prepareInboxLabel(ctx)
	prepareInboxFilter(ctx)
	prepareLabels(ctx)

	return nil
}

func prepareSettings() {
	isDefaultSettingsPathStr := ""
	if config.GetSettingsPath() == config.DefaultSettingsPath {
		isDefaultSettingsPathStr = " [Default]"
	}
	fmt.Printf("Checking settings directory (%s%s)... ", config.GetSettingsPath(), isDefaultSettingsPathStr)

	if !fs.IsDir(config.GetSettingsPath()) {
		fmt.Println(styles.Yellow.Render("not found."))
		if fs.Ask(styles.ListEl.Render("Do you want to create a new settings directory?")) {
			createMissingSettingsDirectories()
		}
	} else {
		settingsPaths := config.GetSettingsAllDirectoriesPaths()
		if fs.AreDirs(settingsPaths[:]) {
			fmt.Println(styles.OK)
		} else {
			fmt.Println(styles.Yellow.Render("some directories are missing."))
			createMissingSettingsDirectories()
		}

	}

}

func createMissingSettingsDirectories() {
	for _, path := range config.GetSettingsAllDirectoriesPaths() {
		if !fs.IsDir(path) {
			err := os.MkdirAll(path, 0755)
			if err != nil {
				panic(err)
			}
			fmt.Println(styles.ListEl.Render(styles.Yellow.Render("Created") + styles.Grey.Render(" directory "+path)))
		}
	}
}

func prepareGmailAccess(ctx context.Context) {
	fmt.Print("Checking access to your gmail account... ")
	if !fs.FileExists(config.GetCredentialsTokenFilePath()) {
		fmt.Println(styles.Yellow.Render("access token not found."))
		getGmailAccessToken()
	} else {
		srv := gmail.GetGmailService(ctx)
		email := gmail.GetProfileEmail(srv)
		if len(strings.TrimSpace(email)) > 0 {
			fmt.Print("[" + email + "] ")
			fmt.Println(styles.OK)
		} else {
			fmt.Print(styles.Error)
			fmt.Printf(" Cant access gmail account. Check network connection. If this error persists, delete %s and call init command generate it again.\n", config.GetCredentialsTokenFilePath())
		}
	}

}

func getGmailAccessToken() {
	fmt.Println(styles.ListEl.Render(styles.Grey.Render("Follow this link and log on your gmail account in order to grant access permissions to gmauto.")))
	fmt.Println(styles.ListEl.Render(gmail.GetAuthURL()))
	authCode := receiveOauthCode()
	gmail.SaveAuthToken(authCode)
	fmt.Println(styles.ListEl.Render(styles.Yellow.Render("Created ") + styles.Grey.Render(config.GetCredentialsTokenFilePath())))
}

func receiveOauthCode() string {
	codeReceived := make(chan string)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code != "" {
			fmt.Fprintln(w, "Gamuto: Access granted. You can close this tab.")
			codeReceived <- code
		} else {
			fmt.Fprintln(w, "Gamuto: Request error.")
		}
	})

	server := &http.Server{
		Addr: ":3030",
	}

	go func() {
		err := server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			panic(err)
		}
	}()

	receivedCode := <-codeReceived
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
	return receivedCode
}

func prepareInboxLabel(ctx context.Context) {
	fmt.Print("Checking inbox label on gmail... ")
	srv := gmail.GetGmailService(ctx)
	inboxLabelId := gmail.GetLabelForInboxMailId(srv)
	if inboxLabelId != "" {
		fmt.Println(styles.OK)
		return
	}
	gmail.CreateLabelInbox(srv)
	fmt.Println(styles.Yellow.Render("Created"))
}

func prepareInboxFilter(ctx context.Context) {
	fmt.Print("Checking inbox filter on gmail... ")
	srv := gmail.GetGmailService(ctx)
	filter := gmail.GetFilterForInboxMail(srv)
	if filter != nil {
		fmt.Println(styles.OK)
		return
	}

	gmail.CreateFilterInbox(srv)
	fmt.Print(styles.Yellow.Render("Created"))
}

func prepareLabels(ctx context.Context) {
	fmt.Print("Checking labels on gmail... ")
	srv := gmail.GetGmailService(ctx)
	gmailLabels := gmail.GetLabelsIds(srv)
	gmautoLabels := getAllGmautoLabels()
	var labelsToCreate []string

	for _, label := range gmautoLabels {
		if _, exist := gmailLabels[label]; !exist {
			labelsToCreate = append(labelsToCreate, label)
		}
	}

	if len(labelsToCreate) == 0 {
		fmt.Println(styles.OK)
		return
	}
	fmt.Println(styles.Yellow.Render("some labels are missing."))
	for _, label := range labelsToCreate {
		gmail.CreateLabel(srv, label)
		fmt.Println(styles.ListEl.Render(styles.Yellow.Render("Created") + styles.Grey.Render(" label "+label)))
	}
}

func getAllGmautoLabels() []string {
	gmautoLabelsSet := make(map[string]struct{})
	for _, rule := range rules.LoadRules() {
		gmautoLabelsSet[rule.TagName] = struct{}{}
	}
	for _, policy := range policies.LoadReadPolicies() {
		gmautoLabelsSet[policy.TagName] = struct{}{}
	}
	for _, policy := range policies.LoadTrashPolicies() {
		gmautoLabelsSet[policy.TagName] = struct{}{}
	}

	var labels []string
	for gmautoLabel := range gmautoLabelsSet {
		labels = append(labels, gmautoLabel)
	}

	return labels
}
