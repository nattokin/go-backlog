package backlog

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"time"

	"github.com/nattokin/go-backlog/internal/model"
)

func activityContentFromModel(m *model.ActivityContent) *ActivityContent {
	if m == nil {
		return nil
	}
	return &ActivityContent{
		Issue:         activityIssueFromModel(m.Issue),
		Document:      activityDocumentFromModel(m.Document),
		Wiki:          activityWikiFromModel(m.Wiki),
		File:          activityFileFromModel(m.File),
		Git:           activityGitFromModel(m.Git),
		PullRequest:   activityPullRequestFromModel(m.PullRequest),
		IssueMulti:    activityIssueMultiFromModel(m.IssueMulti),
		DocumentMulti: activityDocumentMultiFromModel(m.DocumentMulti),
		ProjectMember: activityProjectMemberFromModel(m.ProjectMember),
		Milestone:     activityMilestoneFromModel(m.Milestone),
		Status:        activityStatusFromModel(m.Status),
	}
}

func activityGitFromModel(m *model.ActivityGit) *ActivityGit {
	if m == nil {
		return nil
	}
	out := &ActivityGit{
		ChangeType:    m.ChangeType,
		RevisionType:  m.RevisionType,
		Ref:           m.Ref,
		RevisionCount: m.RevisionCount,
	}
	out.Repository = activityGitRepositoryFromModel(m.Repository)
	if m.Revisions != nil {
		out.Revisions = make([]*ActivityGitRevision, len(m.Revisions))
		for i, v := range m.Revisions {
			out.Revisions[i] = &ActivityGitRevision{
				Rev:     v.Rev,
				Comment: v.Comment,
			}
		}
	}
	return out
}

func activityGitRepositoryFromModel(m *model.ActivityGitRepository) *ActivityGitRepository {
	if m == nil {
		return nil
	}
	return &ActivityGitRepository{
		ID:          m.ID,
		Name:        m.Name,
		Description: m.Description,
	}
}

func activityIssueFromModel(m *model.ActivityIssue) *ActivityIssue {
	if m == nil {
		return nil
	}
	out := &ActivityIssue{
		ID:          m.ID,
		KeyID:       m.KeyID,
		Summary:     m.Summary,
		Description: m.Description,
	}
	out.Comment = activityIssueCommentFromModel(m.Comment)
	if m.Changes != nil {
		out.Changes = make([]*ActivityIssueChange, len(m.Changes))
		for i, v := range m.Changes {
			out.Changes[i] = &ActivityIssueChange{
				Field:     v.Field,
				FieldText: v.FieldText,
				NewValue:  v.NewValue,
				OldValue:  v.OldValue,
				Type:      v.Type,
			}
		}
	}
	if m.Attachments != nil {
		out.Attachments = make([]*Attachment, len(m.Attachments))
		for i, v := range m.Attachments {
			out.Attachments[i] = &Attachment{
				ID:   v.ID,
				Name: v.Name,
				Size: v.Size,
			}
		}
	}
	if m.SharedFiles != nil {
		out.SharedFiles = make([]*ActivityFile, len(m.SharedFiles))
		for i, v := range m.SharedFiles {
			out.SharedFiles[i] = activityFileFromModel(v)
		}
	}
	if m.ExternalFileLinks != nil {
		out.ExternalFileLinks = make([]*ActivityExternalFileLink, len(m.ExternalFileLinks))
		for i, v := range m.ExternalFileLinks {
			out.ExternalFileLinks[i] = &ActivityExternalFileLink{
				Name: v.Name,
				URL:  v.URL,
			}
		}
	}
	return out
}

func activityIssueCommentFromModel(m *model.ActivityIssueComment) *ActivityIssueComment {
	if m == nil {
		return nil
	}
	return &ActivityIssueComment{
		ID:      m.ID,
		Content: m.Content,
	}
}

func activityIssueMultiFromModel(m *model.ActivityIssueMulti) *ActivityIssueMulti {
	if m == nil {
		return nil
	}
	out := &ActivityIssueMulti{TxID: m.TxID}
	if m.Comment != nil {
		out.Comment = &ActivityIssueMultiComment{Content: m.Comment.Content}
	}
	out.Issues = activityIssueMultiItemsFromModel(m.Link)
	if m.Changes != nil {
		out.Changes = make([]*ActivityIssueMultiChange, len(m.Changes))
		for i, v := range m.Changes {
			out.Changes[i] = activityIssueMultiChangeFromModel(v)
		}
	}
	return out
}

func activityIssueMultiItemsFromModel(ms []*model.ActivityIssueMultiLink) []*ActivityIssueMultiItem {
	if ms == nil {
		return nil
	}
	out := make([]*ActivityIssueMultiItem, len(ms))
	for i, v := range ms {
		out[i] = &ActivityIssueMultiItem{
			ID:      v.ID,
			KeyID:   v.KeyID,
			Summary: v.Title,
			Comment: activityIssueCommentFromModel(v.Comment),
		}
	}
	return out
}

func activityIssueMultiChangeFromModel(m *model.ActivityIssueMultiChange) *ActivityIssueMultiChange {
	if m == nil {
		return nil
	}
	return &ActivityIssueMultiChange{
		Field:    m.Field,
		NewValue: m.NewValue,
		Type:     m.Type,
	}
}

func activityStatusFromModel(m *model.ActivityStatus) *ActivityStatus {
	if m == nil {
		return nil
	}
	out := &ActivityStatus{
		Issues: activityIssueMultiItemsFromModel(m.Link),
		Change: activityIssueMultiChangeFromModel(m.Change),
	}
	if m.DeletedStatus != nil {
		out.Name = m.DeletedStatus.Name
	}
	return out
}

func activityFileFromModel(m *model.ActivityFile) *ActivityFile {
	if m == nil {
		return nil
	}
	return &ActivityFile{
		ID:   m.ID,
		Dir:  m.Dir,
		Name: m.Name,
		Size: m.Size,
	}
}

