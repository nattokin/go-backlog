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
    "lastLoginTime": "2024-01-01T00:00:00Z"
}`, User{
		ID:            1,
		UserID:        "admin",
		Name:          "Admin",
		RoleType:      2,
		Lang:          "ja",
		MailAddress:   "admin@example.com",
		LastLoginTime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	})
}
