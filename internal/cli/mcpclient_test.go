package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/assistants"
)

// What the tests of the server for AI assistants share: a client that talks to
// qadg mcp over two pipes, the way an assistant app does. Nothing in it knows how
// the server is built, so a test sees what a model would.

// mcpModern is the version of the protocol a request names in itself, and
// mcpLegacy the newest one agreed on by a handshake.
const (
	mcpModern = "2026-07-28"
	mcpLegacy = "2025-11-25"
)

type mcpClient struct {
	t     testing.TB
	store assistants.Store
	// folder is open to the assistant and outside is a folder beside it that is
	// not.
	folder, outside string

	in     io.WriteCloser
	lines  chan []byte
	log    *lockedBuffer
	ended  chan struct{}
	legacy bool
	count  int
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *lockedBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *lockedBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

// ownHome gives this test a home folder of its own, so that no test reads or
// changes what the person at this computer allows.
func ownHome(t testing.TB, home string) assistants.Store {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	store, err := assistants.Open()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(store.Path(), home) {
		t.Fatalf("the permission of this test would be kept in %s", store.Path())
	}
	return store
}

// startMCP starts a server that allows what is asked, with one folder open.
func startMCP(t testing.TB, read, act bool) *mcpClient {
	t.Helper()
	// Without the links of the system on the way, which macOS has in the path of
	// every temporary folder.
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	c := &mcpClient{
		t: t, folder: filepath.Join(root, "open"), outside: filepath.Join(root, "private"),
		lines: make(chan []byte, 100), log: &lockedBuffer{}, ended: make(chan struct{}),
	}
	for _, dir := range []string{c.folder, c.outside} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	c.store = ownHome(t, filepath.Join(root, "home"))
	c.allow(read, act)
	in, toServer := io.Pipe()
	fromServer, out := io.Pipe()
	c.in = toServer
	go func() {
		defer close(c.ended)
		Run(Environment{Args: []string{commandMCP}, Stdin: in, Stdout: out, Stderr: c.log})
		_ = out.Close()
	}()
	go func() {
		defer close(c.lines)
		r := bufio.NewReader(fromServer)
		for {
			line, err := r.ReadBytes('\n')
			if err != nil {
				return
			}
			c.lines <- line
		}
	}()
	t.Cleanup(c.close)
	return c
}

func (c *mcpClient) allow(read, act bool) {
	c.t.Helper()
	c.open(read, act, c.folder)
}

func (c *mcpClient) open(read, act bool, folders ...string) {
	c.t.Helper()
	if _, err := c.store.Change(func(assistants.Settings, error) (assistants.Settings, error) {
		return assistants.Settings{Read: read, Act: act, Folders: folders}, nil
	}); err != nil {
		c.t.Fatal(err)
	}
}

// close ends the input, which is how an app says goodbye, and waits for the
// server.
func (c *mcpClient) close() {
	_ = c.in.Close()
	for {
		select {
		case <-c.ended:
			return
		case <-c.lines:
		case <-time.After(30 * time.Second):
			c.t.Fatalf("the server did not end after its input closed. Its log:\n%s", c.log)
		}
	}
}

func (c *mcpClient) sendRaw(line string) {
	c.t.Helper()
	if _, err := io.WriteString(c.in, line+"\n"); err != nil {
		c.t.Fatal(err)
	}
}

// next is the next message of the server.
func (c *mcpClient) next() map[string]any {
	c.t.Helper()
	select {
	case line, ok := <-c.lines:
		if !ok {
			c.t.Fatalf("the server closed its end. Its log:\n%s", c.log)
		}
		for _, b := range line {
			if b >= 0x80 || b < 0x20 && b != '\n' {
				c.t.Fatalf("a message holds byte %#x as it is, and it has to be an escape: %.200q", b, line)
			}
		}
		var m map[string]any
		if err := json.Unmarshal(line, &m); err != nil {
			c.t.Fatalf("not JSON: %v: %.200q", err, line)
		}
		return m
	case <-time.After(60 * time.Second):
		c.t.Fatalf("no answer within a minute. The log:\n%s", c.log)
	}
	return nil
}

func modernMeta() map[string]any {
	return map[string]any{
		"io.modelcontextprotocol/protocolVersion":    mcpModern,
		"io.modelcontextprotocol/clientCapabilities": map[string]any{},
	}
}

// send sends a request and gives its number.
func (c *mcpClient) send(method string, params map[string]any) int {
	c.t.Helper()
	c.count++
	sent := map[string]any{}
	for k, v := range params {
		sent[k] = v
	}
	if _, has := sent["_meta"]; !has && !c.legacy {
		sent["_meta"] = modernMeta()
	}
	line, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": c.count, "method": method, "params": sent})
	if err != nil {
		c.t.Fatal(err)
	}
	c.sendRaw(string(line))
	return c.count
}

// ask sends a request and gives its answer: the result, or the error.
func (c *mcpClient) ask(method string, params map[string]any) (result, bad map[string]any) {
	c.t.Helper()
	number, m := c.send(method, params), c.next()
	if id, ok := m["id"].(float64); !ok || int(id) != number {
		c.t.Fatalf("an answer nobody asked for: %.300v", m)
	}
	result, _ = m["result"].(map[string]any)
	bad, _ = m["error"].(map[string]any)
	if bad != nil && strings.HasPrefix(bad["message"].(string), "too many requests") {
		// A test asks faster than a model. It waits, as the answer says to.
		time.Sleep(500 * time.Millisecond)
		return c.ask(method, params)
	}
	return result, bad
}

// answerOf is the text a model reads in a result, and whether it is a refusal.
func answerOf(result map[string]any) (text string, refused bool) {
	refused, _ = result["isError"].(bool)
	return result["content"].([]any)[0].(map[string]any)["text"].(string), refused
}

// call uses a tool and gives the text a model would read, and whether it was
// refused.
func (c *mcpClient) call(tool string, arguments map[string]any) (text string, refused bool) {
	c.t.Helper()
	result, bad := c.ask("tools/call", map[string]any{"name": tool, "arguments": arguments})
	if bad != nil {
		c.t.Fatalf("%s: an error of the protocol instead of an answer: %v. The log:\n%s", tool, bad, c.log)
	}
	return answerOf(result)
}

// must is call for one that has to be done.
func (c *mcpClient) must(tool string, arguments map[string]any) string {
	c.t.Helper()
	text, refused := c.call(tool, arguments)
	if refused {
		c.t.Fatalf("%s %v was refused: %s", tool, arguments, text)
	}
	return text
}

// refusal is call for one that has to be refused.
func (c *mcpClient) refusal(tool string, arguments map[string]any) string {
	c.t.Helper()
	text, refused := c.call(tool, arguments)
	if !refused {
		c.t.Errorf("%s %v was not refused: %.300s", tool, arguments, text)
	}
	return text
}

// planOf is the name of the plan an answer gives.
func planOf(t testing.TB, text string) string {
	t.Helper()
	rest, ok := strings.CutPrefix(text, "This is plan ")
	if !ok {
		t.Fatalf("the answer does not begin with the name of the plan: %.200s", text)
	}
	return rest[:strings.IndexAny(rest, ".,")]
}

const mcpRecipe = `version: "0.1"
seed: "shop"
locale: en-US
entities:
  customer:
    count: 40
    primary_key: [id]
    fields:
      id: { generator: uuid }
      email: { generator: email }
      born: { generator: birth_date }
policy:
  layers: [L2]
  rows: 25%
output:
  dir: somewhere-else
`

// makeSet makes one small dataset with a manifest in the open folder.
func (c *mcpClient) makeSet(folder string) string {
	c.t.Helper()
	plan := planOf(c.t, c.must("plan_dataset", map[string]any{"recipe": mcpRecipe, "folder": folder}))
	return c.must("make_files", map[string]any{"plan": plan})
}

// treeOf is every file and folder under a folder with the content of each, to
// compare before and after.
func treeOf(t testing.TB, root string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		inside, _ := filepath.Rel(root, path)
		b.WriteString(filepath.ToSlash(inside))
		if d.Type().IsRegular() {
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			b.WriteString("=" + string(content))
		}
		b.WriteString("\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// linkFolder makes a link to a folder. Windows gives an ordinary account no
// right to a link and every account one to a junction.
func linkFolder(t testing.TB, link, target string) {
	t.Helper()
	if os.Symlink(target, link) == nil {
		return
	}
	if err := exec.Command("cmd", "/c", "mklink", "/J", link, target).Run(); err != nil {
		t.Fatal(err)
	}
}
