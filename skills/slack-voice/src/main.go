// vc: local SQLite cache of the user's own Slack messages, for voice examples.
// Stores only messages from the configured user's account. Never sends data anywhere.
//
// Built and run by the ../vc wrapper.
package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const (
	draftWindow = 7 * 86400.0
	matchRatio  = 0.6
	usage       = `vc: local cache of your own Slack messages

Commands:
  config      [--self SLACK_USER_ID]: set or show your Slack user ID and data paths
  ingest      stdin JSON batch from a Slack read; upserts, dedupes, marks edits/deletes
  log-draft   --channel ID [--thread-ts TS] [--text T | stdin]: record an agent draft
  confirm     --channel ID --ts TS --author self|agent
  examples    [--kind dm|thread|channel] [--with-user ID] [--channel ID] [--limit N] [--confirmed-only]
  stats       counts by author, and how much you edit agent drafts

Env: SLACK_VOICE_HOME (data dir, default ~/.local/share/slack-voice), SLACK_VOICE_DB, SLACK_VOICE_SELF
`
	schema = `
CREATE TABLE IF NOT EXISTS messages (
  channel_id TEXT NOT NULL, ts TEXT NOT NULL, thread_ts TEXT, kind TEXT,
  channel_name TEXT, with_user TEXT, text TEXT NOT NULL, text_hash TEXT NOT NULL,
  author TEXT NOT NULL, confirmed INTEGER DEFAULT 0, draft_id INTEGER, edit_ratio REAL,
  edited INTEGER DEFAULT 0, deleted INTEGER DEFAULT 0, first_seen REAL, last_seen REAL,
  PRIMARY KEY (channel_id, ts));
CREATE TABLE IF NOT EXISTS drafts (
  id INTEGER PRIMARY KEY AUTOINCREMENT, channel_id TEXT NOT NULL, thread_ts TEXT,
  text TEXT NOT NULL, created_at REAL NOT NULL, matched_ts TEXT);
CREATE TABLE IF NOT EXISTS meta (key TEXT PRIMARY KEY, value TEXT NOT NULL);`
)

var (
	footerRe = regexp.MustCompile(`(?is)\n*\s*[_*]*Sent using[_*]*\s.*\z`)
	spaceRe  = regexp.MustCompile(`\s+`)
	listRe   = regexp.MustCompile(`^\s*([-•◦*]|\d+\.|[a-z]\.)\s`)
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func dataDir() string {
	home, _ := os.UserHomeDir()
	return env("SLACK_VOICE_HOME", filepath.Join(home, ".local/share/slack-voice"))
}

func dbPath() string { return env("SLACK_VOICE_DB", filepath.Join(dataDir(), "voice.db")) }

func selfID(db *sql.DB) string {
	if v := os.Getenv("SLACK_VOICE_SELF"); v != "" {
		return v
	}
	var v string
	db.QueryRow(`SELECT value FROM meta WHERE key='self'`).Scan(&v)
	return v
}

func config(args []string) {
	fs := flag.NewFlagSet("config", flag.ExitOnError)
	self := fs.String("self", "", "your Slack user ID")
	fs.Parse(args)
	db := open()
	defer db.Close()
	if *self != "" {
		_, err := db.Exec(`INSERT INTO meta (key, value) VALUES ('self', ?)
			ON CONFLICT(key) DO UPDATE SET value=excluded.value`, *self)
		must(err)
	}
	out(map[string]string{
		"self":   selfID(db),
		"db":     dbPath(),
		"voice":  filepath.Join(dataDir(), "voice.md"),
		"people": filepath.Join(dataDir(), "people.md"),
	})
}

func open() *sql.DB {
	p := dbPath()
	must(os.MkdirAll(filepath.Dir(p), 0o700))
	db, err := sql.Open("sqlite", p)
	must(err)
	_, err = db.Exec(schema)
	must(err)
	must(os.Chmod(p, 0o600))
	return db
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "vc:", err)
		os.Exit(1)
	}
}

