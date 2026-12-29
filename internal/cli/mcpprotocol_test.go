package cli

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/assistants"
)

const mcpMeta = `"_meta":{"io.modelcontextprotocol/protocolVersion":"` + mcpModern + `","io.modelcontextprotocol/clientCapabilities":{}}`

// TestTheServerSpeaksBothErasOfTheProtocol walks the two ways an app opens a
// conversation: naming the version in every request, or agreeing on one first.
func TestTheServerSpeaksBothErasOfTheProtocol(t *testing.T) {
	c := startMCP(t, true, false)
	found, bad := c.ask("server/discover", nil)
	if bad != nil || !slices.Contains(found["supportedVersions"].([]any), any(mcpModern)) {
		t.Fatalf("server/discover: %v %v", found, bad)
	}
	if found["resultType"] != "complete" || found["_meta"] == nil {
		t.Errorf("an answer of %s carries a result type and the name of the server: %v", mcpModern, found)
	}
	c.must("get_status", nil)
	if _, bad := c.ask("tools/list", map[string]any{"_meta": map[string]any{
		"io.modelcontextprotocol/protocolVersion": "2099-01-01", "io.modelcontextprotocol/clientCapabilities": map[string]any{}}}); bad == nil {
		t.Error("a version this server does not know was served")
	}

	c.legacy = true
	if _, bad := c.ask("tools/list", nil); bad == nil || !strings.Contains(bad["message"].(string), "initialize") {
		t.Errorf("a request before the handshake has to be told of it: %v", bad)
	}
	for asked, want := range map[string]string{"2025-06-18": "2025-06-18", mcpLegacy: mcpLegacy, "2024-11-05": mcpLegacy, "2099-01-01": mcpLegacy} {
		agreed, bad := c.ask("initialize", map[string]any{"protocolVersion": asked, "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test"}})
		if bad != nil || agreed["protocolVersion"] != want {
			t.Errorf("initialize with %s: %v %v, want %s", asked, agreed["protocolVersion"], bad, want)
		}
	}
	c.sendRaw(`{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	c.must("get_status", nil)
	if _, bad := c.ask("ping", nil); bad != nil {
		t.Error(bad)
	}
}

// TestABrokenMessageIsAnsweredAndTheServerGoesOn sends what a broken or a hostile
// client would. Each line gets an answer that says what is wrong, and the next
// one is served as if nothing had happened.
func TestABrokenMessageIsAnsweredAndTheServerGoesOn(t *testing.T) {
	c := startMCP(t, true, false)
	for what, line := range map[string]string{
		"not JSON":              `{"jsonrpc":`,
		"a list of requests":    `[{"jsonrpc":"2.0","id":1,"method":"ping"}]`,
		"a bare number":         `7`,
		"no method":             `{"jsonrpc":"2.0","id":1}`,
		"another version":       `{"jsonrpc":"1.0","id":1,"method":"ping"}`,
		"a version as a number": `{"jsonrpc":2.0,"id":1,"method":"ping"}`,
		"a key twice":           `{"jsonrpc":"2.0","id":1,"id":2,"method":"ping"}`,
		"an id that is a list":  `{"jsonrpc":"2.0","id":[1],"method":"ping"}`,
		"params as a list":      `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":[1]}`,
		"no such method":        `{"jsonrpc":"2.0","id":1,"method":"files/delete","params":{` + mcpMeta + `}}`,
		"no such tool":          `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"run_shell",` + mcpMeta + `}}`,
		"no such prompt":        `{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":{"name":"x",` + mcpMeta + `}}`,
		"text that is not text": "{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"\xff\xfe\"}",
		"nested without end":    `{"jsonrpc":"2.0","id":1,"method":"ping","params":` + strings.Repeat(`{"a":`, 5000) + "1" + strings.Repeat("}", 5000) + "}",
		"longer than any call":  `{"jsonrpc":"2.0","id":1,"method":"` + strings.Repeat("a", 5<<20) + `"}`,
	} {
		c.sendRaw(line)
		m := c.next()
		if bad, _ := m["error"].(map[string]any); bad == nil || bad["message"] == "" {
			t.Errorf("%s: answered with %.200v and not with what is wrong", what, m)
		}
		if _, bad := c.ask("ping", nil); bad != nil {
			t.Fatalf("%s: the next request was not served: %v", what, bad)
		}
	}
	// The canary for the version: the same text spelled with an escape is the
	// same text, so this one is served.
	c.sendRaw(`{"jsonrpc":"2` + "\\" + `u002e0","id":"escaped","method":"ping","params":{` + mcpMeta + `}}`)
	if m := c.next(); m["id"] != "escaped" || m["error"] != nil {
		t.Errorf("a version written with an escape: %v", m)
	}
}