func activityPullRequestFromModel(m *model.ActivityPullRequest) *ActivityPullRequest {
	if m == nil {
		return nil
	}
	out := &ActivityPullRequest{
		ID:          m.ID,
		Number:      m.Number,
		Summary:     m.Summary,
		Description: m.Description,
		Repository:  activityGitRepositoryFromModel(m.Repository),
	}
	if m.Comment != nil {
		out.Comment = &ActivityPullRequestComment{
			ID:      m.Comment.ID,
			Content: m.Comment.Content,
		}
	}
	if m.Issue != nil {
		out.Issue = &ActivityPullRequestIssue{
			ID:          m.Issue.ID,
			KeyID:       m.Issue.KeyID,
			IssueKey:    m.Issue.IssueKey,
			Summary:     m.Issue.Summary,
			Description: m.Issue.Description,
		}
	}
	if m.Changes != nil {
		out.Changes = make([]*ActivityChange, len(m.Changes))
		for i, v := range m.Changes {
			out.Changes[i] = &ActivityChange{
				Field:    v.Field,
				NewValue: v.NewValue,
				OldValue: v.OldValue,
			}
		}
	}
	return out
}

func activityWikiFromModel(m *model.ActivityWiki) *ActivityWiki {
	if m == nil {
		return nil
	}
	return &ActivityWiki{
		ID:          m.ID,
		Name:        m.Name,
		Content:     m.Content,
		Diff:        m.Diff,
		Version:     m.Version,
		Attachments: attachmentsFromModel(m.Attachments),
	}
}

func activityDocumentFromModel(m *model.ActivityDocument) *ActivityDocument {
	if m == nil {
		return nil
	}
	out := &ActivityDocument{
		ID:      m.ID,
		Title:   m.Title,
		Deleted: m.IsDeleted,
	}
	if m.Comment != nil {
		out.Comment = &ActivityDocumentComment{
			ID:      m.Comment.ID,
			Content: m.Comment.Content,
			Deleted: m.Comment.IsDeleted,
		}
	}
	if m.Reply != nil {
		out.Reply = &ActivityDocumentCommentReply{
			ID:        m.Reply.ID,
			CommentID: m.Reply.CommentID,
			Content:   m.Reply.Content,
			Deleted:   m.Reply.IsDeleted,
		}
	}
	return out
}

func activityDocumentMultiFromModel(m *model.ActivityDocumentMulti) *ActivityDocumentMulti {
	if m == nil {
		return nil
	}
	out := &ActivityDocumentMulti{}
	if m.Documents != nil {
		out.Documents = make([]*ActivityDocument, len(m.Documents))
		for i, v := range m.Documents {
			out.Documents[i] = activityDocumentFromModel(v)
		}
	}
	return out
}

func activityProjectMemberFromModel(m *model.ActivityProjectMember) *ActivityProjectMember {
	if m == nil {
		return nil
	}
	out := &ActivityProjectMember{
		Users:   usersFromModel(m.Users),
		Comment: m.Comment,
	}
	if m.Parties != nil {
		out.Teams = make([]*ActivityProjectMemberTeam, len(m.Parties))
		for i, v := range m.Parties {
			out.Teams[i] = &ActivityProjectMemberTeam{
				ID:   v.ID,
				Name: v.Name,
			}
		}
	}
	return out
}

func activityMilestoneFromModel(m *model.ActivityMilestone) *ActivityMilestone {
	if m == nil {
		return nil
	}
	out := &ActivityMilestone{
		ID:             m.ID,
		Name:           m.Name,
		StartDate:      m.StartDate,
		ReleaseDueDate: m.ReferenceDate,
		Description:    m.Description,
	}
	if m.Changes != nil {
		out.Changes = make([]*ActivityChange, len(m.Changes))
		for i, v := range m.Changes {
			out.Changes[i] = &ActivityChange{
				Field:    v.Field,
				NewValue: v.NewValue,
				OldValue: v.OldValue,
			}
		}
	}
	return out
}

func activityFromModel(m *model.Activity) *Activity {
	if m == nil {
		return nil
	}
	notifications := make([]*Notification, len(m.Notifications))
	for i, v := range m.Notifications {
		notifications[i] = notificationFromModel(v)
	}
	return &Activity{
		ID:            m.ID,
		Project:       projectFromModel(m.Project),
		Type:          ActivityType(m.Type),
		Content:       activityContentFromModel(m.Content),
		Notifications: notifications,
		CreatedUser:   userFromModel(m.CreatedUser),
		Created:       m.Created,
	}
}

func activitiesFromModel(ms []*model.Activity) []*Activity {
	if ms == nil {
		return nil
	}
	result := make([]*Activity, len(ms))
	for i, v := range ms {
		result[i] = activityFromModel(v)
	}
	return result
}

func changeLogFromModel(m *model.ChangeLog) *ChangeLog {
	if m == nil {
		return nil
	}
	out := &ChangeLog{
		Field:         m.Field,
		NewValue:      m.NewValue,
		OriginalValue: m.OriginalValue,
	}
	if m.AttachmentInfo != nil {
		out.AttachmentInfo = &Attachment{
			ID:   m.AttachmentInfo.ID,
			Name: m.AttachmentInfo.Name,
		}
	}
	if m.AttributeInfo != nil {
		out.AttributeInfo = &ChangeLogAttributeInfo{
			ID:     m.AttributeInfo.ID,
			TypeID: m.AttributeInfo.TypeID,
		}
	}
	if m.NotificationInfo != nil {
		out.NotificationInfo = &ChangeLogNotificationInfo{
			Type: m.NotificationInfo.Type,
		}
	}
	return out
}

func attachmentFromModel(m *model.Attachment) *Attachment {
	if m == nil {
		return nil
	}
	return &Attachment{
		ID:          m.ID,
		Name:        m.Name,
		Size:        m.Size,
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     m.Created,
	}
}

func attachmentsFromModel(m []*model.Attachment) []*Attachment {
	if m == nil {
		return nil
	}
	result := make([]*Attachment, len(m))
	for i, v := range m {
		result[i] = attachmentFromModel(v)
	}
	return result
}

func issueCommentFromModel(m *model.Comment) *IssueComment {
	if m == nil {
		return nil
	}
	return &IssueComment{
		ID:            m.ID,
		ProjectID:     m.ProjectID,
		IssueID:       m.IssueID,
		Content:       m.Content,
		ChangeLogs:    changeLogsFromModel(m.ChangeLogs),
		CreatedUser:   userFromModel(m.CreatedUser),
		Created:       m.Created,
		Updated:       m.Updated,
		Stars:         starsFromModel(m.Stars),
		Notifications: commentNotificationsFromModel(m.Notifications),
	}
}

func pullRequestCommentFromModel(m *model.Comment) *PullRequestComment {
	if m == nil {
		return nil
	}
	return &PullRequestComment{
		ID:            m.ID,
		Location:      pullRequestCommentLocationFromModel(m),
		Content:       m.Content,
		ChangeLogs:    changeLogsFromModel(m.ChangeLogs),
		CreatedUser:   userFromModel(m.CreatedUser),
		Created:       m.Created,
		Updated:       m.Updated,
		Stars:         starsFromModel(m.Stars),
		Notifications: commentNotificationsFromModel(m.Notifications),
	}
}

