//go:build linux && !android

package chooser

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"
)

// A plus in the name of a file stays a plus, an escaped one becomes one, and
// an address that is not a file on this computer is no path. The library the
// toolkit carries turned the first plus into a space.
func TestAFileAddressIsReadAsAPath(t *testing.T) {
	cases := []struct {
		address string
		path    string
		onDisk  bool
	}{
		{"file:///home/ann/a+b.csv", "/home/ann/a+b.csv", true},
		{"file:///home/ann/a%2Bb%20c.csv", "/home/ann/a+b c.csv", true},
		{"file:///home/ann/%C5%BC%C3%B3%C5%82w.csv", "/home/ann/żółw.csv", true},
		{"file://localhost/tmp/x.csv", "/tmp/x.csv", true},
		{"file://server/share/x.csv", "", false},
		{"sftp://server/home/ann/x.csv", "", false},
		{"file:x.csv", "", false},
	}
	for _, c := range cases {
		path, onDisk := pathOf(c.address)
		if path != c.path || onDisk != c.onDisk {
			t.Errorf("pathOf(%q) = %q, %v, expected %q, %v", c.address, path, onDisk, c.path, c.onDisk)
		}
	}
}

// No window is named as nothing, which is how the portal hears there is none,
// rather than as a window numbered zero.
func TestAWindowIsNamedToThePortalOnlyWhenThereIsOne(t *testing.T) {
	if got := x11Parent(0); got != "" {
		t.Errorf("no window was named %q", got)
	}
	if got := x11Parent(42); got != "x11:2a" {
		t.Errorf("window 42 was named %q", got)
	}
}

// Each kind is offered in both cases and every file comes last. No kinds asked
// for offers none, which the portal shows as every file.
func TestTheKindsOfFileAreOfferedInBothCasesThenEveryFile(t *testing.T) {
	kinds := filtersOf([]Sort{{Name: "Recipes", Patterns: []string{"*.yaml", "*.yml"}}}, "All files")
	expected := []filter{
		{Name: "Recipes", Rules: []rule{{Pattern: "*.yaml"}, {Pattern: "*.YAML"}, {Pattern: "*.yml"}, {Pattern: "*.YML"}}},
		{Name: "All files", Rules: []rule{{Pattern: "*"}}},
	}
	if len(kinds) != len(expected) {
		t.Fatalf("offered %d kinds, expected %d: %+v", len(kinds), len(expected), kinds)
	}
	for at := range expected {
		if kinds[at].Name != expected[at].Name || len(kinds[at].Rules) != len(expected[at].Rules) {
			t.Fatalf("kind %d is %+v, expected %+v", at, kinds[at], expected[at])
		}
		for one := range expected[at].Rules {
			if kinds[at].Rules[one] != expected[at].Rules[one] {
				t.Errorf("kind %d rule %d is %+v, expected %+v", at, one, kinds[at].Rules[one], expected[at].Rules[one])
			}
		}
	}
	if filtersOf(nil, "All files") != nil {
		t.Errorf("no kinds asked for offered some")
	}
}

// A folder asks for folders with no kinds, a file to write offers its name,
// and a folder to start in that is not there is not given.
func TestEachKindOfQuestionIsPutWithItsOptions(t *testing.T) {
	here := t.TempDir()
	some := []Sort{{Name: "x", Patterns: []string{"*.x"}}}
	method, options := put(Question{Kind: Folder, In: here, Sorts: some, Everything: "All"})
	if method != openFile || options["directory"].Value() != true || options["filters"].Signature().String() != "" {
		t.Errorf("a folder was asked with %s and %v", method, options)
	}
	if folder, _ := options["current_folder"].Value().([]byte); string(folder) != here+"\x00" {
		t.Errorf("the folder to start in went as %q", folder)
	}
	method, options = put(Question{Kind: NewFile, Name: "a.yaml", In: filepath.Join(here, "gone"), Everything: "All"})
	if method != saveFile || options["current_name"].Value() != "a.yaml" {
		t.Errorf("a file to write was asked with %s and %v", method, options)
	}
	if _, given := options["current_folder"]; given {
		t.Errorf("a folder that is not there was given to start in")
	}
	method, options = put(Question{Kind: File, Sorts: some, Everything: "All"})
	if method != openFile || options["filters"].Signature().String() != "a(sa(us))" ||
		options["current_filter"].Signature().String() != "(sa(us))" {
		t.Errorf("a file to read was asked with %s and %v", method, options)
	}
	if _, folder := options["directory"]; folder {
		t.Errorf("a file to read was asked as a folder")
	}
}

