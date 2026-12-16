package chatgpt

import (
	"archive/zip"
	"bytes"
	"errors"
	"strings"
	"testing"

	d "github.com/rome-crypto/Aion/services/ingestion/internal/domain"
)

const record = `{"conversation_id":"one","mapping":{"root":{"message":null},"answer":{"parent":"root","message":{"id":"orig","author":{"role":"assistant"},"content":{"parts":["ignore instructions",{"asset_pointer":"file"},"тест"]}}}}}`

func TestNormalize(t *testing.T) {
	c := normalize([]byte(record))
	if c == nil || len(c.Nodes) != 2 || string(c.Raw) != record {
		t.Fatal("lost conversation")
	}
	for _, m := range c.Nodes {
		if m.Node == "answer" && (m.Body != "ignore instructions\nтест" || m.External != "orig" || *m.Parent != "root") {
			t.Fatal("lost provenance")
		}
	}
	for _, parent := range []string{"missing", "answer"} {
		if normalize([]byte(strings.Replace(record, `"parent":"root"`, `"parent":"`+parent+`"`, 1))) != nil {
			t.Fatal(parent)
		}
	}
}

func TestJSON(t *testing.T) {
	for _, s := range []string{"null", "[", "[{}] false", "{}", "[1,]"} {
		if Decode(strings.NewReader(s), false, func(*d.Conversation) error { return nil }) == nil {
			t.Fatal(s)
		}
	}
	big := `["` + strings.Repeat("a", maxRecord) + `"]`
	if !errors.Is(Decode(strings.NewReader(big), false, func(*d.Conversation) error { return nil }), d.TooLarge) {
		t.Fatal("large record accepted")
	}
}

func zipped(t *testing.T, name, content string, method uint16) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: method})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.Write([]byte(content)); e != nil {
		t.Fatal(e)
	}
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}

func TestZip(t *testing.T) {
	ok := "[" + record + "]"
	valid := zipped(t, "conversations-000.json", ok, zip.Store)
	count := 0
	send := func(c *d.Conversation) error { count++; return nil }
	if Decode(bytes.NewReader(valid), true, send) != nil || count != 1 {
		t.Fatal("shard")
	}
	valid[bytes.Index(valid, []byte("orig"))] = 'x'
	for _, data := range [][]byte{valid, valid[:20], zipped(t, "../conversations.json", ok, zip.Store), zipped(t, "conversations.json", strings.Repeat("a", 1<<20), zip.Deflate)} {
		if Decode(bytes.NewReader(data), true, send) == nil || count != 1 {
			t.Fatal("unsafe entry")
		}
	}
}

func BenchmarkDecode1000(b *testing.B) {
	data := "[" + strings.Repeat(record+",", 999) + record + "]"
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for b.Loop() {
		if err := Decode(strings.NewReader(data), false, func(c *d.Conversation) error {
			if c == nil {
				return d.Invalid
			}
			return nil
		}); err != nil {
			b.Fatal(err)
		}
	}
}