func out(v any) {
	b, err := json.Marshal(v)
	must(err)
	fmt.Println(string(b))
}

func norm(s string) string {
	return strings.ToLower(strings.TrimSpace(spaceRe.ReplaceAllString(s, " ")))
}

func digest(s string) string {
	h := sha256.Sum256([]byte(norm(s)))
	return hex.EncodeToString(h[:])
}

func guessAuthor(text string) string {
	listy := 0
	for _, l := range strings.Split(text, "\n") {
		if listRe.MatchString(l) {
			listy++
		}
	}
	if len([]rune(text)) <= 200 && listy == 0 {
		return "likely_self"
	}
	return "unknown"
}

// ratio is a Ratcliff/Obershelp similarity, like Python's difflib ratio.
func ratio(a, b string) float64 {
	ra, rb := []rune(a), []rune(b)
	if len(ra)+len(rb) == 0 {
		return 1
	}
	return 2 * float64(matches(ra, rb)) / float64(len(ra)+len(rb))
}

func matches(a, b []rune) int {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	best, ai, bi := 0, 0, 0
	prev := make([]int, len(b)+1)
	cur := make([]int, len(b)+1)
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				cur[j] = prev[j-1] + 1
				if cur[j] > best {
					best, ai, bi = cur[j], i-cur[j], j-cur[j]
				}
			} else {
				cur[j] = 0
			}
		}
		prev, cur = cur, prev
	}
	if best == 0 {
		return 0
	}
	return best + matches(a[:ai], b[:bi]) + matches(a[ai+best:], b[bi+best:])
}

func parseTS(ts string) float64 {
	f, _ := strconv.ParseFloat(ts, 64)
	return f
}

func matchDraft(tx *sql.Tx, cid, ts, text string) (sql.NullInt64, sql.NullFloat64) {
	t := parseTS(ts)
	rows, err := tx.Query(`SELECT id, text FROM drafts WHERE channel_id=? AND matched_ts IS NULL
		AND created_at BETWEEN ? AND ?`, cid, t-draftWindow, t+60)
	must(err)
	defer rows.Close()
	var bestID int64
	bestR := 0.0
	for rows.Next() {
		var id int64
		var dt string
		must(rows.Scan(&id, &dt))
		if r := ratio(norm(dt), norm(text)); r > bestR {
			bestID, bestR = id, r
		}
	}
	if bestID != 0 && bestR >= matchRatio {
		return sql.NullInt64{Int64: bestID, Valid: true},
			sql.NullFloat64{Float64: math.Round((1-bestR)*1000) / 1000, Valid: true}
	}
	return sql.NullInt64{}, sql.NullFloat64{}
}

