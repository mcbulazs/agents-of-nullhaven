package server

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"slices"

	"github.com/mcbulazs/agents-of-nullhaven/internal/guild"
	"github.com/mcbulazs/agents-of-nullhaven/internal/store"
)

// The guild page's debug panel: start the guild over, give it levels, and play made-up Claude actions on it
// through the same code as the hook's. Only for the players in DebugPlayers (everyone on a dev
// server), and only on their own guild.

func (s *Server) canDebug(p store.Player) bool {
	return s.Dev || slices.Contains(s.DebugPlayers, p.Name)
}

// debugPlayer is the signed-in player of a debug request; without the panel it is a 404.
func (s *Server) debugPlayer(w http.ResponseWriter, r *http.Request) (store.Player, bool) {
	if !s.sameOrigin(w, r) {
		return store.Player{}, false
	}
	if !s.allowPage() {
		w.Header().Set("Retry-After", "1")
		httpError(w, http.StatusTooManyRequests, "rate limited")
		return store.Player{}, false
	}
	p, ok := s.guildPlayer(w, r)
	if ok && !s.canDebug(p) {
		http.NotFound(w, r)
		return p, false
	}
	return p, ok
}

// postGuildDebugReset deletes the guild and its map; open pages load again and find a new one.
func (s *Server) postGuildDebugReset(w http.ResponseWriter, r *http.Request) {
	p, ok := s.debugPlayer(w, r)
	if !ok {
		return
	}
	if err := s.store.ResetGuild(r.Context(), p.ID); err != nil {
		s.internal(w, err)
		return
	}
	s.guildHub.publish(p.ID, map[string]bool{"reset": true})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

const (
	debugLevels = 5
	debugGrowth = 3 // levels every building gains with them
)

// postGuildDebugLevels gives the guild five levels at once (to see the town grow and its trees
// fill); open pages load again.
func (s *Server) postGuildDebugLevels(w http.ResponseWriter, r *http.Request) {
	p, ok := s.debugPlayer(w, r)
	if !ok {
		return
	}
	err := s.changeGuild(r.Context(), p.ID, func(st *guild.State, _ func() (*guild.World, error)) error {
		st.Level += debugLevels
		if st.Growth == nil {
			st.Growth = map[string]float64{}
		}
		for t, b := range st.Buildings() { // the buildings grow along, so the outer rings can be seen
			st.Growth[t] = guild.GrowthFor(b.Level + debugGrowth)
		}
		return nil
	})
	if err != nil {
		s.internal(w, err)
		return
	}
	s.guildHub.publish(p.ID, map[string]bool{"reset": true})
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

const debugSessions = 3

// postGuildDebugEvent plays one action of a made-up session ({"session": 1, "k": "strike",
// "ok": true}) and answers with the news the open pages get.
func (s *Server) postGuildDebugEvent(w http.ResponseWriter, r *http.Request) {
	p, ok := s.debugPlayer(w, r)
	if !ok {
		return
	}
	var in struct {
		Session int    `json:"session"`
		K       string `json:"k"`
		OK      bool   `json:"ok"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	if in.Session < 1 || in.Session > debugSessions || !guild.ValidKind(in.K) || !in.OK && (in.K == guild.Prompt || in.K == guild.End) {
		httpError(w, http.StatusBadRequest, "session (1 to 3), a known k and ok are required; a prompt or an end can't fail")
		return
	}
	sum := sha256.Sum256(fmt.Appendf(nil, "debug session %d", in.Session))
	news, err := s.playGuild(r.Context(), p.ID, hex.EncodeToString(sum[:16]), in.K, in.OK)
	if err != nil {
		s.internal(w, err)
		return
	}
	writeJSON(w, http.StatusOK, news)
}