// TestAPromptIsFilledInOrRefused fills the blanks of a prompt. A path or an
// address cut in the middle would lead somewhere else, so one too long is
// refused.
func TestAPromptIsFilledInOrRefused(t *testing.T) {
	c := startMCP(t, true, false)
	ask := func(blanks map[string]any) (string, string) {
		result, bad := c.ask("prompts/get", map[string]any{"name": "test_an_api", "arguments": blanks})
		text, _ := json.Marshal(result)
		message, _ := bad["message"].(string)
		return string(text), message
	}
	address := "http://127.0.0.1/"
	address += strings.Repeat("a", 1000-len(address))
	if text, bad := ask(map[string]any{"description": "{address}", "address": address}); bad != "" ||
		!strings.Contains(text, address) || !strings.Contains(text, "described in {address}") || strings.Contains(text, "I send requests with") {
		t.Errorf("a prompt with two blanks filled in: %s %.600s", bad, text)
	}
	for says, blanks := range map[string]map[string]any{
		"at most 1000":      {"description": "a", "address": address + "a"},
		"needs description": {"address": "http://127.0.0.1/"},
		"no blank called":   {"description": "a", "colour": "red"},
	} {
		if _, bad := ask(blanks); !strings.Contains(bad, says) {
			t.Errorf("%.60v: refused with %q and has to say %q", blanks, bad, says)
		}
	}
}

