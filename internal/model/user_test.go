package model

import (
	"testing"
	"time"
)

func TestUser_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "id": 1,
    "userId": "admin",
    "name": "Admin",
    "roleType": 2,
    "lang": "ja",
    "mailAddress": "admin@example.com",
    "nulabAccount": {
        "nulabId": "nulab-id",
        "name": "Admin",
        "uniqueId": "admin",
        "iconUrl": "https://example.com/icon"
    },
    "keyword": "Admin ADMIN",
    "uniqueId": "admin",
    "icon": "icons/person_168.gif",
    "lastLoginTime": "2024-01-01T00:00:00Z"
}`, User{
		ID:            1,
		UserID:        "admin",
		Name:          "Admin",
		RoleType:      2,
		Lang:          "ja",
		MailAddress:   "admin@example.com",
		Keyword:       "Admin ADMIN",
		UniqueID:      "admin",
		Icon:          "icons/person_168.gif",
		LastLoginTime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		NulabAccount: &NulabAccount{
			NulabID:  "nulab-id",
			Name:     "Admin",
			UniqueID: "admin",
			IconURL:  "https://example.com/icon",
		},
	})
}

func TestNulabAccount_decode(t *testing.T) {
	t.Parallel()

	assertDecode(t, `
{
    "nulabId": "nulab-id",
    "name": "Admin",
    "uniqueId": "admin",
    "iconUrl": "https://example.com/icon"
}`, NulabAccount{
		NulabID:  "nulab-id",
		Name:     "Admin",
		UniqueID: "admin",
		IconURL:  "https://example.com/icon",
	})
}