// Every shape of answer the portal can end a request with, and some it should
// not.
func TestTheAnswerOfARequestIsRead(t *testing.T) {
	uris := func(addresses ...string) map[string]dbus.Variant {
		return map[string]dbus.Variant{"uris": dbus.MakeVariant(addresses)}
	}
	cases := []struct {
		name     string
		body     []any
		expected Answer
	}{
		{"chosen", []any{uint32(0), uris("file:///tmp/a.csv")}, Answer{Path: "/tmp/a.csv"}},
		{"the first of several", []any{uint32(0), uris("file:///tmp/a.csv", "file:///tmp/b.csv")}, Answer{Path: "/tmp/a.csv"}},
		{"chosen and nothing named", []any{uint32(0), map[string]dbus.Variant{}}, Answer{}},
		{"cancelled", []any{uint32(1), map[string]dbus.Variant{}}, Answer{}},
		{"ended otherwise", []any{uint32(2), map[string]dbus.Variant{}}, Answer{Outcome: Unanswered}},
		{"not on this computer", []any{uint32(0), uris("sftp://server/a.csv")},
			Answer{Path: "sftp://server/a.csv", Outcome: Elsewhere}},
		{"too short", []any{uint32(0)}, Answer{Outcome: Unanswered}},
		{"wrong types", []any{"0", uris("file:///tmp/a.csv")}, Answer{Outcome: Unanswered}},
	}
	for _, c := range cases {
		if got := answerOf(c.body); got != c.expected {
			t.Errorf("%s: read %+v, expected %+v", c.name, got, c.expected)
		}
	}
}

