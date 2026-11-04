// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: Apache-2.0

package domain

import "time"

// Contact is a person (or a shared mailbox) that Relay can notify. It is separate from a login:
// a contact does not need to use the console to be paged.
type Contact struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	Name     string `json:"name"`
	// Channels maps a notification channel to this contact's address on it: an FCM token, a phone
	// number for sms, an email address, an ntfy topic.
	Channels map[string]string `json:"channels"`
	// Preferred orders the channels to fall back to when the channel an escalation step asks for
	// has no address for this contact.
	Preferred []string  `json:"preferred,omitempty"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Team is a named group; paging a team pages every enabled member.
type Team struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	Members   []string  `json:"members"` // contact ids
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Target names who to notify: a contact, a team, or whoever is on call on a schedule right now.
type Target struct {
	Kind string `json:"kind"` // TargetContact, TargetTeam or TargetSchedule
	ID   string `json:"id"`
}

const (
	TargetContact  = "contact"
	TargetTeam     = "team"
	TargetSchedule = "schedule"
)

// Rotation says how often the on-call person changes. Unit "hours" counts absolute hours; unit
// "days" counts calendar days in the schedule's time zone, so a handoff at 09:00 stays at 09:00
// local time across a daylight-saving change.
type Rotation struct {
	Every int    `json:"every"`
	Unit  string `json:"unit"` // "hours" or "days"
}

// Window limits a layer to part of the day, in the schedule's time zone. From and To are "HH:MM".
// When From is later than To the window crosses midnight (22:00 to 06:00); the weekday that
// counts is the one the window starts on. No Days means every day. Days use 0 = Sunday.
type Window struct {
	From string `json:"from"`
	To   string `json:"to"`
	Days []int  `json:"days,omitempty"`
}

// Layer is one rotation. Participants take turns, starting with the first at Start.
type Layer struct {
	Name         string    `json:"name"`
	Participants []string  `json:"participants"` // contact ids
	Start        time.Time `json:"start"`
	Rotation     Rotation  `json:"rotation"`
	Window       *Window   `json:"window,omitempty"`
}

// Schedule decides who is on call at any moment. Layers are listed highest priority first: the
// first layer that has someone on shift wins. An override beats every layer.
type Schedule struct {
	ID       string  `json:"id"`
	TenantID string  `json:"tenant_id"`
	Name     string  `json:"name"`
	Timezone string  `json:"timezone"` // IANA name, e.g. America/New_York
	Layers   []Layer `json:"layers"`
	// Fallback is a contact id paged when no layer has anyone on shift, so a gap in the
	// schedule never means nobody is told.
	Fallback  string    `json:"fallback,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Override puts a contact on call for a period regardless of the layers (a swap, a holiday).
type Override struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	ScheduleID string    `json:"schedule_id"`
	Contact    string    `json:"contact"`
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
	Note       string    `json:"note,omitempty"`
	CreatedBy  string    `json:"created_by,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
