//go:build race

package discordapi

// raceEnabled skips tests hitting a data race inside disgo's gateway (heartbeat vs close).
const raceEnabled = true
