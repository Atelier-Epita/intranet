// Package eventsync pushes the public intranet events to the authorized guilds as Discord
// scheduled events (EXTERNAL, GUILD_ONLY). A series only exists once on Discord: its next
// occurrence, when it starts within the sync window. Data comes from the public events API only.
package eventsync

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
)

// Discord limits.
const (
	maxName        = 100
	maxDescription = 1000
	maxLocation    = 100
)

// Slot is the time span of one occurrence.
type Slot struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

// PublicEvent is a public event as served by GET /v1/public/events/{id}.
type PublicEvent struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	SiteID      string `json:"site_id"`
	Location    string `json:"location"`
	AllDay      bool   `json:"all_day"`
	Recurring   bool   `json:"recurring"`
	// Next is the next occurrence ending after now; nil once the series is over.
	Next *Slot `json:"next"`
}

// truncate cuts s to at most n runes, with an ellipsis when cut.
func truncate(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

// Content builds the Discord scheduled event of the next occurrence of e; the description ends
// with the link to the public event page.
func Content(e PublicEvent, publicURL string) discordapi.ScheduledEvent {
	link := strings.TrimRight(publicURL, "/") + "/events/" + e.ID
	desc := link
	if d := strings.TrimSpace(e.Description); d != "" {
		desc = truncate(d, maxDescription-utf8.RuneCountInString(link)-2) + "\n\n" + link
	}
	name := truncate(e.Title, maxName)
	if name == "" {
		name = "Événement"
	}
	loc := truncate(e.Location, maxLocation)
	if loc == "" {
		loc = truncate(link, maxLocation)
	}
	return discordapi.ScheduledEvent{Name: name, Description: desc, Location: loc,
		Start: e.Next.StartsAt.UTC(), End: e.Next.EndsAt.UTC()}
}

// Hash fingerprints the pushed content.
func Hash(e discordapi.ScheduledEvent) string {
	h := sha256.New()
	for _, s := range []string{e.Name, e.Description, e.Location, e.Start.Format(time.RFC3339), e.End.Format(time.RFC3339)} {
		h.Write([]byte(s))
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}