// pullRequestCommentLocationFromModel returns nil only when the comment has none
// of the values, so that no value that the API returns is dropped.
func pullRequestCommentLocationFromModel(m *model.Comment) *PullRequestCommentLocation {
	location := PullRequestCommentLocation{
		FilePath:  m.FilePath,
		Position:  m.Position,
		OldBlobID: m.OldBlobID,
		NewBlobID: m.NewBlobID,
	}
	if location == (PullRequestCommentLocation{}) {
		return nil
	}
	return &location
}

// changeLogsFromModel converts the change logs of a comment. Unlike the other
// slice conversions, it returns an empty slice for nil, as the comment
// conversion always has.
func changeLogsFromModel(ms []*model.ChangeLog) []*ChangeLog {
	result := make([]*ChangeLog, len(ms))
	for i, v := range ms {
		result[i] = changeLogFromModel(v)
	}
	return result
}

// commentNotificationsFromModel converts the notifications of a comment. Like
// changeLogsFromModel, it returns an empty slice for nil.
func commentNotificationsFromModel(ms []*model.Notification) []*Notification {
	result := make([]*Notification, len(ms))
	for i, v := range ms {
		result[i] = notificationFromModel(v)
	}
	return result
}

func notificationFromModel(m *model.Notification) *Notification {
	if m == nil {
		return nil
	}
	return &Notification{
		ID:                  m.ID,
		AlreadyRead:         m.AlreadyRead,
		Reason:              NotificationReason(m.Reason),
		ResourceAlreadyRead: m.ResourceAlreadyRead,
		Project:             projectFromModel(m.Project),
		Issue:               issueFromModel(m.Issue),
		IssueComment:        issueCommentFromModel(m.Comment),
		Repository:          gitRepositoryFromModel(m.Repository),
		PullRequest:         pullRequestFromModel(m.PullRequest),
		PullRequestComment:  pullRequestCommentFromModel(m.PullRequestComment),
		Document:            documentFromModel(m.Document),
		DocumentComment:     documentCommentFromModel(m.DocumentComment),
		Sender:              userFromModel(m.Sender),
		User:                userFromModel(m.User),
		Created:             m.Created,
	}
}

func sharedFileFromModel(m *model.SharedFile) *SharedFile {
	if m == nil {
		return nil
	}
	return &SharedFile{
		ID:          m.ID,
		Type:        SharedFileType(m.Type),
		Dir:         m.Dir,
		Name:        m.Name,
		Size:        m.Size,
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     m.Created,
		UpdatedUser: userFromModel(m.UpdatedUser),
		Updated:     m.Updated,

		ProjectID: m.ProjectID,
	}
}

func sharedFilesFromModel(m []*model.SharedFile) []*SharedFile {
	if m == nil {
		return nil
	}
	result := make([]*SharedFile, len(m))
	for i, v := range m {
		result[i] = sharedFileFromModel(v)
	}
	return result
}

func wikiTagFromModel(m *model.Tag) *WikiTag {
	if m == nil {
		return nil
	}
	return &WikiTag{
		ID:   m.ID,
		Name: m.Name,
	}
}

func wikiTagsFromModel(ms []*model.Tag) []*WikiTag {
	if ms == nil {
		return nil
	}
	result := make([]*WikiTag, len(ms))
	for i, v := range ms {
		result[i] = wikiTagFromModel(v)
	}
	return result
}

func documentTagFromModel(m *model.Tag) *DocumentTag {
	if m == nil {
		return nil
	}
	return &DocumentTag{
		ID:   m.ID,
		Name: m.Name,
	}
}

func documentTagsFromModel(ms []*model.Tag) []*DocumentTag {
	if ms == nil {
		return nil
	}
	result := make([]*DocumentTag, len(ms))
	for i, v := range ms {
		result[i] = documentTagFromModel(v)
	}
	return result
}

func documentFromModel(m *model.Document) *Document {
	if m == nil {
		return nil
	}
	createdUserID := m.CreatedUserID
	if m.CreatedUser != nil {
		createdUserID = m.CreatedUser.ID
	}
	updatedUserID := m.UpdatedUserID
	if m.UpdatedUser != nil {
		updatedUserID = m.UpdatedUser.ID
	}
	return &Document{
		ID:               m.ID,
		ProjectID:        m.ProjectID,
		Title:            m.Title,
		Plain:            m.Plain,
		JSON:             documentJSONFromModel(m.JSON),
		Status:           DocumentStatus(m.StatusID),
		Emoji:            m.Emoji,
		Attachments:      attachmentsFromModel(m.Attachments),
		Tags:             documentTagsFromModel(m.Tags),
		ChildDocumentIDs: m.ChildDocumentIDs,
		CreatedUser:      userFromModel(m.CreatedUser),
		CreatedUserID:    createdUserID,
		Created:          m.Created,
		UpdatedUser:      userFromModel(m.UpdatedUser),
		UpdatedUserID:    updatedUserID,
		Updated:          m.Updated,
	}
}

// documentJSONFromModel returns a ProseMirror document that the API returns
// as JSON: json of a document and content of a comment.
// The API returns json as an object or null; the examples of the official
// documentation also show a JSON-encoded string, whose content is returned
// when it is valid JSON. null and a missing value become nil.
func documentJSONFromModel(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err == nil && json.Valid([]byte(s)) {
		return json.RawMessage(s)
	}
	return raw
}

func documentsFromModel(ms []*model.Document) []*Document {
	if ms == nil {
		return nil
	}
	result := make([]*Document, len(ms))
	for i, v := range ms {
		result[i] = documentFromModel(v)
	}
	return result
}

func documentContentUpdateFromModel(m *model.DocumentContentUpdate) *DocumentContentUpdate {
	if m == nil {
		return nil
	}
	return &DocumentContentUpdate{
		Document: *documentFromModel(&m.Document),
		Code:     m.Code,
	}
}

func documentTreeFromModel(m *model.DocumentTree) *DocumentTree {
	if m == nil {
		return nil
	}
	return &DocumentTree{
		ProjectID:  m.ProjectID,
		ActiveTree: documentTreeNodeFromModel(m.ActiveTree),
		TrashTree:  documentTreeNodeFromModel(m.TrashTree),
	}
}

