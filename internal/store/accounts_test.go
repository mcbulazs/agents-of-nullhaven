package store

import (
	"context"
	"database/sql"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)

func TestSignUp(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	week := t0.Add(7 * 24 * time.Hour)
	s.AddInvite(ctx, "anna", []byte("i1"), t0, week)
	s.AddInvite(ctx, "bob", []byte("i2"), t0, week)
	s.AddInvite(ctx, "cy", []byte("i3"), t0, t0.Add(time.Hour))

	p, err := s.SignUp(ctx, []byte("i1"), 42, "anna-gh", t0)
	if err != nil || p.Name != "anna" || p.GitHubID != 42 || p.GitHubLogin != "anna-gh" || p.Public {
		t.Fatalf("SignUp = %+v, %v", p, err)
	}
	if q, err := s.PlayerByGitHubID(ctx, 42); err != nil || q.ID != p.ID {
		t.Fatalf("PlayerByGitHubID = %+v, %v", q, err)
	}
	if q, err := s.PlayerByName(ctx, "anna"); err != nil || q.GitHubID != 42 {
		t.Fatalf("PlayerByName = %+v, %v", q, err)
	}
	if _, err := s.PlayerByGitHubID(ctx, 7); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown github id: %v", err)
	}
	if _, err := s.PlayerByName(ctx, "nobody"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown name: %v", err)
	}
	if _, err := s.SignUp(ctx, []byte("i1"), 43, "x", t0); !errors.Is(err, ErrInviteUsed) {
		t.Fatalf("spent invite: %v", err)
	}
	if _, err := s.SignUp(ctx, []byte("nope"), 43, "x", t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown invite: %v", err)
	}
	if _, err := s.SignUp(ctx, []byte("i3"), 43, "x", t0.Add(time.Hour+time.Second)); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("expired invite: %v", err)
	}
	// The same GitHub account can't take a second hero, and the invite stays unspent.
	if _, err := s.SignUp(ctx, []byte("i2"), 42, "anna-gh", t0); !errors.Is(err, ErrGitHubTaken) {
		t.Fatalf("taken github id: %v", err)
	}
	if p, err := s.SignUp(ctx, []byte("i2"), 50, "bob-gh", t0); err != nil || p.Name != "bob" {
		t.Fatalf("invite spent by a failed sign-up: %+v, %v", p, err)
	}
	if err := s.UpdateGitHubLogin(ctx, p.ID, "renamed"); err != nil {
		t.Fatal(err)
	}
	if q, _ := s.PlayerByGitHubID(ctx, 42); q.GitHubLogin != "renamed" {
		t.Fatalf("login = %q", q.GitHubLogin)
	}
	if err := s.UpdateGitHubLogin(ctx, 999, "x"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown player: %v", err)
	}
}

