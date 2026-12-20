package guilds

import (
	"context"
	"sync"
	"time"

	"github.com/Atelier-Epita/intranet/services/discord/internal/discordapi"
)

// Info is what the UI shows of a guild, looked up live on Discord.
type Info struct {
	Name               string
	IconURL            string
	BotTopRolePosition int
}

// TopRoler returns the position of the bot's highest role in a guild.
type TopRoler interface {
	TopRole(ctx context.Context, guildID string) (int, error)
}

// InfoCache caches the live guild information for TTL.
type InfoCache struct {
	API   discordapi.API
	Roles TopRoler
	TTL   time.Duration

	mu sync.Mutex
	m  map[string]cached
}

type cached struct {
	info Info
	at   time.Time
}

func (c *InfoCache) get(id string) (Info, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.m[id]
	return e.info, ok && time.Since(e.at) < c.TTL
}

func (c *InfoCache) put(id string, i Info) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]cached{}
	}
	c.m[id] = cached{info: i, at: time.Now()}
}

// Get returns the information of one guild.
func (c *InfoCache) Get(ctx context.Context, id string) (Info, error) {
	if i, ok := c.get(id); ok {
		return i, nil
	}
	g, err := c.API.Guild(ctx, id)
	if err != nil {
		return Info{}, err
	}
	return c.complete(ctx, id, g)
}

func (c *InfoCache) complete(ctx context.Context, id string, g discordapi.Guild) (Info, error) {
	top, err := c.Roles.TopRole(ctx, id)
	if err != nil {
		return Info{}, err
	}
	i := Info{Name: g.Name, IconURL: g.IconURL, BotTopRolePosition: top}
	c.put(id, i)
	return i, nil
}

// Many returns the information of several guilds (one call for the names); guilds the bot left
// are missing from the result.
func (c *InfoCache) Many(ctx context.Context, ids []string) (map[string]Info, error) {
	out := map[string]Info{}
	var missing []string
	for _, id := range ids {
		if i, ok := c.get(id); ok {
			out[id] = i
		} else {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return out, nil
	}
	live, err := c.API.Guilds(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[string]discordapi.Guild{}
	for _, g := range live {
		byID[g.ID] = g
	}
	for _, id := range missing {
		g, ok := byID[id]
		if !ok {
			continue
		}
		i, err := c.complete(ctx, id, g)
		if err != nil {
			return nil, err
		}
		out[id] = i
	}
	return out, nil
}