// The whole question on a bus of its own, against a portal standing in for the
// desktop's: what was asked, the answer to it heard among answers to other
// requests, a person stopping, and every way of not being answered.
func TestAQuestionToThePortal(t *testing.T) {
	address := sessionBusForTest(t)
	t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
	ask := func(asked context.Context, question Question) Answer {
		question.Everything = "All"
		return Ask(asked, question)
	}

	t.Run("no portal", func(t *testing.T) {
		if got := ask(context.Background(), Question{Kind: File}); got.Outcome != Unanswered {
			t.Fatalf("with no portal on the bus the question ended %+v", got)
		}
	})

	portal := standInPortal(t, address)

	t.Run("chosen, among answers to other requests", func(t *testing.T) {
		portal.reply(0, "file:///tmp/a+b.csv")
		got := ask(context.Background(), Question{Kind: File, Parent: 42, Title: "Pick"})
		if got != (Answer{Path: "/tmp/a+b.csv"}) {
			t.Fatalf("the question ended %+v", got)
		}
		asked := <-portal.asked
		if asked.method != "OpenFile" || asked.parent != "x11:2a" || asked.title != "Pick" {
			t.Fatalf("the portal was asked %+v", asked)
		}
	})

	t.Run("cancelled", func(t *testing.T) {
		portal.reply(1)
		if got := ask(context.Background(), Question{Kind: NewFile, Name: "a"}); got != (Answer{}) {
			t.Fatalf("a cancelled question ended %+v", got)
		}
		if asked := <-portal.asked; asked.method != "SaveFile" {
			t.Fatalf("a file to write was asked with %s", asked.method)
		}
	})

	t.Run("ended without a person", func(t *testing.T) {
		portal.reply(2)
		if got := ask(context.Background(), Question{Kind: File}); got.Outcome != Unanswered {
			t.Fatalf("a request the portal ended itself ended %+v", got)
		}
		<-portal.asked
	})

	// Stopped while the chooser stands, and stopped in the moment between
	// the portal making its request and saying which one it made. Both close
	// the chooser, which in the second case is still coming.
	for _, early := range []bool{false, true} {
		name := "stopped while the chooser stands"
		if early {
			name = "stopped before the portal said which request it made"
		}
		t.Run(name, func(t *testing.T) {
			portal.silent(early)
			asked, stop := context.WithCancel(context.Background())
			ended := make(chan Answer, 1)
			go func() { ended <- ask(asked, Question{Kind: File}) }()
			<-portal.asked
			if !early {
				// The request reaches the asker well within this, and a
				// machine slow enough to miss it takes the other path,
				// which closes the chooser as well.
				time.Sleep(200 * time.Millisecond)
			}
			stop()
			portal.release()
			select {
			case got := <-ended:
				if got != (Answer{}) {
					t.Fatalf("a question stopped here ended %+v", got)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("a question stopped here did not end")
			}
			select {
			case <-portal.closed:
			case <-time.After(10 * time.Second):
				t.Fatal("the chooser of a question stopped here was not closed")
			}
		})
	}

	t.Run("a folder asked of a portal too old for one", func(t *testing.T) {
		portal.setVersion(folderVersion - 1)
		defer portal.setVersion(folderVersion)
		if got := ask(context.Background(), Question{Kind: Folder}); got.Outcome != Unanswered {
			t.Fatalf("a folder asked of an old portal ended %+v", got)
		}
	})

	t.Run("no bus", func(t *testing.T) {
		t.Setenv("DBUS_SESSION_BUS_ADDRESS", "unix:path="+filepath.Join(t.TempDir(), "none"))
		if got := ask(context.Background(), Question{Kind: File}); got.Outcome != Unanswered {
			t.Fatalf("with no bus the question ended %+v", got)
		}
	})
}

// sessionBusForTest starts a bus of the test's own and answers with its
// address. A runner of GitHub without the bus is a fault of the job rather
// than a reason to skip, since a skip there would pass the question unasked.
func sessionBusForTest(t *testing.T) string {
	t.Helper()
	daemon, err := exec.LookPath("dbus-daemon")
	if err != nil {
		if os.Getenv("GITHUB_ACTIONS") == "true" {
			t.Fatalf("dbus-daemon is not on this runner: %v", err)
		}
		t.Skipf("dbus-daemon is not here: %v", err)
	}
	dir := t.TempDir()
	config := filepath.Join(dir, "bus.conf")
	writeTestFile(t, config, `<!DOCTYPE busconfig PUBLIC "-//freedesktop//DTD D-Bus Bus Configuration 1.0//EN"
 "http://www.freedesktop.org/standards/dbus/1.0/busconfig.dtd">
<busconfig>
  <type>session</type>
  <listen>unix:dir=`+dir+`</listen>
  <auth>EXTERNAL</auth>
  <policy context="default">
    <allow send_destination="*" eavesdrop="true"/>
    <allow eavesdrop="true"/>
    <allow own="*"/>
  </policy>
</busconfig>
`)
	bus := exec.Command(daemon, "--config-file="+config, "--nofork", "--print-address")
	out, err := bus.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Start(); err != nil {
		t.Fatalf("cannot start a bus: %v", err)
	}
	t.Cleanup(func() { _ = bus.Process.Kill(); _ = bus.Wait() })
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatalf("the bus gave no address: %v", err)
	}
	return strings.TrimSpace(line)
}

func writeTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