func documentTreeNodeFromModel(m *model.DocumentTreeNode) *DocumentTreeNode {
	if m == nil {
		return nil
	}
	return &DocumentTreeNode{
		ID:       m.ID,
		Name:     m.Name,
		Emoji:    m.Emoji,
		Children: documentTreeNodesFromModel(m.Children),
	}
}

func documentTreeNodesFromModel(ms []*model.DocumentTreeNode) []*DocumentTreeNode {
	if ms == nil {
		return nil
	}
	result := make([]*DocumentTreeNode, len(ms))
	for i, v := range ms {
		result[i] = documentTreeNodeFromModel(v)
	}
	return result
}

func documentCommentFromModel(m *model.DocumentComment) *DocumentComment {
	if m == nil {
		return nil
	}
	return &DocumentComment{
		ID:            m.ID,
		DocumentID:    m.DocumentID,
		Status:        DocumentCommentStatus(m.StatusID),
		Content:       documentJSONFromModel(m.Content),
		Plain:         m.Plain,
		Type:          DocumentCommentType(m.CommentType),
		CreatedUser:   documentCommentUserFromModel(m.CreatedUser),
		CreatedUserID: m.CreatedUserID,
		Created:       m.Created,
		UpdatedUserID: m.UpdatedUserID,
		Updated:       m.Updated,
		Replies:       documentCommentRepliesFromModel(m.Replies),
	}
}

func documentCommentsFromModel(ms []*model.DocumentComment) []*DocumentComment {
	if ms == nil {
		return nil
	}
	result := make([]*DocumentComment, len(ms))
	for i, v := range ms {
		result[i] = documentCommentFromModel(v)
	}
	return result
}

func documentCommentReplyFromModel(m *model.DocumentCommentReply) *DocumentCommentReply {
	if m == nil {
		return nil
	}
	return &DocumentCommentReply{
		ID:            m.ID,
		DocumentID:    m.DocumentID,
		CommentID:     m.CommentID,
		Content:       documentJSONFromModel(m.Content),
		Plain:         m.Plain,
		CreatedUser:   documentCommentUserFromModel(m.CreatedUser),
		CreatedUserID: m.CreatedUserID,
		Created:       m.Created,
		UpdatedUserID: m.UpdatedUserID,
		Updated:       m.Updated,
	}
}

// documentCommentUserFromModel converts the user of a document comment,
// which the API returns in a different shape, into User. The top-level
// uniqueId is the unique ID of the user's Nulab account.
func documentCommentUserFromModel(m *model.DocumentCommentUser) *User {
	if m == nil {
		return nil
	}
	u := &User{
		ID:          m.ID,
		UserID:      m.UserID,
		Name:        m.Name,
		RoleType:    Role(m.RoleType),
		Lang:        m.Lang,
		MailAddress: m.MailAddress,
		Icon:        m.Icon,
	}
	if m.UniqueID != "" {
		u.NulabAccount = &NulabAccount{UniqueID: m.UniqueID}
	}
	return u
}

func documentCommentRepliesFromModel(ms []*model.DocumentCommentReply) []*DocumentCommentReply {
	if ms == nil {
		return nil
	}
	result := make([]*DocumentCommentReply, len(ms))
	for i, v := range ms {
		result[i] = documentCommentReplyFromModel(v)
	}
	return result
}

func fileDataFromModel(m *model.FileData) *FileData {
	if m == nil {
		return nil
	}
	return &FileData{
		Body:        m.Body,
		Filename:    m.Filename,
		ContentType: m.ContentType,
	}
}

func resolutionFromModel(m *model.Resolution) *Resolution {
	if m == nil {
		return nil
	}
	return &Resolution{ID: m.ID, Name: m.Name}
}

func versionFromModel(m *model.Version) *Version {
	if m == nil {
		return nil
	}
	return &Version{
		ID:             m.ID,
		ProjectID:      m.ProjectID,
		Name:           m.Name,
		Description:    m.Description,
		StartDate:      m.StartDate,
		ReleaseDueDate: m.ReleaseDueDate,
		Archived:       m.Archived,
		DisplayOrder:   m.DisplayOrder,
	}
}

func versionsFromModel(m []*model.Version) []*Version {
	if m == nil {
		return nil
	}
	result := make([]*Version, len(m))
	for i, v := range m {
		result[i] = versionFromModel(v)
	}
	return result
}

func issueCommentsFromModel(m []*model.Comment) []*IssueComment {
	if m == nil {
		return nil
	}
	result := make([]*IssueComment, len(m))
	for i, v := range m {
		result[i] = issueCommentFromModel(v)
	}
	return result
}

func pullRequestCommentsFromModel(m []*model.Comment) []*PullRequestComment {
	if m == nil {
		return nil
	}
	result := make([]*PullRequestComment, len(m))
	for i, v := range m {
		result[i] = pullRequestCommentFromModel(v)
	}
	return result
}

func notificationsFromModel(m []*model.Notification) []*Notification {
	if m == nil {
		return nil
	}
	result := make([]*Notification, len(m))
	for i, v := range m {
		result[i] = notificationFromModel(v)
	}
	return result
}

func issueFromModel(m *model.Issue) *Issue {
	if m == nil {
		return nil
	}
	var priority *Priority
	if m.Priority != nil {
		priority = &Priority{ID: m.Priority.ID, Name: m.Priority.Name}
	}
	return &Issue{
		ID:             m.ID,
		ProjectID:      m.ProjectID,
		IssueKey:       m.IssueKey,
		KeyID:          m.KeyID,
		IssueType:      issueTypeFromModel(m.IssueType),
		Summary:        m.Summary,
		Description:    m.Description,
		Resolution:     resolutionFromModel(m.Resolution),
		Priority:       priority,
		Status:         statusFromModel(m.Status),
		Assignee:       userFromModel(m.Assignee),
		Categories:     categoriesFromModel(m.Category),
		Versions:       versionsFromModel(m.Versions),
		Milestones:     versionsFromModel(m.Milestone),
		StartDate:      m.StartDate,
		DueDate:        m.DueDate,
		EstimatedHours: m.EstimatedHours,
		ActualHours:    m.ActualHours,
		ParentIssueID:  m.ParentIssueID,
		CreatedUser:    userFromModel(m.CreatedUser),
		Created:        m.Created,
		UpdatedUser:    userFromModel(m.UpdatedUser),
		Updated:        m.Updated,
		CustomFields:   issueCustomFieldsFromModel(m.CustomFields),
		Attachments:    attachmentsFromModel(m.Attachments),
		SharedFiles:    sharedFilesFromModel(m.SharedFiles),
		Stars:          starsFromModel(m.Stars),

		ExternalFileLinks: externalFileLinksFromModel(m.ExternalFileLinks),

		ChildIssueSummary: childIssueSummaryFromModel(m.ChildIssueSummary),
	}
}