// TestAnAppThatStopsReadingDoesNotHoldTheServer gives the server an output nobody
// reads. It has to go on hearing what the app sends - the end of the
// connection above all - and has to end by itself once too many answers wait.
func TestAnAppThatStopsReadingDoesNotHoldTheServer(t *testing.T) {
	ownHome(t, t.TempDir())
	serve := func(send func(in io.WriteCloser) error) (log string, took time.Duration) {
		in, toServer := io.Pipe()
		fromServer, out := io.Pipe()
		defer func() { _ = fromServer.Close() }()
		var said lockedBuffer
		ended := make(chan struct{})
		began := time.Now()
		go func() {
			defer close(ended)
			Run(Environment{Args: []string{commandMCP}, Stdin: in, Stdout: out, Stderr: &said})
			_ = in.Close()
		}()
		// An error is the server closing its end, which one of the two waits for.
		_ = send(toServer)
		select {
		case <-ended:
		case <-time.After(30 * time.Second):
			t.Fatalf("the server is still there. Its log:\n%s", said.String())
		}
		return said.String(), time.Since(began)
	}
	line := []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}` + "\n")
	log, took := serve(func(in io.WriteCloser) error {
		for range 20 {
			if _, err := in.Write(line); err != nil {
				return err
			}
		}
		return in.Close()
	})
	if !strings.Contains(log, "connection closed") || took > 10*time.Second {
		t.Errorf("after the input closed the server took %v:\n%s", took, log)
	}
	log, _ = serve(func(in io.WriteCloser) error {
		for {
			if _, err := in.Write(line); err != nil {
				return err
			}
			time.Sleep(time.Millisecond)
		}
	})
	if !strings.Contains(log, "stopped reading the answers") {
		t.Errorf("the log does not say why the connection ended:\n%s", log)
	}
}

// TestTheServerGivesBackWhatItTook starts and ends a few servers and counts what
// is still running. Fewer than one a server may stay: the runtime and the test
// itself start one now and then.
func TestTheServerGivesBackWhatItTook(t *testing.T) {
	const servers = 10
	settled := func() int {
		last, same := runtime.NumGoroutine(), 0
		for deadline := time.Now().Add(10 * time.Second); same < 5 && time.Now().Before(deadline); {
			time.Sleep(20 * time.Millisecond)
			if now := runtime.NumGoroutine(); now == last {
				same++
			} else {
				last, same = now, 0
			}
		}
		return last
	}
	stays := func(before int, within time.Duration) int {
		deadline := time.Now().Add(within)
		for runtime.NumGoroutine() >= before+servers && time.Now().Before(deadline) {
			time.Sleep(50 * time.Millisecond)
		}
		return runtime.NumGoroutine() - before
	}
	before := settled()
	for range servers {
		c := startMCP(t, true, true)
		c.makeSet("set")
		c.close()
	}
	if left := stays(before, 10*time.Second); left >= servers {
		t.Errorf("%d goroutines are left after %d servers ended", left, servers)
	}
	// The canary: one left behind by each server is seen.
	before = settled()
	held := make(chan struct{})
	defer close(held)
	for range servers {
		go func() { <-held }()
	}
	if left := stays(before, 100*time.Millisecond); left < servers {
		t.Errorf("%d goroutines were left on purpose and %d are seen", servers, left)
	}
}

// FuzzAssistantMessage sends one line of anything and then asks a plain
// question. Whatever the line was, the server answers the question, and every
// line it writes is a message of the protocol in plain ASCII.
//
// Reading is allowed and making files is not, so nothing a search comes up with
// is written to the disk.
func FuzzAssistantMessage(f *testing.F) {
	call := func(name, arguments string) string {
		return `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + name + `","arguments":` + arguments + `,` + mcpMeta + `}}`
	}
	recipe, _ := json.Marshal(mcpRecipe)
	openapi, _ := json.Marshal(mcpOpenAPI)
	for _, line := range []string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"a","version":"1"}}}`,
		`{"jsonrpc":"2.0","id":"x","method":"tools/list","params":{` + mcpMeta + `}}`,
		`{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":1}}`,
		`{"jsonrpc":"2.0","id":1,"method":"prompts/get","params":{"name":"test_a_form","arguments":{"fields":"name"},` + mcpMeta + `}}`,
		call("plan_dataset", `{"recipe":`+string(recipe)+`,"folder":"set","rows_shown":3}`),
		call("plan_damage", `{"file":"records.csv","folder":"out","layers":["L2","UNI"],"rows":10,"types":{"id":"integer"},"exclude_fields":["born"]}`),
		call("draft_recipe", `{"openapi":`+string(openapi)+`,"operation":"add"}`),
		call("read_manifest", `{"path":"../x.json","page":3}`),
		call("verify_results", `{"manifest":"records.csv","response":"records.csv","accept":"2xx"}`),
		call("quick_values", `{"kind":"card","settings":{"brand":"visa"},"count":3.0,"seed":1e2}`),
		call("check_values", `{"values":["44051401359",5260250274,true],"kind":"pesel"}`),
		call("describe", `{"name":"L3.checksum.off_by_one"}`),
		call("save_recipe", `{"plan":"p1","path":"a.yaml"}`),
		"{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"\xff\"}", "[]", "\x00", "{", `{"id":null}`,
	} {
		f.Add(line)
	}
	root := f.TempDir()
	store := ownHome(f, filepath.Join(root, "home"))
	folder := filepath.Join(root, "open")
	writeFileFor(f, filepath.Join(folder, "records.csv"), "id,born\n1,2001-02-03\n2,2001-02-04\n")
	if _, err := store.Change(func(assistants.Settings, error) (assistants.Settings, error) {
		return assistants.Settings{Read: true, Folders: []string{folder}}, nil
	}); err != nil {
		f.Fatal(err)
	}
	before := treeOf(f, folder)
	f.Fuzz(func(t *testing.T, line string) {
		line = strings.ReplaceAll(line, "\n", " ")
		// A wide hash is slow on purpose, and a search would find the widest.
		if strings.Contains(line, "the question") || strings.Contains(line, "bcrypt") || len(line) > 1<<20 {
			t.Skip()
		}
		const question = `{"jsonrpc":"2.0","id":"the question","method":"ping","params":{` + mcpMeta + `}}`
		var out, log lockedBuffer
		Run(Environment{Args: []string{commandMCP}, Stdin: strings.NewReader(line + "\n" + question + "\n"), Stdout: &out, Stderr: &log})
		if !answersTheQuestion(t, out.String()) {
			t.Fatalf("after %q the question got no answer. The log:\n%s", line, log.String())
		}
		if strings.Contains(log.String(), "failed: ") {
			t.Fatalf("after %q something in the server broke:\n%s", line, log.String())
		}
		if treeOf(t, folder) != before {
			t.Fatalf("after %q the folder changed although nothing may be written", line)
		}
	})
}

// answersTheQuestion reads everything the server wrote, each line of which has to
// be a message in plain ASCII, and says whether the question was answered.
func answersTheQuestion(t *testing.T, written string) (answered bool) {
	t.Helper()
	for said := range strings.Lines(written) {
		var m map[string]any
		if err := json.Unmarshal([]byte(said), &m); err != nil || m["jsonrpc"] != "2.0" {
			t.Fatalf("not a message: %q", said)
		}
		if strings.ContainsFunc(said, func(r rune) bool { return r > '~' || r < ' ' && r != '\n' }) {
			t.Fatalf("a character that has to be an escape: %q", said)
		}
		answered = answered || m["id"] == "the question" && m["result"] != nil
	}
	return answered
}

func writeFileFor(t testing.TB, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
