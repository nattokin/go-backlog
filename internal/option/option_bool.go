package option

import (
	"net/url"
	"strconv"
)

// WithAddLast sets `addLast`.
func WithAddLast(enabled bool) *Option {
	return boolOption(ParamAddLast, enabled)
}

// WithAll sets `all`.
func WithAll(enabled bool) *Option {
	return boolOption(ParamAll, enabled)
}

// WithAllEvent sets `allEvent`.
func WithAllEvent(enabled bool) *Option {
	return boolOption(ParamAllEvent, enabled)
}

// WithAllowAddItem sets `allowAddItem`.
func WithAllowAddItem(allowAddItem bool) *Option {
	return boolOption(ParamAllowAddItem, allowAddItem)
}

// WithAllowInput sets `allowInput`.
func WithAllowInput(allowInput bool) *Option {
	return boolOption(ParamAllowInput, allowInput)
}

// WithAlreadyRead sets `alreadyRead`.
func WithAlreadyRead(enabled bool) *Option {
	return boolOption(ParamAlreadyRead, enabled)
}

// WithArchived sets `archived`.
func WithArchived(enabled bool) *Option {
	return boolOption(ParamArchived, enabled)
}

// WithAttachment sets `attachment`.
func WithAttachment(enabled bool) *Option {
	return boolOption(ParamAttachment, enabled)
}

// WithChartEnabled sets `chartEnabled`.
func WithChartEnabled(enabled bool) *Option {
	return boolOption(ParamChartEnabled, enabled)
}

// WithExcludeGroupMembers sets `excludeGroupMembers`.
func WithExcludeGroupMembers(enabled bool) *Option {
	return boolOption(ParamExcludeGroupMembers, enabled)
}

// WithGrandchildIssueEnabled sets `grandchildIssueEnabled`.
func WithGrandchildIssueEnabled(enabled bool) *Option {
	return boolOption(ParamGrandchildIssueEnabled, enabled)
}

// WithHasDueDate sets `hasDueDate`.
func WithHasDueDate(enabled bool) *Option {
	return boolOption(ParamHasDueDate, enabled)
}

// WithMailNotify sets `mailNotify`.
func WithMailNotify(enabled bool) *Option {
	return boolOption(ParamMailNotify, enabled)
}

// WithProjectLeaderCanEditProjectLeader sets `projectLeaderCanEditProjectLeader`.
func WithProjectLeaderCanEditProjectLeader(enabled bool) *Option {
	return boolOption(ParamProjectLeaderCanEditProjectLeader, enabled)
}

// WithRequired sets `required`.
func WithRequired(required bool) *Option {
	return boolOption(ParamRequired, required)
}

// WithResourceAlreadyRead sets `resourceAlreadyRead`.
func WithResourceAlreadyRead(enabled bool) *Option {
	return boolOption(ParamResourceAlreadyRead, enabled)
}

// WithSharedFile sets `sharedFile`.
func WithSharedFile(enabled bool) *Option {
	return boolOption(ParamSharedFile, enabled)
}

// WithSubtaskingEnabled sets `subtaskingEnabled`.
func WithSubtaskingEnabled(enabled bool) *Option {
	return boolOption(ParamSubtaskingEnabled, enabled)
}

// WithUseDevAttributes sets `useDevAttributes`.
func WithUseDevAttributes(enabled bool) *Option {
	return boolOption(ParamUseDevAttributes, enabled)
}

// WithUseDocument sets `useDocument`.
func WithUseDocument(enabled bool) *Option {
	return boolOption(ParamUseDocument, enabled)
}

// WithUseFileSharing sets `useFileSharing`.
func WithUseFileSharing(enabled bool) *Option {
	return boolOption(ParamUseFileSharing, enabled)
}

// WithUseGit sets `useGit`.
func WithUseGit(enabled bool) *Option {
	return boolOption(ParamUseGit, enabled)
}

// WithUseOriginalImageSizeAtWiki sets `useOriginalImageSizeAtWiki`.
func WithUseOriginalImageSizeAtWiki(enabled bool) *Option {
	return boolOption(ParamUseOriginalImageSizeAtWiki, enabled)
}

// WithUseResolvedForChart sets `useResolvedForChart`.
func WithUseResolvedForChart(enabled bool) *Option {
	return boolOption(ParamUseResolvedForChart, enabled)
}

// WithUseWiki sets `useWiki`.
func WithUseWiki(enabled bool) *Option {
	return boolOption(ParamUseWiki, enabled)
}

// WithUseWikiTreeView sets `useWikiTreeView`.
func WithUseWikiTreeView(enabled bool) *Option {
	return boolOption(ParamUseWikiTreeView, enabled)
}

func boolOption(paramType ParamType, enabled bool) *Option {
	return &Option{
		Type:    paramType,
		SetFunc: setBoolFunc(paramType, enabled),
	}
}

func setBoolFunc(key ParamType, value bool) func(url.Values) error {
	return func(v url.Values) error {
		v.Set(key.Value(), strconv.FormatBool(value))
		return nil
	}
}