func externalFileLinksFromModel(m []*model.ExternalFileLink) []*ExternalFileLink {
	if m == nil {
		return nil
	}
	result := make([]*ExternalFileLink, len(m))
	for i, v := range m {
		result[i] = &ExternalFileLink{
			ID:          v.ID,
			ServiceType: v.ServiceType,
			Name:        v.Name,
			URL:         v.URL,
			CreatedUser: userFromModel(v.CreatedUser),
			Created:     v.Created,
			UpdatedUser: userFromModel(v.UpdatedUser),
			Updated:     v.Updated,
		}
	}
	return result
}

func issueCustomFieldFromModel(m *model.IssueCustomField) *IssueCustomField {
	if m == nil {
		return nil
	}
	var items []*CustomFieldItem
	if m.Items != nil {
		items = make([]*CustomFieldItem, len(m.Items))
		for i, v := range m.Items {
			items[i] = customFieldItemFromModel(v)
		}
	}
	return &IssueCustomField{
		ID:   m.ID,
		Type: CustomFieldType(m.FieldTypeID),
		Name: m.Name,

		Text:       m.Text,
		Number:     m.Number,
		Date:       m.Date,
		Items:      items,
		OtherValue: m.OtherValue,
	}
}

func issueCustomFieldsFromModel(m []*model.IssueCustomField) []*IssueCustomField {
	if m == nil {
		return nil
	}
	result := make([]*IssueCustomField, len(m))
	for i, v := range m {
		result[i] = issueCustomFieldFromModel(v)
	}
	return result
}

func childIssueSummaryFromModel(m *model.ChildIssueSummary) *ChildIssueSummary {
	if m == nil {
		return nil
	}
	return &ChildIssueSummary{Total: m.Total, Closed: m.Closed}
}

func issuesFromModel(m []*model.Issue) []*Issue {
	if m == nil {
		return nil
	}
	result := make([]*Issue, len(m))
	for i, v := range m {
		result[i] = issueFromModel(v)
	}
	return result
}

func relatedIssueFromModel(m *model.RelatedIssue) *RelatedIssue {
	if m == nil {
		return nil
	}
	return &RelatedIssue{
		Issue: *issueFromModel(&m.Issue),
		Type:  IssueRelationType(m.Type),
	}
}

func relatedIssuesFromModel(ms []*model.RelatedIssue) []*RelatedIssue {
	if ms == nil {
		return nil
	}
	result := make([]*RelatedIssue, len(ms))
	for i, v := range ms {
		result[i] = relatedIssueFromModel(v)
	}
	return result
}

func priorityFromModel(m *model.Priority) *Priority {
	if m == nil {
		return nil
	}
	return &Priority{ID: m.ID, Name: m.Name}
}

func prioritiesFromModel(ms []*model.Priority) []*Priority {
	if ms == nil {
		return nil
	}
	result := make([]*Priority, len(ms))
	for i, v := range ms {
		result[i] = priorityFromModel(v)
	}
	return result
}

func projectFromModel(m *model.Project) *Project {
	if m == nil {
		return nil
	}
	return &Project{
		ID:                                m.ID,
		ProjectKey:                        m.ProjectKey,
		Name:                              m.Name,
		ChartEnabled:                      m.ChartEnabled,
		SubtaskingEnabled:                 m.SubtaskingEnabled,
		ProjectLeaderCanEditProjectLeader: m.ProjectLeaderCanEditProjectLeader,
		TextFormattingRule:                TextFormattingRule(m.TextFormattingRule),
		Archived:                          m.Archived,
		UseResolvedForChart:               m.UseResolvedForChart,
		UseWiki:                           m.UseWiki,
		UseDocument:                       m.UseDocument,
		UseFileSharing:                    m.UseFileSharing,
		UseWikiTreeView:                   m.UseWikiTreeView,
		UseGit:                            m.UseGit,
		UseOriginalImageSizeAtWiki:        m.UseOriginalImageSizeAtWiki,
		DisplayOrder:                      m.DisplayOrder,
		UseDevAttributes:                  m.UseDevAttributes,
		GrandchildIssueEnabled:            m.GrandchildIssueEnabled,
	}
}

func projectsFromModel(ms []*model.Project) []*Project {
	if ms == nil {
		return nil
	}

	result := make([]*Project, len(ms))
	for i, v := range ms {
		result[i] = projectFromModel(v)
	}
	return result
}

func customFieldItemFromModel(m *model.CustomFieldItem) *CustomFieldItem {
	if m == nil {
		return nil
	}
	return &CustomFieldItem{
		ID:           m.ID,
		Name:         m.Name,
		DisplayOrder: m.DisplayOrder,
	}
}

func customFieldFromModel(m *model.CustomField) *CustomField {
	if m == nil {
		return nil
	}
	items := make([]*CustomFieldItem, len(m.Items))
	for i, v := range m.Items {
		items[i] = customFieldItemFromModel(v)
	}
	return &CustomField{
		ID:                     m.ID,
		Type:                   CustomFieldType(m.TypeID),
		Name:                   m.Name,
		Description:            m.Description,
		Required:               m.Required,
		ApplicableIssueTypeIDs: m.ApplicableIssueTypeIDs,
		AllowAddItem:           m.AllowAddItem,
		Items:                  items,

		Min:          numberFromCustomFieldBound(m.Min),
		Max:          numberFromCustomFieldBound(m.Max),
		InitialValue: m.InitialValue,
		Unit:         m.Unit,
		MinDate:      dateFromCustomFieldBound(m.Min),
		MaxDate:      dateFromCustomFieldBound(m.Max),
		InitialDate:  customFieldInitialDateFromModel(m.InitialDate),
		AllowInput:   m.AllowInput,

		ProjectID:    m.ProjectID,
		UseIssueType: m.UseIssueType,
		DisplayOrder: m.DisplayOrder,
		Version:      m.Version,
	}
}

func numberFromCustomFieldBound(b *model.CustomFieldBound) *float64 {
	if b == nil {
		return nil
	}
	return b.Number
}

func dateFromCustomFieldBound(b *model.CustomFieldBound) time.Time {
	if b == nil || b.Date == nil {
		return time.Time{}
	}
	return *b.Date
}

