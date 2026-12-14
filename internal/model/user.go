package model

import "time"

// User represents a Backlog user.
type User struct {
	ID          int    `json:"id,omitempty"`
	UserID      string `json:"userId,omitempty"`
	Name        string `json:"name,omitempty"`
	RoleType    int    `json:"roleType,omitempty"`
	Lang        string `json:"lang,omitempty"`
	MailAddress string `json:"mailAddress,omitempty"`

	NulabAccount *NulabAccount `json:"nulabAccount,omitempty"`
	Keyword      string        `json:"keyword,omitempty"`
	UniqueID     string        `json:"uniqueId,omitempty"`
	Icon         string        `json:"icon,omitempty"`

	LastLoginTime time.Time `json:"lastLoginTime,omitempty"`
}

// NulabAccount represents the Nulab account linked to a Backlog user.
type NulabAccount struct {
	NulabID  string `json:"nulabId,omitempty"`
	Name     string `json:"name,omitempty"`
	UniqueID string `json:"uniqueId,omitempty"`
	IconURL  string `json:"iconUrl,omitempty"`
}
