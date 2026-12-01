package gmail

import (
	"log"

	"google.golang.org/api/gmail/v1"
)

func GetProfileEmail(srv *gmail.Service) string {
	profile, err := srv.Users.GetProfile("me").Do()
	if err != nil {
		return ""
	}
	return profile.EmailAddress
}

func GetLabelsIds(srv *gmail.Service) map[string]string {
	labels := make(map[string]string)
	r, err := srv.Users.Labels.List("me").Do()
	if err != nil {
		log.Fatalf("Unable to retrieve labels: %v", err)
	}

	for _, l := range r.Labels {
		labels[l.Name] = l.Id
	}

	return labels
}

func GetLabelForInboxMailId(srv *gmail.Service) string {
	labels := GetLabelsIds(srv)
	if _, exists := labels[InboxTag]; exists {
		return labels[InboxTag]
	}
	return ""
}

func CreateLabelInbox(srv *gmail.Service) {

	inboxLabel := gmail.Label{
		Color:                 nil,
		LabelListVisibility:   "labelHide",
		MessageListVisibility: "hide",
		Name:                  InboxTag,
	}

	_, err := srv.Users.Labels.Create("me", &inboxLabel).Do()
	if err != nil {
		log.Fatalf("Unable to create inbox label: %v", err)
	}
}

func CreateLabel(srv *gmail.Service, name string) {
	label := gmail.Label{Name: name}
	_, err := srv.Users.Labels.Create("me", &label).Do()
	if err != nil {
		log.Fatalf("Unable to create label: %v", err)
	}
}

func GetFilterForInboxMail(srv *gmail.Service) *gmail.Filter {
	inboxLabelId := GetLabelForInboxMailId(srv)
	if inboxLabelId != "" {
		response, _ := srv.Users.Settings.Filters.List("me").Do()
		for _, f := range response.Filter {
			if f.Criteria.To == "" &&
				f.Criteria.From == "" &&
				f.Criteria.Query == "label:inbox" &&
				len(f.Action.AddLabelIds) == 1 &&
				f.Action.AddLabelIds[0] == inboxLabelId {
				return f
			}
		}
	}

	return nil
}

func CreateFilterInbox(srv *gmail.Service) {
	inboxLabelId := GetLabelForInboxMailId(srv)

	inboxFilter := gmail.Filter{
		Criteria: &gmail.FilterCriteria{Query: "label:inbox"},
		Action:   &gmail.FilterAction{AddLabelIds: []string{inboxLabelId}},
	}

	_, err := srv.Users.Settings.Filters.Create("me", &inboxFilter).Do()
	if err != nil {
		log.Fatalf("Unable to create inbox filter: %v", err)
	}
}

func AddLabelsToMessages(srv *gmail.Service, messagesIds []string, labelIds []string) {
	req := &gmail.BatchModifyMessagesRequest{
		Ids:         messagesIds,
		AddLabelIds: labelIds,
	}

	err := srv.Users.Messages.BatchModify("me", req).Do()
	if err != nil {
		log.Fatalf("Unable to add labels to messages %v", err)
	}
}

func RemoveLabelsFromMessages(srv *gmail.Service, messagesIds []string, labelIds []string) {
	req := &gmail.BatchModifyMessagesRequest{
		Ids:            messagesIds,
		RemoveLabelIds: labelIds,
	}

	err := srv.Users.Messages.BatchModify("me", req).Do()
	if err != nil {
		log.Fatalf("Unable to remove labels from messages %v", err)
	}
}

func GetMessagesWithLabel(srv *gmail.Service, labelId string) []*gmail.Message {
	r, err := srv.Users.Messages.List("me").LabelIds(labelId).Do()
	if err != nil {
		log.Fatalf("Unable to retrieve message from label: %v", err)
	}

	return r.Messages
}

func GetMessagesWithLabelsAndQuery(srv *gmail.Service, labelIds []string, query string) []*gmail.Message {
	r, err := srv.Users.Messages.List("me").LabelIds(labelIds...).Q(query).Do()
	if err != nil {
		log.Fatalf("Unable to retrieve messages: %v", err)
	}

	return r.Messages
}

func GetMessageMetadataHeaders(srv *gmail.Service, messageId string) []*gmail.MessagePartHeader {
	r, err := srv.Users.Messages.Get("me", messageId).Format("metadata").MetadataHeaders("subject", "from").Do()
	if err != nil {
		log.Fatalf("Unable to retrieve message: %v", err)
	}

	return r.Payload.Headers
}