func customFieldInitialDateFromModel(m *model.CustomFieldInitialDate) *CustomFieldInitialDate {
	if m == nil {
		return nil
	}
	return &CustomFieldInitialDate{
		InitialValueType: CustomFieldInitialValueType(m.ID),
		Shift:            m.Shift,
		Date:             m.Date,
	}
}

func customFieldsFromModel(m []*model.CustomField) []*CustomField {
	if m == nil {
		return nil
	}
	result := make([]*CustomField, len(m))
	for i, v := range m {
		result[i] = customFieldFromModel(v)
	}
	return result
}

func webhookFromModel(m *model.Webhook) *Webhook {
	if m == nil {
		return nil
	}

	return &Webhook{
		ID:              m.ID,
		Name:            m.Name,
		Description:     m.Description,
		HookURL:         m.HookURL,
		AllEvent:        m.AllEvent,
		ActivityTypeIDs: activityTypesFromModel(m.ActivityTypeIDs),
		CreatedUser:     userFromModel(m.CreatedUser),
		Created:         m.Created,
		UpdatedUser:     userFromModel(m.UpdatedUser),
		Updated:         m.Updated,
	}
}

func activityTypesFromModel(ids []int) []ActivityType {
	if ids == nil {
		return nil
	}

	result := make([]ActivityType, len(ids))
	for i, v := range ids {
		result[i] = ActivityType(v)
	}
	return result
}

func webhooksFromModel(ms []*model.Webhook) []*Webhook {
	if ms == nil {
		return nil
	}

	result := make([]*Webhook, len(ms))
	for i, v := range ms {
		result[i] = webhookFromModel(v)
	}
	return result
}

func issueTypeFromModel(m *model.IssueType) *IssueType {
	if m == nil {
		return nil
	}
	return &IssueType{
		ID:           m.ID,
		ProjectID:    m.ProjectID,
		Name:         m.Name,
		Color:        m.Color,
		DisplayOrder: m.DisplayOrder,

		TemplateSummary:     m.TemplateSummary,
		TemplateDescription: m.TemplateDescription,
	}
}

func issueTypesFromModel(ms []*model.IssueType) []*IssueType {
	if ms == nil {
		return nil
	}
	result := make([]*IssueType, len(ms))
	for i, v := range ms {
		result[i] = issueTypeFromModel(v)
	}
	return result
}

func statusFromModel(m *model.Status) *Status {
	if m == nil {
		return nil
	}
	return &Status{
		ID:           m.ID,
		ProjectID:    m.ProjectID,
		Name:         m.Name,
		Color:        m.Color,
		DisplayOrder: m.DisplayOrder,
	}
}

func statusesFromModel(ms []*model.Status) []*Status {
	if ms == nil {
		return nil
	}
	result := make([]*Status, len(ms))
	for i, v := range ms {
		result[i] = statusFromModel(v)
	}
	return result
}

func categoryFromModel(m *model.Category) *Category {
	if m == nil {
		return nil
	}
	return &Category{
		ID:           m.ID,
		Name:         m.Name,
		DisplayOrder: m.DisplayOrder,

		ProjectID: m.ProjectID,
	}
}

func categoriesFromModel(ms []*model.Category) []*Category {
	if ms == nil {
		return nil
	}
	result := make([]*Category, len(ms))
	for i, v := range ms {
		result[i] = categoryFromModel(v)
	}
	return result
}

func pullRequestFromModel(m *model.PullRequest) *PullRequest {
	if m == nil {
		return nil
	}
	return &PullRequest{
		ID:           m.ID,
		ProjectID:    m.ProjectID,
		RepositoryID: m.RepositoryID,
		Number:       m.Number,
		Summary:      m.Summary,
		Description:  m.Description,
		Base:         m.Base,
		Branch:       m.Branch,
		Status:       pullRequestStatusFromModel(m.Status),
		Assignee:     userFromModel(m.Assignee),
		Issue:        issueFromModel(m.Issue),
		BaseCommit:   m.BaseCommit,
		BranchCommit: m.BranchCommit,
		MergeCommit:  m.MergeCommit,
		CloseAt:      m.CloseAt,
		MergeAt:      m.MergeAt,
		CreatedUser:  userFromModel(m.CreatedUser),
		Created:      m.Created,
		UpdatedUser:  userFromModel(m.UpdatedUser),
		Updated:      m.Updated,
		Attachments:  attachmentsFromModel(m.Attachments),
		Stars:        starsFromModel(m.Stars),
	}
}

func pullRequestsFromModel(ms []*model.PullRequest) []*PullRequest {
	if ms == nil {
		return nil
	}
	result := make([]*PullRequest, len(ms))
	for i, v := range ms {
		result[i] = pullRequestFromModel(v)
	}
	return result
}

func pullRequestStatusFromModel(m *model.Status) *PullRequestStatus {
	if m == nil {
		return nil
	}
	return &PullRequestStatus{
		ID:   m.ID,
		Name: m.Name,
	}
}

func rateLimitFromModel(m *model.RateLimit) *RateLimit {
	if m == nil {
		return nil
	}
	return &RateLimit{
		Read:   rateLimitStatusFromModel(m.Read),
		Update: rateLimitStatusFromModel(m.Update),
		Search: rateLimitStatusFromModel(m.Search),
		Icon:   rateLimitStatusFromModel(m.Icon),
	}
}

func rateLimitStatusFromModel(m *model.RateLimitTypeStatus) *RateLimitStatus {
	if m == nil {
		return nil
	}
	return &RateLimitStatus{
		Limit:     m.Limit,
		Remaining: m.Remaining,
		Reset:     time.Unix(m.Reset, 0).UTC(),
	}
}

func recentlyViewedIssueFromModel(m *model.RecentlyViewedIssue) *RecentlyViewedIssue {
	if m == nil {
		return nil
	}
	return &RecentlyViewedIssue{
		Issue:   issueFromModel(m.Issue),
		Updated: m.Updated,
	}
}

func recentlyViewedIssuesFromModel(ms []*model.RecentlyViewedIssue) []*RecentlyViewedIssue {
	if ms == nil {
		return nil
	}
	result := make([]*RecentlyViewedIssue, len(ms))
	for i, v := range ms {
		result[i] = recentlyViewedIssueFromModel(v)
	}
	return result
}

func recentlyViewedProjectFromModel(m *model.RecentlyViewedProject) *RecentlyViewedProject {
	if m == nil {
		return nil
	}
	return &RecentlyViewedProject{
		Project: projectFromModel(m.Project),
		Updated: m.Updated,
	}
}

