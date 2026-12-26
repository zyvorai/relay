// Copyright 2026 Zyvor AI Labs
// SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0

package oncall

import (
	"strings"
	"time"
	"unicode/utf8"
)

// ICal renders shifts as an iCalendar (RFC 5545) feed. names maps contact ids to names.
func ICal(title, scheduleID string, shifts []Shift, names map[string]string, now time.Time) string {
	const stamp = "20060102T150405Z"
	var b strings.Builder
	line := func(s string) {
		// Lines are folded at 75 octets without splitting a character.
		for limit := 75; len(s) > limit; limit = 74 {
			cut := limit
			for !utf8.RuneStart(s[cut]) {
				cut--
			}
			b.WriteString(s[:cut] + "\r\n ")
			s = s[cut:]
		}
		b.WriteString(s + "\r\n")
	}
	text := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\r\n", `\n`, "\n", `\n`, "\r", `\n`)
	line("BEGIN:VCALENDAR")
	line("VERSION:2.0")
	line("PRODID:-//Zyvor//Revati//EN")
	line("X-WR-CALNAME:" + text.Replace(title))
	for _, sh := range shifts {
		who := names[sh.Contact]
		if who == "" {
			who = sh.Contact
		}
		line("BEGIN:VEVENT")
		line("UID:" + scheduleID + "-" + sh.From.UTC().Format(stamp) + "@revati")
		line("DTSTAMP:" + now.UTC().Format(stamp))
		line("DTSTART:" + sh.From.UTC().Format(stamp))
		line("DTEND:" + sh.To.UTC().Format(stamp))
		line("SUMMARY:" + text.Replace("On call: "+who))
		line("END:VEVENT")
	}
	line("END:VCALENDAR")
	return b.String()
}