func TestSignUpAlreadyBoundInvite(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	// An invite made before the player got an account, used after it.
	s.AddInvite(ctx, "anna", []byte("i1"), t0, t0.Add(time.Hour))
	s.AddInvite(ctx, "anna", []byte("i2"), t0, t0.Add(time.Hour))
	if _, err := s.SignUp(ctx, []byte("i1"), 1, "a", t0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SignUp(ctx, []byte("i2"), 2, "b", t0); !errors.Is(err, ErrAlreadyBound) {
		t.Fatalf("second account on a bound hero: %v", err)
	}
	if _, err := s.AddInvite(ctx, "anna", []byte("i3"), t0, t0.Add(time.Hour)); !errors.Is(err, ErrAlreadyBound) {
		t.Fatalf("AddInvite for a bound player: %v", err)
	}
}

func TestInviteBindsExistingHero(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	// The operator's own hero: made by the old flow, with a machine and reports.
	s.AddInvite(ctx, "me", []byte("old"), t0, t0.Add(time.Hour))
	j, err := s.Join(ctx, []byte("old"), []byte("tok"), []byte("link"), t0)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := s.MachineByTokenHash(ctx, []byte("tok"))
	if _, err := s.RecordReport(ctx, Report{MachineID: m.ID, Session: "s", Turn: "t", V: 1, Agent: "claude-code",
		Start: t0, End: t0.Add(time.Minute), Body: "{}", ReceivedAt: t0}); err != nil {
		t.Fatal(err)
	}
	if created, err := s.AddInvite(ctx, "me", []byte("new"), t0, t0.Add(time.Hour)); err != nil || created {
		t.Fatalf("AddInvite = %v, %v", created, err)
	}
	p, err := s.SignUp(ctx, []byte("new"), 9, "me-gh", t0)
	if err != nil || p.ID != j.Player.ID {
		t.Fatalf("SignUp = %+v, %v; want the existing hero", p, err)
	}
	if rs, _ := s.PlayerReports(ctx, p.ID); len(rs) != 1 {
		t.Fatalf("reports after binding = %d, want 1", len(rs))
	}
}

func TestLogins(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	s.AddInvite(ctx, "anna", []byte("i"), t0, t0.Add(time.Hour))
	p, _ := s.SignUp(ctx, []byte("i"), 1, "a", t0)

	if err := s.CreateLogin(ctx, p.ID, []byte("L1"), t0, t0.Add(LoginTTL)); err != nil {
		t.Fatal(err)
	}
	if got, err := s.LoginPlayer(ctx, []byte("L1"), t0.Add(time.Hour)); err != nil || got.ID != p.ID {
		t.Fatalf("LoginPlayer = %+v, %v", got, err)
	}
	if _, err := s.LoginPlayer(ctx, []byte("zz"), t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown login: %v", err)
	}
	expiry := func(h string) int64 {
		var e int64
		if err := s.db.QueryRow("SELECT expires_at FROM logins WHERE token_hash = ?", []byte(h)).Scan(&e); err != nil {
			t.Fatal(err)
		}
		return e
	}
	// Used within a day of the last refresh: the expiry stays.
	if expiry("L1") != t0.Add(LoginTTL).UnixMilli() {
		t.Fatalf("expiry moved on a use within a day")
	}
	// Used after a day: it slides.
	day2 := t0.Add(25 * time.Hour)
	if _, err := s.LoginPlayer(ctx, []byte("L1"), day2); err != nil {
		t.Fatal(err)
	}
	if expiry("L1") != day2.Add(LoginTTL).UnixMilli() {
		t.Fatalf("expiry did not slide after a day")
	}
	// Expired.
	if _, err := s.LoginPlayer(ctx, []byte("L1"), day2.Add(LoginTTL+time.Second)); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expired login: %v", err)
	}
	// Creating a login clears expired ones.
	if err := s.CreateLogin(ctx, p.ID, []byte("L2"), day2.Add(LoginTTL+time.Hour), day2.Add(2*LoginTTL)); err != nil {
		t.Fatal(err)
	}
	var n int
	s.db.QueryRow("SELECT count(*) FROM logins").Scan(&n)
	if n != 1 {
		t.Fatalf("logins = %d, want only the new one", n)
	}
	if err := s.DeleteLogin(ctx, []byte("L2")); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoginPlayer(ctx, []byte("L2"), t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("logged out login works: %v", err)
	}
	if err := s.DeleteLogin(ctx, []byte("L2")); err != nil {
		t.Fatalf("second logout: %v", err)
	}
}

