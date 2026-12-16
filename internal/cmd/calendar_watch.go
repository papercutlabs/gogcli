package cmd

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/api/calendar/v3"

	"github.com/steipete/gogcli/internal/outfmt"
)

type CalendarWatchCmd struct {
	CalendarID string        `arg:"" name:"calendarId" help:"Calendar ID (primary for the main calendar)"`
	Address    string        `name:"address" required:"" help:"HTTPS URL that receives push notifications"`
	Token      string        `name:"token" required:"" help:"Token Google echoes back in the X-Goog-Channel-Token header"`
	TTL        time.Duration `name:"ttl" help:"Channel lifetime, e.g. 10m, 168h (default: Google's default)"`
	ID         string        `name:"id" help:"Channel ID (default: random UUID)"`
}

func (c *CalendarWatchCmd) Run(ctx context.Context, flags *RootFlags) error {
	account, err := requireAccount(flags)
	if err != nil {
		return err
	}
	calendarID := strings.TrimSpace(c.CalendarID)
	address := strings.TrimSpace(c.Address)
	if calendarID == "" {
		return usage("empty calendarId")
	}
	if !strings.HasPrefix(address, "https://") {
		return usage("--address must be an https URL")
	}
	if c.TTL < 0 {
		return usage("--ttl must not be negative")
	}
	id := strings.TrimSpace(c.ID)
	if id == "" {
		id = uuid.NewString()
	}

	channel := &calendar.Channel{
		Id:      id,
		Type:    "web_hook",
		Address: address,
		Token:   c.Token,
	}
	if c.TTL > 0 {
		channel.Params = map[string]string{"ttl": strconv.FormatInt(int64(c.TTL/time.Second), 10)}
	}

	svc, err := newCalendarService(ctx, account)
	if err != nil {
		return err
	}
	resp, err := svc.Events.Watch(calendarID, channel).Context(ctx).Do()
	if err != nil {
		return err
	}

	expiration := ""
	if resp.Expiration > 0 {
		expiration = time.UnixMilli(resp.Expiration).UTC().Format(time.RFC3339)
	}
	return outfmt.WriteJSON(ctx, os.Stdout, map[string]any{
		"channel_id":   resp.Id,
		"resource_id":  resp.ResourceId,
		"resource_uri": resp.ResourceUri,
		"expiration":   expiration,
		"token":        resp.Token,
	})
}

type CalendarStopCmd struct {
	ChannelID  string `arg:"" name:"channelId" help:"Channel ID returned by calendar watch"`
	ResourceID string `arg:"" name:"resourceId" help:"Resource ID returned by calendar watch"`
}

func (c *CalendarStopCmd) Run(ctx context.Context, flags *RootFlags) error {
	account, err := requireAccount(flags)
	if err != nil {
		return err
	}
	channelID := strings.TrimSpace(c.ChannelID)
	resourceID := strings.TrimSpace(c.ResourceID)
	if channelID == "" || resourceID == "" {
		return errors.New("channelId and resourceId are required")
	}

	svc, err := newCalendarService(ctx, account)
	if err != nil {
		return err
	}
	if err := svc.Channels.Stop(&calendar.Channel{Id: channelID, ResourceId: resourceID}).Context(ctx).Do(); err != nil {
		return err
	}
	return outfmt.WriteJSON(ctx, os.Stdout, map[string]any{"ok": true})
}
