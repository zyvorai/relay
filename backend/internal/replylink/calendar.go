// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package replylink

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strings"
)

// A calendar token lets a calendar app, which cannot sign in, read one schedule's feed and
// nothing else. It does not expire; deleting the schedule or changing the server secret
// revokes it.
type Calendar struct {
	Tenant   string `json:"t"`
	Schedule string `json:"s"`
	Created  int64  `json:"c"` // the schedule's creation time, so a recreated id gets a new link
}

func calendarMAC(secret, payload []byte) []byte {
	k := hmac.New(sha256.New, secret)
	k.Write([]byte("revati/calendar/v1"))
	m := hmac.New(sha256.New, k.Sum(nil))
	m.Write(payload)
	return m.Sum(nil)
}

// SignCalendar returns the token for c.
func SignCalendar(secret []byte, c Calendar) (string, error) {
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	enc := base64.RawURLEncoding
	return enc.EncodeToString(b) + "." + enc.EncodeToString(calendarMAC(secret, b)), nil
}

// VerifyCalendar checks a token made by SignCalendar.
func VerifyCalendar(secret []byte, token string) (Calendar, error) {
	var c Calendar
	body, sig, ok := strings.Cut(token, ".")
	enc := base64.RawURLEncoding
	b, err1 := enc.DecodeString(body)
	got, err2 := enc.DecodeString(sig)
	if !ok || err1 != nil || err2 != nil || !hmac.Equal(got, calendarMAC(secret, b)) {
		return c, ErrInvalid
	}
	if err := json.Unmarshal(b, &c); err != nil || c.Tenant == "" || c.Schedule == "" {
		return c, ErrInvalid
	}
	return c, nil
}