func signedUp(t *testing.T, s *Store, name string, gh int64) Player {
	t.Helper()
	ctx := context.Background()
	if _, err := s.AddInvite(ctx, name, []byte("inv-"+name), t0, t0.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	p, err := s.SignUp(ctx, []byte("inv-"+name), gh, name+"-gh", t0)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestInstallCodes(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p := signedUp(t, s, "anna", 1)
	hour := t0.Add(time.Hour)
	s.CreateInstallCode(ctx, p.ID, []byte("c1"), t0, hour)
	s.CreateInstallCode(ctx, p.ID, []byte("c2"), t0, hour)
	s.CreateInstallCode(ctx, p.ID, []byte("c3"), t0, hour)

	j, err := s.JoinWithInstallCode(ctx, []byte("c1"), []byte("t1"), t0)
	if err != nil || j.Machine != "anna-1" || j.Player.ID != p.ID {
		t.Fatalf("join = %+v, %v", j, err)
	}
	if m, err := s.MachineByTokenHash(ctx, []byte("t1")); err != nil || m.Name != "anna-1" {
		t.Fatalf("machine = %+v, %v", m, err)
	}
	if _, err := s.JoinWithInstallCode(ctx, []byte("c1"), []byte("t9"), t0); !errors.Is(err, ErrInviteUsed) {
		t.Fatalf("spent code: %v", err)
	}
	if _, err := s.JoinWithInstallCode(ctx, []byte("zz"), []byte("t9"), t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("wrong code: %v", err)
	}
	if _, err := s.JoinWithInstallCode(ctx, []byte("c2"), []byte("t9"), hour.Add(time.Second)); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("expired code: %v", err)
	}
	if j, err = s.JoinWithInstallCode(ctx, []byte("c3"), []byte("t3"), t0); err != nil || j.Machine != "anna-2" {
		t.Fatalf("second join = %+v, %v", j, err)
	}
	if _, err := s.MachineByTokenHash(ctx, []byte("t9")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("a refused join made a machine: %v", err)
	}
}

func TestRemoveMachine(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	a := signedUp(t, s, "anna", 1)
	b := signedUp(t, s, "bob", 2)
	s.CreateInstallCode(ctx, a.ID, []byte("ca"), t0, t0.Add(time.Hour))
	s.CreateInstallCode(ctx, b.ID, []byte("cb"), t0, t0.Add(time.Hour))
	s.JoinWithInstallCode(ctx, []byte("ca"), []byte("ta"), t0)
	s.JoinWithInstallCode(ctx, []byte("cb"), []byte("tb"), t0)
	ma, _ := s.MachineByTokenHash(ctx, []byte("ta"))
	mb, _ := s.MachineByTokenHash(ctx, []byte("tb"))
	if _, err := s.RecordReport(ctx, Report{MachineID: ma.ID, Session: "s", Turn: "t", V: 1, Agent: "claude-code",
		Start: t0, End: t0.Add(time.Minute), Body: "{}", ReceivedAt: t0}); err != nil {
		t.Fatal(err)
	}

	if err := s.RemoveMachine(ctx, a.ID, mb.ID, t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("another player's machine: %v", err)
	}
	if _, err := s.MachineByTokenHash(ctx, []byte("tb")); err != nil {
		t.Fatalf("bob's machine was touched: %v", err)
	}
	if err := s.RemoveMachine(ctx, a.ID, ma.ID, t0); err != nil {
		t.Fatal(err)
	}
	if _, err := s.MachineByTokenHash(ctx, []byte("ta")); !errors.Is(err, ErrNotFound) {
		t.Fatalf("removed machine still authenticates: %v", err)
	}
	if ms, _ := s.PlayerMachines(ctx, a.ID); len(ms) != 0 {
		t.Fatalf("removed machine still listed: %+v", ms)
	}
	if rs, _ := s.PlayerReports(ctx, a.ID); len(rs) != 1 {
		t.Fatalf("hero lost its reports: %d", len(rs))
	}
	if err := s.RemoveMachine(ctx, a.ID, ma.ID, t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("removing twice: %v", err)
	}
	// Numbering continues; the old name is not reused.
	s.CreateInstallCode(ctx, a.ID, []byte("ca2"), t0, t0.Add(time.Hour))
	if j, err := s.JoinWithInstallCode(ctx, []byte("ca2"), []byte("ta2"), t0); err != nil || j.Machine != "anna-2" {
		t.Fatalf("next machine = %+v, %v", j, err)
	}
}

func TestPublic(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	c := signedUp(t, s, "cy", 3)
	a := signedUp(t, s, "anna", 1)
	signedUp(t, s, "bob", 2)
	if ps, _ := s.PublicPlayers(ctx); len(ps) != 0 {
		t.Fatalf("public by default: %+v", ps)
	}
	s.SetPublic(ctx, c.ID, true)
	s.SetPublic(ctx, a.ID, true)
	ps, _ := s.PublicPlayers(ctx)
	if len(ps) != 2 || ps[0].Name != "anna" || ps[1].Name != "cy" || !ps[0].Public {
		t.Fatalf("PublicPlayers = %+v", ps)
	}
	s.SetPublic(ctx, c.ID, false)
	if ps, _ := s.PublicPlayers(ctx); len(ps) != 1 {
		t.Fatalf("after hiding: %+v", ps)
	}
	if err := s.SetPublic(ctx, 999, true); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown player: %v", err)
	}
}

func TestDeletePlayerAccountData(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p := signedUp(t, s, "anna", 1)
	s.CreateLogin(ctx, p.ID, []byte("L"), t0, t0.Add(LoginTTL))
	s.CreateInstallCode(ctx, p.ID, []byte("c"), t0, t0.Add(time.Hour))
	s.AddInvite(ctx, "anna2", []byte("pending"), t0, t0.Add(time.Hour))
	q, _ := s.PlayerByName(ctx, "anna2")
	if err := s.DeletePlayer(ctx, p.ID, t0); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ table, col string }{{"logins", "player_id"}, {"install_codes", "player_id"}, {"invites", "player_id"}} {
		var n int
		s.db.QueryRow("SELECT count(*) FROM "+tc.table+" WHERE "+tc.col+" = ?", p.ID).Scan(&n)
		if n != 0 {
			t.Fatalf("%s rows left for the deleted player: %d", tc.table, n)
		}
	}
	if _, err := s.LoginPlayer(ctx, []byte("L"), t0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("login of a deleted player works: %v", err)
	}
	if _, err := s.PlayerByGitHubID(ctx, 1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("github id still bound: %v", err)
	}
	// Another player's rows stay.
	var n int
	s.db.QueryRow("SELECT count(*) FROM invites WHERE player_id = ?", q.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("another player's invite went: %d", n)
	}
}