// portalStandIn answers on the bus as the desktop's portal does: the version
// of its chooser, a request for each question, and the answer it was told to
// give, sent after an answer to some other request. The bus calls it on a
// goroutine of its own, so what the test sets is held under a lock.
type portalStandIn struct {
	bus    *dbus.Conn
	asked  chan heard
	closed chan struct{}

	mu      sync.Mutex
	version uint32
	status  uint32
	uris    []string
	quiet   bool
	made    int
	// held, when set, keeps the portal from saying which request it made
	// until the test releases it.
	held chan struct{}
}

// heard is one question as the portal heard it.
type heard struct {
	method, parent, title string
}

func standInPortal(t *testing.T, address string) *portalStandIn {
	t.Helper()
	bus, err := dbus.Connect(address)
	if err != nil {
		t.Fatalf("the portal cannot reach the bus: %v", err)
	}
	t.Cleanup(func() { _ = bus.Close() })
	portal := &portalStandIn{bus: bus, version: folderVersion, asked: make(chan heard, 4), closed: make(chan struct{}, 4)}
	for name, object := range map[string]any{chooserInterface: fileChooser{portal}, "org.freedesktop.DBus.Properties": properties{portal}} {
		if err := bus.Export(object, portalPath, name); err != nil {
			t.Fatal(err)
		}
	}
	if reply, err := bus.RequestName(portalName, dbus.NameFlagDoNotQueue); err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		t.Fatalf("the portal cannot take its name: %v %v", reply, err)
	}
	return portal
}

func (p *portalStandIn) reply(status uint32, uris ...string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status, p.uris, p.quiet = status, uris, false
}

// silent makes the portal answer no request, and with hold also keep back
// which request it made until release.
func (p *portalStandIn) silent(hold bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.quiet, p.held = true, nil
	if hold {
		p.held = make(chan struct{})
	}
}

func (p *portalStandIn) release() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.held != nil {
		close(p.held)
		p.held = nil
	}
}

func (p *portalStandIn) setVersion(version uint32) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.version = version
}

func (p *portalStandIn) request(method, parent, title string) (dbus.ObjectPath, *dbus.Error) {
	p.mu.Lock()
	p.made++
	path := dbus.ObjectPath(portalPath + "/request/test/q" + string(rune('a'+p.made)))
	status, uris, quiet, held := p.status, p.uris, p.quiet, p.held
	p.mu.Unlock()
	if err := p.bus.Export(closer{p}, path, requestInterface); err != nil {
		return "", dbus.MakeFailedError(err)
	}
	p.asked <- heard{method: method, parent: parent, title: title}
	if held != nil {
		<-held
	}
	if !quiet {
		go func() {
			time.Sleep(50 * time.Millisecond)
			other := dbus.ObjectPath(portalPath + "/request/test/other")
			_ = p.bus.Emit(other, responseSignal, uint32(0), map[string]dbus.Variant{"uris": dbus.MakeVariant([]string{"file:///wrong"})})
			_ = p.bus.Emit(path, responseSignal, status, map[string]dbus.Variant{"uris": dbus.MakeVariant(uris)})
		}()
	}
	return path, nil
}

type fileChooser struct{ p *portalStandIn }

func (c fileChooser) OpenFile(parent, title string, _ map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	return c.p.request("OpenFile", parent, title)
}

func (c fileChooser) SaveFile(parent, title string, _ map[string]dbus.Variant) (dbus.ObjectPath, *dbus.Error) {
	return c.p.request("SaveFile", parent, title)
}

type properties struct{ p *portalStandIn }

func (s properties) Get(_, _ string) (dbus.Variant, *dbus.Error) {
	s.p.mu.Lock()
	defer s.p.mu.Unlock()
	return dbus.MakeVariant(s.p.version), nil
}

type closer struct{ p *portalStandIn }

func (c closer) Close() *dbus.Error {
	c.p.closed <- struct{}{}
	return nil
}