func recentlyViewedProjectsFromModel(ms []*model.RecentlyViewedProject) []*RecentlyViewedProject {
	if ms == nil {
		return nil
	}
	result := make([]*RecentlyViewedProject, len(ms))
	for i, v := range ms {
		result[i] = recentlyViewedProjectFromModel(v)
	}
	return result
}

func recentlyViewedWikiFromModel(m *model.RecentlyViewedWiki) *RecentlyViewedWiki {
	if m == nil {
		return nil
	}
	return &RecentlyViewedWiki{
		Wiki:    wikiFromModel(m.Page),
		Updated: m.Updated,
	}
}

func recentlyViewedWikisFromModel(ms []*model.RecentlyViewedWiki) []*RecentlyViewedWiki {
	if ms == nil {
		return nil
	}
	result := make([]*RecentlyViewedWiki, len(ms))
	for i, v := range ms {
		result[i] = recentlyViewedWikiFromModel(v)
	}
	return result
}

func gitRepositoryFromModel(m *model.Repository) *GitRepository {
	if m == nil {
		return nil
	}
	return &GitRepository{
		ID:           m.ID,
		ProjectID:    m.ProjectID,
		Name:         m.Name,
		Description:  m.Description,
		HookURL:      m.HookURL,
		HTTPURL:      m.HTTPURL,
		SSHURL:       m.SSHURL,
		DisplayOrder: m.DisplayOrder,
		PushedAt:     m.PushedAt,
		CreatedUser:  userFromModel(m.CreatedUser),
		Created:      m.Created,
		UpdatedUser:  userFromModel(m.UpdatedUser),
		Updated:      m.Updated,
	}
}

func gitRepositoriesFromModel(ms []*model.Repository) []*GitRepository {
	if ms == nil {
		return nil
	}
	result := make([]*GitRepository, len(ms))
	for i, v := range ms {
		result[i] = gitRepositoryFromModel(v)
	}
	return result
}

func resolutionsFromModel(ms []*model.Resolution) []*Resolution {
	if ms == nil {
		return nil
	}
	result := make([]*Resolution, len(ms))
	for i, v := range ms {
		result[i] = resolutionFromModel(v)
	}
	return result
}

func spaceFromModel(m *model.Space) *Space {
	if m == nil {
		return nil
	}
	return &Space{
		SpaceKey:           m.SpaceKey,
		Name:               m.Name,
		OwnerID:            m.OwnerID,
		Lang:               m.Lang,
		Timezone:           m.Timezone,
		ReportSendTime:     m.ReportSendTime,
		TextFormattingRule: TextFormattingRule(m.TextFormattingRule),
		Created:            m.Created,
		Updated:            m.Updated,
	}
}

func projectDiskUsageFromModel(m *model.ProjectDiskUsage) *ProjectDiskUsage {
	if m == nil {
		return nil
	}
	return &ProjectDiskUsage{
		ProjectID:   m.ProjectID,
		Issue:       m.Issue,
		Wiki:        m.Wiki,
		File:        m.File,
		Subversion:  m.Subversion,
		Git:         m.Git,
		GitLFS:      m.GitLFS,
		Document:    m.Document,
		PullRequest: m.PullRequest,
	}
}

func spaceDiskUsageFromModel(m *model.SpaceDiskUsage) *SpaceDiskUsage {
	if m == nil {
		return nil
	}
	details := make([]*ProjectDiskUsage, len(m.Details))
	for i, v := range m.Details {
		details[i] = projectDiskUsageFromModel(v)
	}
	return &SpaceDiskUsage{
		Capacity:    m.Capacity,
		Issue:       m.Issue,
		Wiki:        m.Wiki,
		File:        m.File,
		Subversion:  m.Subversion,
		Git:         m.Git,
		GitLFS:      m.GitLFS,
		Document:    m.Document,
		PullRequest: m.PullRequest,
		Details:     details,
	}
}

func licenceFromModel(m *model.Licence) *Licence {
	if m == nil {
		return nil
	}
	return &Licence{
		Active:                            m.Active,
		AttachmentLimit:                   m.AttachmentLimit,
		AttachmentLimitPerFile:            m.AttachmentLimitPerFile,
		AttachmentNumLimit:                m.AttachmentNumLimit,
		Attribute:                         m.Attribute,
		AttributeLimit:                    m.AttributeLimit,
		Burndown:                          m.Burndown,
		CommentLimit:                      m.CommentLimit,
		ComponentLimit:                    m.ComponentLimit,
		Created:                           m.Created,
		CreatedUserID:                     m.CreatedUserID,
		FileSharing:                       m.FileSharing,
		Gantt:                             m.Gantt,
		Git:                               m.Git,
		GrandchildIssueEnabled:            m.GrandchildIssueEnabled,
		IssueLimit:                        m.IssueLimit,
		IssueTemplate:                     m.IssueTemplate,
		LicenceTypeID:                     m.LicenceTypeID,
		LimitDate:                         m.LimitDate,
		NulabAccount:                      m.NulabAccount,
		NulabAppsIntegration:              m.NulabAppsIntegration,
		ParentChildIssue:                  m.ParentChildIssue,
		PostIssueByMail:                   m.PostIssueByMail,
		ProjectLimit:                      m.ProjectLimit,
		PullRequestAttachmentLimitPerFile: m.PullRequestAttachmentLimitPerFile,
		PullRequestAttachmentNumLimit:     m.PullRequestAttachmentNumLimit,
		RemoteAddress:                     m.RemoteAddress,
		RemoteAddressLimit:                m.RemoteAddressLimit,
		StartedOn:                         m.StartedOn,
		StorageLimit:                      m.StorageLimit,
		SubscribedOn:                      m.SubscribedOn,
		TrialExpiryDate:                   m.TrialExpiryDate,
		Updated:                           m.Updated,
		UpdatedUserID:                     m.UpdatedUserID,
		UserLimit:                         m.UserLimit,
		VersionLimit:                      m.VersionLimit,
		WikiAttachment:                    m.WikiAttachment,
		WikiAttachmentLimitPerFile:        m.WikiAttachmentLimitPerFile,
		WikiAttachmentNumLimit:            m.WikiAttachmentNumLimit,
	}
}

func spaceNotificationFromModel(m *model.SpaceNotification) *SpaceNotification {
	if m == nil {
		return nil
	}
	return &SpaceNotification{
		Content: m.Content,
		Updated: m.Updated,
	}
}