func TestMigration006EmptiesLinks(t *testing.T) {
	// A fresh database starts with no links; Join (the old flow) still sets one.
	s := openTest(t)
	ctx := context.Background()
	s.AddInvite(ctx, "anna", []byte("i"), t0, t0.Add(time.Hour))
	p, _ := s.PlayerByName(ctx, "anna")
	if p.GitHubID != 0 || p.GitHubLogin != "" || p.Public {
		t.Fatalf("new player = %+v", p)
	}
}

func TestExpiryBoundary(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p := signedUp(t, s, "anna", 1)
	exp := t0.Add(time.Hour)
	s.CreateLogin(ctx, p.ID, []byte("L"), t0, exp)
	if _, err := s.LoginPlayer(ctx, []byte("L"), exp.Add(-time.Millisecond)); err != nil {
		t.Fatalf("just before expiry: %v", err)
	}
	if _, err := s.LoginPlayer(ctx, []byte("L"), exp); !errors.Is(err, ErrNotFound) {
		t.Fatalf("login at expires_at: %v", err)
	}
	s.CreateInstallCode(ctx, p.ID, []byte("c"), t0, exp)
	if _, err := s.JoinWithInstallCode(ctx, []byte("c"), []byte("t"), exp); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("install code at expires_at: %v", err)
	}
	s.AddInvite(ctx, "bob", []byte("i"), t0, exp)
	if _, err := s.SignUp(ctx, []byte("i"), 2, "b", exp); !errors.Is(err, ErrInviteExpired) {
		t.Fatalf("invite at expires_at: %v", err)
	}
}

func TestSignUpRaces(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	s.AddInvite(ctx, "anna", []byte("i1"), t0, t0.Add(time.Hour))
	s.AddInvite(ctx, "bob", []byte("i2"), t0, t0.Add(time.Hour))
	// Same invite, different GitHub accounts: one wins.
	// Same GitHub account, different invites: one wins.
	type call struct {
		inv string
		gh  int64
	}
	for _, calls := range [][]call{{{"i1", 10}, {"i1", 11}}, {{"i1", 20}, {"i2", 20}}} {
		var wg sync.WaitGroup
		var ok int32
		for _, c := range calls {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := s.SignUp(ctx, []byte(c.inv), c.gh, "x", t0); err == nil {
					atomic.AddInt32(&ok, 1)
				}
			}()
		}
		wg.Wait()
		if ok != 1 {
			t.Fatalf("%v: %d sign-ups won, want 1", calls, ok)
		}
		s.db.Exec("UPDATE players SET github_id = NULL, github_login = NULL")
		s.db.Exec("UPDATE invites SET used_at = NULL")
	}
}

func TestInstallCodeSpentOnce(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p := signedUp(t, s, "anna", 1)
	s.CreateInstallCode(ctx, p.ID, []byte("c"), t0, t0.Add(time.Hour))
	var wg sync.WaitGroup
	var ok int32
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.JoinWithInstallCode(ctx, []byte("c"), []byte{byte(i)}, t0); err == nil {
				atomic.AddInt32(&ok, 1)
			}
		}()
	}
	wg.Wait()
	if ok != 1 {
		t.Fatalf("code spent %d times", ok)
	}
}

func TestDeletePlayerAfterRemovedMachine(t *testing.T) {
	s := openTest(t)
	ctx := context.Background()
	p := signedUp(t, s, "anna", 1)
	s.CreateInstallCode(ctx, p.ID, []byte("c"), t0, t0.Add(time.Hour))
	s.JoinWithInstallCode(ctx, []byte("c"), []byte("t"), t0)
	m, _ := s.MachineByTokenHash(ctx, []byte("t"))
	if err := s.RemoveMachine(ctx, p.ID, m.ID, t0); err != nil {
		t.Fatal(err)
	}
	if err := s.DeletePlayer(ctx, p.ID, t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	var name string
	var pid sql.NullInt64
	if err := s.db.QueryRow("SELECT name, player_id FROM machines WHERE id = ?", m.ID).Scan(&name, &pid); err != nil {
		t.Fatal(err)
	}
	if pid.Valid || name == "anna-1" {
		t.Fatalf("machine still identifies the player: %q %v", name, pid)
	}
	// The same name can be a new hero again.
	q := signedUp(t, s, "anna", 1)
	if rs, _ := s.PlayerReports(ctx, q.ID); len(rs) != 0 {
		t.Fatalf("new hero inherited reports: %d", len(rs))
	}
}
