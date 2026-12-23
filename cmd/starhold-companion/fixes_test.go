package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

// The installers and README print `pair <server> <code>`; the CLI's own
// canonical form is `pair CODE --server <server>`. Both must resolve.
func TestResolvePairArgsBothOrders(t *testing.T) {
	cases := []struct {
		args      []string
		env       string
		code, srv string
	}{
		{[]string{"ABCD", "--server", "https://s.example"}, "", "ABCD", "https://s.example"},
		{[]string{"https://s.example", "ABCD"}, "", "ABCD", "https://s.example"},
		{[]string{"https://s.example", "ABCD", "--server", "https://other"}, "", "ABCD", "https://other"},
		{[]string{"ABCD"}, "https://env.example", "ABCD", "https://env.example"},
		{[]string{"ABCD", "--server", "https://s.example"}, "https://env.example", "ABCD", "https://s.example"},
	}
	for _, c := range cases {
		code, srv := resolvePairArgs(c.args, c.env)
		if code != c.code || srv != c.srv {
			t.Errorf("resolvePairArgs(%v, %q) = (%q, %q), want (%q, %q)", c.args, c.env, code, srv, c.code, c.srv)
		}
	}
}

// The server-vendored installer detects the background-helper capability
// by grepping --help output for "serve"; the usage text must name it.
func TestUsageMentionsServe(t *testing.T) {
	var buf bytes.Buffer
	usage(&buf)
	if !strings.Contains(buf.String(), "serve") {
		t.Fatalf("usage text must mention serve:\n%s", buf.String())
	}
}

// Progress posts must carry the server's P2-17 ordering stamp, and the
// sequence must increase across posts.
func TestPlaybackBodyCarriesOrderingStamp(t *testing.T) {
	var a, b struct {
		ItemID    string  `json:"item_id"`
		Position  float64 `json:"position_seconds"`
		State     string  `json:"state"`
		ClientTS  *int64  `json:"client_ts"`
		ClientSeq *int64  `json:"client_seq"`
	}
	if err := json.Unmarshal(playbackBody("it1", 42.5, "playing"), &a); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(playbackBody("it1", 43, "playing"), &b); err != nil {
		t.Fatal(err)
	}
	if a.ClientTS == nil || a.ClientSeq == nil {
		t.Fatal("playback body is missing client_ts/client_seq")
	}
	if *a.ClientTS <= 0 {
		t.Fatalf("client_ts = %d, want epoch milliseconds", *a.ClientTS)
	}
	if *b.ClientSeq <= *a.ClientSeq {
		t.Fatalf("client_seq must increase: %d then %d", *a.ClientSeq, *b.ClientSeq)
	}
	if a.ItemID != "it1" || a.Position != 42.5 || a.State != "playing" {
		t.Fatalf("body fields wrong: %+v", a)
	}
}

// The web UI's Unpair goes over whichever transport is live; the
// native-messaging handler must clear the pairing just like /unpair.
func TestHandleUnpairClearsPairing(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if err := saveConfig(config{Server: "https://s.example", Token: "tok", Device: "d1", Name: "n"}); err != nil {
		t.Fatal(err)
	}
	r := handle(request{Type: "unpair"})
	if !r.OK {
		t.Fatalf("unpair failed: %s", r.Error)
	}
	c := loadConfig()
	if c.Token != "" || c.Device != "" {
		t.Fatalf("pairing not cleared: %+v", c)
	}
	if c.Server != "https://s.example" {
		t.Fatalf("server should survive unpair, got %q", c.Server)
	}
}
