package chatgpt

import (
	"archive/zip"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	a "github.com/rome-crypto/Aion/services/ingestion/internal/application"
	d "github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

const maxExpanded = 128 << 20
const maxRecord = 4 << 20

var shard = regexp.MustCompile(`^conversations-[0-9]+\.json$`)

type emit func(*d.Conversation) error

func Decode(r io.Reader, zipped bool, send func(*d.Conversation) error) error {
	if !zipped {
		return array(r, send)
	}
	f, err := os.CreateTemp("", "aion-*")
	if err != nil {
		return err
	}
	defer f.Close()
	if err = os.Remove(f.Name()); err != nil {
		return err
	}
	size, err := io.Copy(f, io.LimitReader(r, a.MaxUpload+1))
	if err != nil {
		return err
	}
	if size > a.MaxUpload {
		return d.TooLarge
	}
	z, err := zip.NewReader(f, size)
	if err != nil || len(z.File) > 4096 {
		return d.Invalid
	}
	files := []*zip.File{}
	seen := map[string]bool{}
	left := uint64(maxExpanded)
	for _, entry := range z.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, `\:`) || seen[name] || entry.Flags&1 != 0 || entry.Mode()&os.ModeSymlink != 0 {
			return d.Invalid
		}
		seen[name] = true
		if entry.UncompressedSize64 > left {
			return d.TooLarge
		}
		left -= entry.UncompressedSize64
		if name != "conversations.json" && !shard.MatchString(name) {
			continue
		}
		if entry.CompressedSize64 > uint64(size) || !entry.Mode().IsRegular() || entry.UncompressedSize64 > 200*(entry.CompressedSize64+1) {
			return d.Invalid
		}
		files = append(files, entry)
	}
	if len(files) == 0 || len(files) > 1 && seen["conversations.json"] {
		return d.Invalid
	}
	// Verify selected entries (including CRC) before committing any conversation.
	for _, file := range files {
		s, e := file.Open()
		if e != nil {
			return d.Invalid
		}
		n, e := io.Copy(io.Discard, s)
		s.Close()
		if e != nil || uint64(n) != file.UncompressedSize64 {
			return d.Invalid
		}
	}
	for _, file := range files {
		s, e := file.Open()
		if e != nil {
			return d.Invalid
		}
		e = array(s, send)
		s.Close()
		if e != nil {
			return e
		}
	}
	return nil
}

func array(r io.Reader, send emit) error {
	limit := &io.LimitedReader{R: r, N: maxRecord + 1}
	dec := json.NewDecoder(limit)
	t, e := dec.Token()
	if e != nil || t != json.Delim('[') {
		return d.Invalid
	}
	for dec.More() {
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			if limit.N == 0 {
				return d.TooLarge
			}
			return d.Invalid
		}
		if len(raw) > maxRecord {
			return d.TooLarge
		}
		limit.N = maxRecord + 1
		if err := send(normalize(raw)); err != nil {
			return err
		}
	}
	if t, e = dec.Token(); e != nil || t != json.Delim(']') || dec.Decode(&t) != io.EOF {
		return d.Invalid
	}
	return nil
}

func valid(s string) bool { return len(s) > 0 && len(s) <= 256 && !strings.ContainsRune(s, 0) }

func normalize(raw []byte) *d.Conversation {
	var c struct {
		ID, Title string
		Legacy    string `json:"conversation_id"`
		Mapping   map[string]struct {
			Parent  *string
			Message json.RawMessage
		}
	}
	if !utf8.Valid(raw) || json.Unmarshal(raw, &c) != nil || len(c.Mapping) > 10000 {
		return nil
	}
	if c.ID == "" {
		c.ID = c.Legacy
	}
	if !valid(c.ID) || strings.ContainsRune(c.Title, 0) || len(c.Title) > 8192 {
		return nil
	}
	out := d.Conversation{ID: c.ID, Title: c.Title, Raw: raw}
	count := 0
	for key, v := range c.Mapping {
		if !valid(key) || len(v.Message) == 0 {
			return nil
		}
		m := d.Message{Node: key, Parent: v.Parent, Raw: v.Message}
		if string(v.Message) != "null" {
			var msg struct {
				ID      string
				Author  struct{ Role string }
				Content struct{ Parts []json.RawMessage }
				Created *float64 `json:"create_time"`
			}
			if json.Unmarshal(v.Message, &msg) != nil || !valid(msg.Author.Role) {
				return nil
			}
			m.Role = msg.Author.Role
			m.Created = msg.Created
			m.External = msg.ID
			if m.External == "" {
				m.External = key
			}
			if !valid(m.External) {
				return nil
			}
			var parts []string
			for _, p := range msg.Content.Parts {
				var text string
				if len(p) > 0 && p[0] == '"' && json.Unmarshal(p, &text) == nil {
					parts = append(parts, text)
				}
			}
			m.Body = strings.Join(parts, "\n")
			if strings.ContainsRune(m.Body, 0) || len(m.Body) > 128<<10 {
				return nil
			}
			count++
		}
		out.Nodes = append(out.Nodes, m)
	}
	if count == 0 || !out.ValidTree() {
		return nil
	}
	return &out
}