func starFromModel(m *model.Star) *Star {
	if m == nil {
		return nil
	}
	return &Star{
		ID:        m.ID,
		Comment:   m.Comment,
		URL:       m.URL,
		Title:     m.Title,
		Presenter: userFromModel(m.Presenter),
		Created:   m.Created,
	}
}

func starsFromModel(ms []*model.Star) []*Star {
	if ms == nil {
		return nil
	}
	result := make([]*Star, len(ms))
	for i, v := range ms {
		result[i] = starFromModel(v)
	}
	return result
}

func teamFromModel(m *model.Team) *Team {
	if m == nil {
		return nil
	}
	return &Team{
		ID:           m.ID,
		Name:         m.Name,
		Members:      usersFromModel(m.Members),
		DisplayOrder: m.DisplayOrder,
		CreatedUser:  userFromModel(m.CreatedUser),
		Created:      m.Created,
		UpdatedUser:  userFromModel(m.UpdatedUser),
		Updated:      m.Updated,
	}
}

func teamsFromModel(ms []*model.Team) []*Team {
	if ms == nil {
		return nil
	}
	result := make([]*Team, len(ms))
	for i, v := range ms {
		result[i] = teamFromModel(v)
	}
	return result
}

func userFromModel(m *model.User) *User {
	if m == nil {
		return nil
	}
	return &User{
		ID:          m.ID,
		UserID:      m.UserID,
		Name:        m.Name,
		RoleType:    Role(m.RoleType),
		Lang:        m.Lang,
		MailAddress: m.MailAddress,

		NulabAccount: nulabAccountFromModel(m.NulabAccount),
		Keyword:      m.Keyword,

		LastLoginTime: m.LastLoginTime,
	}
}

func nulabAccountFromModel(m *model.NulabAccount) *NulabAccount {
	if m == nil {
		return nil
	}
	return &NulabAccount{
		NulabID:  m.NulabID,
		Name:     m.Name,
		UniqueID: m.UniqueID,
		IconURL:  m.IconURL,
	}
}

func usersFromModel(ms []*model.User) []*User {
	if ms == nil {
		return nil
	}
	result := make([]*User, len(ms))
	for i, v := range ms {
		result[i] = userFromModel(v)
	}
	return result
}

func watchingFromModel(m *model.Watching) *Watching {
	if m == nil {
		return nil
	}
	return &Watching{
		ID:                  m.ID,
		ResourceAlreadyRead: m.ResourceAlreadyRead,
		Note:                m.Note,
		Type:                m.Type,
		Issue:               issueFromModel(m.Issue),
		LastContentUpdated:  m.LastContentUpdated,
		Created:             m.Created,
		Updated:             m.Updated,
	}
}

func watchingsFromModel(ms []*model.Watching) []*Watching {
	if ms == nil {
		return nil
	}
	result := make([]*Watching, len(ms))
	for i, v := range ms {
		result[i] = watchingFromModel(v)
	}
	return result
}

func wikiFromModel(m *model.Wiki) *Wiki {
	if m == nil {
		return nil
	}
	tags := make([]*WikiTag, len(m.Tags))
	for i, v := range m.Tags {
		tags[i] = wikiTagFromModel(v)
	}
	attachments := make([]*Attachment, len(m.Attachments))
	for i, v := range m.Attachments {
		attachments[i] = attachmentFromModel(v)
	}
	sharedFiles := make([]*SharedFile, len(m.SharedFiles))
	for i, v := range m.SharedFiles {
		sharedFiles[i] = sharedFileFromModel(v)
	}
	stars := make([]*Star, len(m.Stars))
	for i, v := range m.Stars {
		stars[i] = starFromModel(v)
	}
	return &Wiki{
		ID:          m.ID,
		ProjectID:   m.ProjectID,
		Name:        m.Name,
		Content:     m.Content,
		Tags:        tags,
		Attachments: attachments,
		SharedFiles: sharedFiles,
		Stars:       stars,
		Migration:   wikiMigrationFromModel(m.Migration),
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     m.Created,
		UpdatedUser: userFromModel(m.UpdatedUser),
		Updated:     m.Updated,
	}
}

func wikisFromModel(ms []*model.Wiki) []*Wiki {
	if ms == nil {
		return nil
	}
	result := make([]*Wiki, len(ms))
	for i, v := range ms {
		result[i] = wikiFromModel(v)
	}
	return result
}

func wikiMigrationFromModel(m *model.WikiMigration) *WikiMigration {
	if m == nil {
		return nil
	}
	return &WikiMigration{
		DocumentID: m.DocumentID,
		Status:     WikiMigrationStatus(m.Status),
	}
}

func wikiHistoryFromModel(m *model.WikiHistory) *WikiHistory {
	if m == nil {
		return nil
	}
	return &WikiHistory{
		WikiID:      m.PageID,
		Version:     m.Version,
		Name:        m.Name,
		Content:     m.Content,
		CreatedUser: userFromModel(m.CreatedUser),
		Created:     m.Created,
	}
}

func wikiHistoriesFromModel(ms []*model.WikiHistory) []*WikiHistory {
	if ms == nil {
		return nil
	}
	result := make([]*WikiHistory, len(ms))
	for i, v := range ms {
		result[i] = wikiHistoryFromModel(v)
	}
	return result
}

// marshalModel encodes model, which is a struct, for the MarshalJSON method of
// a public model. Every exported field that has a json tag is written, in the
// order of the struct. It differs from [json.Marshal] in that these are null:
//   - a [time.Time] without a value
//   - a field whose key is in nullKeys, if it holds the zero value
//
// HTML characters are not escaped here, so that the caller of [json.Encoder]
// can choose it with SetEscapeHTML. [json.Marshal] escapes them afterwards.
func marshalModel(model any, nullKeys ...string) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)

	for _, f := range reflect.VisibleFields(reflect.TypeOf(model)) {
		key, ok := f.Tag.Lookup("json")
		if !ok {
			continue
		}
		if buf.Len() == 0 {
			buf.WriteByte('{')
		} else {
			buf.WriteByte(',')
		}
		buf.WriteString(strconv.Quote(key))
		buf.WriteByte(':')

		value := reflect.ValueOf(model).FieldByIndex(f.Index)
		if value.IsZero() && (f.Type == reflect.TypeFor[time.Time]() || slices.Contains(nullKeys, key)) {
			buf.WriteString("null")
			continue
		}
		if err := enc.Encode(value.Interface()); err != nil {
			return nil, err
		}
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}
