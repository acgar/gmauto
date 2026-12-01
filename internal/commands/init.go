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

func CheckIfEverythingIsConfigured() {
	// 1. Check app credentials file // TODO: este check va incluso antes que el resto del init
	if !fs.FileExists(config.AppCredentialsFile) {
		fmt.Print(styles.Error)
		fmt.Print(" app-credentials.json file not found. Visit https://github.com/acgar/gmauto/blob/master/README.md for help instructions.\n")
		os.Exit(1)
	}
	// 2. Check settings directory
	if !fs.IsDir(config.GetSettingsPath()) {
		fmt.Print(styles.Error)
		fmt.Printf(" settings directory (%s) not found. Set your settings directory using --setings-path flag or call init command to create your settings directory.\n", config.GetSettingsPath())
		os.Exit(1)
	}
	// 3. Check settings directory structure
	settingsPaths := config.GetSettingsAllDirectoriesPaths()
	if !fs.AreDirs(settingsPaths[:]) {
		fmt.Print(styles.Error)
		fmt.Println(" some settings directories are missing. Call init command to fix it")
		os.Exit(1)
	}
	// 4. Check gmail access token
	if !fs.FileExists(config.GetCredentialsTokenFilePath()) {
		fmt.Print(styles.Error)
		fmt.Println(" Gmail access token not found. Call init command to fix it.")
		os.Exit(1)
	}
	// 5. Check gmail access connection
	srv := gmail.GetGmailService(context.TODO())
	email := gmail.GetProfileEmail(srv)
	if email == "" {
		fmt.Print(styles.Error)
		fmt.Printf(" Gmail access error. Check network connection. If problem persist, delete access token (%s) and call init command to fix it.\n", config.GetCredentialsTokenFilePath())
		os.Exit(1)
	}
	// 6. Check InboxTag exists
	labels := gmail.GetLabelsIds(srv)
	if _, inboxLabelExist := labels[gmail.InboxTag]; !inboxLabelExist {
		fmt.Print(styles.Warning)
		fmt.Println(" Gmauto inbox label not found. Call init command to fix it.")
	}
	// 7. Check incoming mail filter
	if filter := gmail.GetFilterForInboxMail(srv); filter == nil {
		fmt.Print(styles.Warning)
		fmt.Println(" Gmauto inbox filter not found. Call init command to fix it.")
	}
	// 8. Check all gmauto labels exist on gmail
	gmautoLabels := getAllGmautoLabels()
	for _, gmautoLabel := range gmautoLabels {
		if _, exist := labels[gmautoLabel]; !exist {
			fmt.Print(styles.Warning)
			fmt.Printf(" Label '%s' does not exist on gmail. Call init command to fix it.\n", gmautoLabel)
		}
	}

}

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
			fmt.Printf(" Cant access gmail account. Check network connection. If this error persists, delete %s call init command.", config.GetCredentialsTokenFilePath())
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
