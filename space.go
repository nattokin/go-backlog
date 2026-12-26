package backlog

import (
	"context"
	"net/url"
	"time"

	"github.com/nattokin/go-backlog/internal/client"
	"github.com/nattokin/go-backlog/internal/model"
	"github.com/nattokin/go-backlog/internal/option"
)

// ──────────────────────────────────────────────────────────────
//  Space models
// ──────────────────────────────────────────────────────────────

// ProjectDiskUsage represents the disk usage of a single project, in bytes.
type ProjectDiskUsage struct {
	ProjectID   int
	Issue       int64
	Wiki        int64
	File        int64
	Subversion  int64
	Git         int64
	GitLFS      int64
	Document    int64
	PullRequest int64
}

// SpaceDiskUsage represents the disk usage of a space, in bytes.
// Details holds the breakdown by project.
type SpaceDiskUsage struct {
	Capacity    int64
	Issue       int64
	Wiki        int64
	File        int64
	Subversion  int64
	Git         int64
	GitLFS      int64
	Document    int64
	PullRequest int64
	Details     []*ProjectDiskUsage
}

// Licence represents the licence information for a Backlog space.
type Licence struct {
	Active                            bool
	AttachmentLimit                   int64
	AttachmentLimitPerFile            int64
	AttachmentNumLimit                int
	Attribute                         bool
	AttributeLimit                    int
	Burndown                          bool
	CommentLimit                      int
	ComponentLimit                    int
	Created                           time.Time
	CreatedUserID                     int
	FileSharing                       bool
	Gantt                             bool
	Git                               bool
	GrandchildIssueEnabled            bool
	IssueLimit                        int
	IssueTemplate                     bool
	LicenceTypeID                     int
	LimitDate                         time.Time
	NulabAccount                      bool
	NulabAppsIntegration              bool
	ParentChildIssue                  bool
	PostIssueByMail                   bool
	ProjectLimit                      int
	PullRequestAttachmentLimitPerFile int64
	PullRequestAttachmentNumLimit     int
	RemoteAddress                     bool
	RemoteAddressLimit                int
	StartedOn                         time.Time
	StorageLimit                      int64
	SubscribedOn                      time.Time
	// TrialExpiryDate is the date when the trial period of the space expires. It
	// is the zero value if the API returns null. The official documentation does
	// not describe it.
	TrialExpiryDate            time.Time
	Updated                    time.Time
	UpdatedUserID              int
	UserLimit                  int
	VersionLimit               int
	WikiAttachment             bool
	WikiAttachmentLimitPerFile int64
	WikiAttachmentNumLimit     int
}

// Space represents a Backlog space.
type Space struct {
	SpaceKey           string
	Name               string
	OwnerID            int
	Lang               string
	Timezone           string
	ReportSendTime     string
	TextFormattingRule TextFormattingRule
	Created            time.Time
	Updated            time.Time
}

// SpaceNotification represents the notification message set for a space.
type SpaceNotification struct {
	Content string
	Updated time.Time
}

// ──────────────────────────────────────────────────────────────
//  SpaceService
// ──────────────────────────────────────────────────────────────

// SpaceService handles communication with the space-related methods of the Backlog API.
type SpaceService struct {
	method *client.Method

	// Activity provides access to space activity-related API endpoints.
	Activity *SpaceActivityService
	// Attachment provides access to space attachment-related API endpoints.
	Attachment *SpaceAttachmentService
}

// Info returns information about your space.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-space/
func (s *SpaceService) Info(ctx context.Context, opts ...RequestOption) (*Space, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "space", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Space{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return spaceFromModel(&v), nil
}

// DiskUsage returns information about the disk usage of your space.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-space-disk-usage/
func (s *SpaceService) DiskUsage(ctx context.Context, opts ...RequestOption) (*SpaceDiskUsage, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "space/diskUsage", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.SpaceDiskUsage{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return spaceDiskUsageFromModel(&v), nil
}

// Licence returns the licence information of your space.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-licence/
func (s *SpaceService) Licence(ctx context.Context, opts ...RequestOption) (*Licence, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "space/licence", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.Licence{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return licenceFromModel(&v), nil
}

// Notification returns the space notification.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-space-notification/
func (s *SpaceService) Notification(ctx context.Context, opts ...RequestOption) (*SpaceNotification, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Get(ctx, "space/notification", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.SpaceNotification{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return spaceNotificationFromModel(&v), nil
}

// UpdateNotification updates the space notification.
//
// An empty content clears the notification.
//
// Only administrators can use this method.
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/update-space-notification/
func (s *SpaceService) UpdateNotification(ctx context.Context, content string, opts ...RequestOption) (*SpaceNotification, error) {
	form := url.Values{}
	fixed := []*option.Option{option.WithSpaceNotificationContent(content)}
	var cfg option.CallConfig
	if err := option.Apply(form, &cfg, nil, fixed, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Put(ctx, "space/notification", form, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v := model.SpaceNotification{}
	if err := client.DecodeResponse(resp, &v); err != nil {
		return nil, convertError(err)
	}

	return spaceNotificationFromModel(&v), nil
}

// Icon returns the icon image of a space.
// The caller is responsible for closing the Body of the returned [FileData].
// If the API responds with 204 No Content, it returns [ErrNoContent].
//
// The English API docs call this endpoint "Get Space Logo".
//
// This method accepts only the options of [OptionService], which every
// method accepts.
//
// Backlog API docs: https://developer.nulab.com/docs/backlog/api/2/get-space-logo/
func (s *SpaceService) Icon(ctx context.Context, opts ...RequestOption) (*FileData, error) {
	query := url.Values{}
	var cfg option.CallConfig
	if err := option.Apply(query, &cfg, nil, nil, toInnerOptions(opts)...); err != nil {
		return nil, convertError(err)
	}

	resp, err := s.method.Download(ctx, "space/image", query, cfg)
	if err != nil {
		return nil, convertError(err)
	}

	v, err := client.DownloadResponse(resp)
	return fileDataFromModel(v), convertError(err)
}

// ──────────────────────────────────────────────────────────────
//  Constructors
// ──────────────────────────────────────────────────────────────

func newSpaceService(method *client.Method) *SpaceService {
	return &SpaceService{
		method:     method,
		Activity:   newSpaceActivityService(method),
		Attachment: newSpaceAttachmentService(method),
	}
}
