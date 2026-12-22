package main

import (
	"context"
	"errors"
	"fmt"
)

// guildCmd shows or switches a player's guild (docs/plans/guild-p1.md, G9).
func guildCmd(args []string) error {
	if len(args) < 1 || len(args) > 2 || (len(args) == 2 && args[1] != "on" && args[1] != "off") {
		fail(errors.New("guild takes a player and on or off"))
	}
	st, _, err := open()
	if err != nil {
		return err
	}
	defer st.Close()
	ctx := context.Background()
	p, err := st.PlayerByName(ctx, args[0])
	if err != nil {
		return fmt.Errorf("player %s: %w", args[0], err)
	}
	if len(args) == 2 {
		if err := st.SetGuildOn(ctx, p.ID, args[1] == "on"); err != nil {
			return err
		}
	}
	on, err := st.GuildOn(ctx, p.ID)
	if err != nil {
		return err
	}
	state := "off (plays the hero)"
	if on {
		state = "on (plays the guild; the hero was deleted when it was switched on)"
	}
	fmt.Printf("%s: guild %s\n", p.Name, state)
	return nil
}