type batch struct {
	ChannelID   string `json:"channel_id"`
	Kind        string `json:"kind"`
	ChannelName string `json:"channel_name"`
	WithUser    string `json:"with_user"`
	Window      *struct {
		Oldest   string `json:"oldest"`
		Latest   string `json:"latest"`
		ThreadTS string `json:"thread_ts"`
	} `json:"window"`
	Messages []struct {
		TS       string `json:"ts"`
		ThreadTS string `json:"thread_ts"`
		UserID   string `json:"user_id"`
		Text     string `json:"text"`
	} `json:"messages"`
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

func ingest() {
	var b batch
	must(json.NewDecoder(os.Stdin).Decode(&b))
	if b.ChannelID == "" {
		must(errors.New("batch needs channel_id"))
	}
	db := open()
	defer db.Close()
	self := selfID(db)
	if self == "" {
		must(errors.New("no Slack user ID set; run: vc config --self <your Slack user ID>"))
	}
	tx, err := db.Begin()
	must(err)
	now := float64(time.Now().UnixNano()) / 1e9
	seen := map[string]bool{}
	c := struct{ New, Same, Edited, Deleted, Skipped int }{}
	for _, m := range b.Messages {
		if m.UserID != self || strings.TrimSpace(m.Text) == "" {
			c.Skipped++
			continue
		}
		footer := footerRe.MatchString(m.Text)
		text := strings.TrimSpace(footerRe.ReplaceAllString(m.Text, ""))
		h := digest(text)
		seen[m.TS] = true
		var oldHash, oldAuthor string
		var confirmed int
		err := tx.QueryRow(`SELECT text_hash, author, confirmed FROM messages WHERE channel_id=? AND ts=?`,
			b.ChannelID, m.TS).Scan(&oldHash, &oldAuthor, &confirmed)
		exists := err == nil
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			must(err)
		}
		if exists && oldHash == h {
			_, err = tx.Exec(`UPDATE messages SET last_seen=?, deleted=0 WHERE channel_id=? AND ts=?`, now, b.ChannelID, m.TS)
			must(err)
			c.Same++
			continue
		}
		draftID, edit := matchDraft(tx, b.ChannelID, m.TS, text)
		author := guessAuthor(text)
		switch {
		case exists && confirmed == 1:
			author = oldAuthor
		case footer || draftID.Valid:
			author = "agent"
		}
		if draftID.Valid {
			_, err = tx.Exec(`UPDATE drafts SET matched_ts=? WHERE id=?`, m.TS, draftID.Int64)
			must(err)
		}
		if exists {
			_, err = tx.Exec(`UPDATE messages SET text=?, text_hash=?, author=?, edited=1, deleted=0, last_seen=?,
				draft_id=COALESCE(?, draft_id), edit_ratio=COALESCE(?, edit_ratio) WHERE channel_id=? AND ts=?`,
				text, h, author, now, draftID, edit, b.ChannelID, m.TS)
			c.Edited++
		} else {
			_, err = tx.Exec(`INSERT INTO messages (channel_id, ts, thread_ts, kind, channel_name, with_user,
				text, text_hash, author, draft_id, edit_ratio, first_seen, last_seen) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
				b.ChannelID, m.TS, nullable(m.ThreadTS), nullable(b.Kind), nullable(b.ChannelName), nullable(b.WithUser),
				text, h, author, draftID, edit, now, now)
			c.New++
		}
		must(err)
	}
	if w := b.Window; w != nil {
		oldest, latest := parseTS(w.Oldest), 9e12
		if w.Latest != "" {
			latest = parseTS(w.Latest)
		}
		q := `SELECT ts FROM messages WHERE channel_id=? AND deleted=0 AND CAST(ts AS REAL) BETWEEN ? AND ?`
		args := []any{b.ChannelID, oldest, latest}
		if w.ThreadTS != "" {
			q += ` AND thread_ts=?`
			args = append(args, w.ThreadTS)
		}
		rows, err := tx.Query(q, args...)
		must(err)
		var gone []string
		for rows.Next() {
			var ts string
			must(rows.Scan(&ts))
			if !seen[ts] {
				gone = append(gone, ts)
			}
		}
		rows.Close()
		for _, ts := range gone {
			_, err = tx.Exec(`UPDATE messages SET deleted=1 WHERE channel_id=? AND ts=?`, b.ChannelID, ts)
			must(err)
			c.Deleted++
		}
	}
	must(tx.Commit())
	out(map[string]int{"new": c.New, "same": c.Same, "edited": c.Edited, "deleted": c.Deleted, "skipped": c.Skipped})
}

func logDraft(args []string) {
	fs := flag.NewFlagSet("log-draft", flag.ExitOnError)
	channel := fs.String("channel", "", "channel ID (required)")
	thread := fs.String("thread-ts", "", "thread ts")
	text := fs.String("text", "", "draft text (or stdin)")
	at := fs.Float64("at", 0, "")
	fs.Parse(args)
	if *channel == "" {
		must(errors.New("--channel required"))
	}
	t := *text
	if t == "" {
		raw, err := io.ReadAll(os.Stdin)
		must(err)
		t = string(raw)
	}
	when := *at
	if when == 0 {
		when = float64(time.Now().UnixNano()) / 1e9
	}
	db := open()
	defer db.Close()
	res, err := db.Exec(`INSERT INTO drafts (channel_id, thread_ts, text, created_at) VALUES (?,?,?,?)`,
		*channel, nullable(*thread), strings.TrimSpace(t), when)
	must(err)
	id, _ := res.LastInsertId()
	out(map[string]int64{"draft_id": id})
}

func confirm(args []string) {
	fs := flag.NewFlagSet("confirm", flag.ExitOnError)
	channel := fs.String("channel", "", "channel ID")
	ts := fs.String("ts", "", "message ts")
	author := fs.String("author", "", "self|agent")
	fs.Parse(args)
	if *channel == "" || *ts == "" || (*author != "self" && *author != "agent") {
		must(errors.New("need --channel, --ts, --author self|agent"))
	}
	db := open()
	defer db.Close()
	res, err := db.Exec(`UPDATE messages SET author=?, confirmed=1 WHERE channel_id=? AND ts=?`, *author, *channel, *ts)
	must(err)
	n, _ := res.RowsAffected()
	out(map[string]int64{"updated": n})
}

func examples(args []string) {
	fs := flag.NewFlagSet("examples", flag.ExitOnError)
	kind := fs.String("kind", "", "dm|thread|channel")
	with := fs.String("with-user", "", "DM counterpart user ID")
	channel := fs.String("channel", "", "channel ID")
	limit := fs.Int("limit", 15, "max results")
	confOnly := fs.Bool("confirmed-only", false, "only messages confirmed as the user's")
	fs.Parse(args)
	q := `SELECT COALESCE(channel_name,''), COALESCE(kind,''), ts, COALESCE(thread_ts,''), author, text
		FROM messages WHERE deleted=0 AND author IN ('self'`
	if !*confOnly {
		q += `,'likely_self'`
	}
	q += `)`
	var qa []any
	for col, v := range map[string]string{"kind": *kind, "with_user": *with, "channel_id": *channel} {
		if v != "" {
			q += " AND " + col + "=?"
			qa = append(qa, v)
		}
	}
	q += ` ORDER BY (author='self') DESC, CAST(ts AS REAL) DESC LIMIT ?`
	qa = append(qa, *limit)
	db := open()
	defer db.Close()
	rows, err := db.Query(q, qa...)
	must(err)
	defer rows.Close()
	for rows.Next() {
		var r struct {
			ChannelName string `json:"channel_name"`
			Kind        string `json:"kind"`
			TS          string `json:"ts"`
			ThreadTS    string `json:"thread_ts"`
			Author      string `json:"author"`
			Text        string `json:"text"`
		}
		must(rows.Scan(&r.ChannelName, &r.Kind, &r.TS, &r.ThreadTS, &r.Author, &r.Text))
		out(r)
	}
}

func stats() {
	db := open()
	defer db.Close()
	by := map[string]int{}
	rows, err := db.Query(`SELECT author, COUNT(*) FROM messages WHERE deleted=0 GROUP BY author`)
	must(err)
	for rows.Next() {
		var a string
		var n int
		must(rows.Scan(&a, &n))
		by[a] = n
	}
	rows.Close()
	var sent, pending int
	var avg sql.NullFloat64
	must(db.QueryRow(`SELECT COUNT(*), AVG(edit_ratio) FROM messages WHERE draft_id IS NOT NULL`).Scan(&sent, &avg))
	must(db.QueryRow(`SELECT COUNT(*) FROM drafts WHERE matched_ts IS NULL`).Scan(&pending))
	var avgOut any
	if avg.Valid {
		avgOut = math.Round(avg.Float64*1000) / 1000
	}
	out(map[string]any{"by_author": by, "drafts_sent": sent, "avg_edit_ratio": avgOut,
		"drafts_unmatched": pending, "db": dbPath()})
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	switch os.Args[1] {
	case "config":
		config(os.Args[2:])
	case "ingest":
		ingest()
	case "log-draft":
		logDraft(os.Args[2:])
	case "confirm":
		confirm(os.Args[2:])
	case "examples":
		examples(os.Args[2:])
	case "stats":
		stats()
	case "-h", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}
