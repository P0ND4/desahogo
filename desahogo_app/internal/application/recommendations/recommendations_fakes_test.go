package recommendations

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

// Every fake here is in memory: no test touches the real file system or runs a process.

const testHome = "/nonexistent-home/you"

var testNow = time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)

func daysAgo(d int) time.Time { return testNow.AddDate(0, 0, -d) }

type cmdReply struct {
	stdout, stderr string
	err            error
	// block makes the command wait for its context (or forever when ignoreCtx).
	block     bool
	ignoreCtx bool
}

type fakeRunner struct {
	mu      sync.Mutex
	missing map[string]bool
	replies map[string]cmdReply
	calls   []recommendation.Command
}

func newRunner() *fakeRunner {
	return &fakeRunner{missing: map[string]bool{}, replies: map[string]cmdReply{}}
}

func (r *fakeRunner) on(display string, reply cmdReply) *fakeRunner {
	r.replies[display] = reply
	return r
}

func (r *fakeRunner) LookPath(name string) (string, error) {
	if r.missing[name] {
		return "", errors.New("executable file not found in $PATH")
	}
	return "/usr/bin/" + name, nil
}

func (r *fakeRunner) Run(ctx context.Context, cmd recommendation.Command) (ports.CommandOutput, error) {
	r.mu.Lock()
	r.calls = append(r.calls, cmd)
	reply, ok := r.replies[cmd.Display()]
	r.mu.Unlock()
	if !ok {
		return ports.CommandOutput{}, errors.New("unexpected command: " + cmd.Display())
	}
	if reply.block {
		if reply.ignoreCtx {
			select {}
		}
		<-ctx.Done()
		return ports.CommandOutput{}, ctx.Err()
	}
	return ports.CommandOutput{Stdout: reply.stdout, Stderr: reply.stderr}, reply.err
}

func (r *fakeRunner) displays() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.calls))
	for _, c := range r.calls {
		out = append(out, c.Display())
	}
	return out
}

func (r *fakeRunner) call(display string) (recommendation.Command, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, c := range r.calls {
		if c.Display() == display {
			return c, true
		}
	}
	return recommendation.Command{}, false
}

type fakeAdmin struct {
	scripts []string
	err     error
}

func (a *fakeAdmin) RunScriptAsAdmin(_ context.Context, script string) error {
	a.scripts = append(a.scripts, script)
	return a.err
}

// memFS is an in-memory tree. Directories are implied by their children or added explicitly.
type memFS struct {
	mu       sync.Mutex
	entries  map[string]ports.FileMeta
	denied   map[string]bool
	links    map[string]bool
	contents map[string]string
}

func newFS() *memFS {
	return &memFS{entries: map[string]ports.FileMeta{}, denied: map[string]bool{}, links: map[string]bool{},
		contents: map[string]string{}}
}

// text adds a file with the given content, untouched for 200 days.
func (m *memFS) text(p, content string) *memFS {
	m.file(p, int64(len(content)), daysAgo(200), daysAgo(200))
	m.contents[p] = content
	return m
}

// ReadFile implements FileReader. Files added without content read as empty.
func (m *memFS) ReadFile(p string, max int64) ([]byte, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	meta, ok := m.entries[p]
	if !ok || m.denied[p] {
		return nil, fs.ErrNotExist
	}
	if meta.IsDir || m.links[p] {
		return nil, errors.New("not a regular file")
	}
	if int64(len(m.contents[p])) > max {
		return nil, errors.New("too large")
	}
	return []byte(m.contents[p]), nil
}

// symlink adds a symbolic link at p. Like Lstat, Stat reports it as a non-folder.
func (m *memFS) symlink(p string) *memFS {
	m.addParents(p)
	m.entries[p] = ports.FileMeta{Modified: testNow, Accessed: testNow}
	m.links[p] = true
	return m
}

func (m *memFS) dir(p string, mod time.Time) *memFS {
	m.addParents(p)
	m.entries[p] = ports.FileMeta{IsDir: true, Modified: mod, Accessed: mod}
	return m
}

func (m *memFS) file(p string, size int64, mod, acc time.Time) *memFS {
	m.addParents(p)
	m.entries[p] = ports.FileMeta{Size: size, Modified: mod, Accessed: acc}
	return m
}

func (m *memFS) addParents(p string) {
	for d := path.Dir(p); d != "/" && d != "."; d = path.Dir(d) {
		if _, ok := m.entries[d]; !ok {
			m.entries[d] = ports.FileMeta{IsDir: true, Modified: testNow, Accessed: testNow}
		}
	}
}

func (m *memFS) ReadDir(p string) ([]ports.DirEntry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.denied[p] {
		return nil, fs.ErrPermission
	}
	meta, ok := m.entries[p]
	if !ok || !meta.IsDir {
		return nil, fs.ErrNotExist
	}
	var out []ports.DirEntry
	for k, v := range m.entries {
		if path.Dir(k) == p && k != p {
			out = append(out, ports.DirEntry{Name: path.Base(k), IsDir: v.IsDir, IsSymlink: m.links[k]})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (m *memFS) Stat(p string) (ports.FileMeta, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	meta, ok := m.entries[p]
	if !ok {
		return ports.FileMeta{}, fs.ErrNotExist
	}
	return meta, nil
}

// Size implements SizeMeter: the sum of the files at or below p.
func (m *memFS) Size(_ context.Context, p string) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var total int64
	for k, v := range m.entries {
		if !v.IsDir && !m.links[k] && (k == p || strings.HasPrefix(k, p+"/")) {
			total += v.Size
		}
	}
	return total, nil
}

// memWalker implements Walker over a memFS, skipping the given subtrees.
type memWalker struct {
	fs   *memFS
	skip []string
}

func (w memWalker) Walk(ctx context.Context, roots []string, emit func(ports.FileRecord), _ func(string, error)) error {
	w.fs.mu.Lock()
	var recs []ports.FileRecord
	for k, v := range w.fs.entries {
		if v.IsDir {
			continue
		}
		for _, r := range roots {
			if !strings.HasPrefix(k, r+"/") {
				continue
			}
			skipped := false
			for _, s := range w.skip {
				if strings.HasPrefix(k, s+"/") {
					skipped = true
				}
			}
			if !skipped {
				recs = append(recs, ports.FileRecord{Path: k, Size: v.Size})
			}
		}
	}
	w.fs.mu.Unlock()
	for _, r := range recs {
		emit(r)
	}
	return ctx.Err()
}

type fakeProcesses struct {
	exes []string
	err  error
}

func (p *fakeProcesses) Executables(context.Context) ([]string, error) { return p.exes, p.err }

type fakePurgeable struct {
	bytes int64
	err   error
}

func (p fakePurgeable) Purgeable(string) (int64, error) { return p.bytes, p.err }

type recordingBin struct {
	mu      sync.Mutex
	trashed []string
	fail    map[string]bool
}

func (b *recordingBin) Trash(p string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fail[p] {
		return errors.New("operation not permitted")
	}
	b.trashed = append(b.trashed, p)
	return nil
}

func (b *recordingBin) Empty() error { return errors.New("recommendations must never empty the Trash") }

// env is a fully faked service plus its collaborators.
type env struct {
	runner *fakeRunner
	admin  *fakeAdmin
	fs     *memFS
	bin    *recordingBin
	purge  fakePurgeable
	procs  *fakeProcesses
	svc    *RecommendationsService
}

// newEnv wires a service where every external tool is installed but reports nothing to do.
func newEnv() *env {
	e := &env{runner: newRunner(), admin: &fakeAdmin{}, fs: newFS(), bin: &recordingBin{fail: map[string]bool{}},
		procs: &fakeProcesses{}}
	e.fs.dir(testHome, testNow)
	// Tools only some developers have start uninstalled; tests install them.
	e.runner.missing["ollama"] = true
	e.runner.missing["conda"] = true
	e.runner.
		on("docker system df --format {{json .}}", cmdReply{stdout: `{"Type":"Containers","Reclaimable":"0B (0%)"}`}).
		on("docker images --filter dangling=true --format {{.Size}}", cmdReply{}).
		on("brew cleanup --dry-run", cmdReply{}).
		on("tmutil listlocalsnapshots /", cmdReply{stdout: "Snapshots for volume group containing disk /:\n"})
	return e
}

func (e *env) build() *RecommendationsService {
	e.svc = NewRecommendationsService(RecommendationsDeps{
		Home:           testHome,
		Runner:         e.runner,
		Admin:          e.admin,
		FS:             e.fs,
		Files:          e.fs,
		Meter:          e.fs,
		LargeFiles:     memWalker{fs: e.fs, skip: []string{testHome + "/Library"}},
		Purgeable:      e.purge,
		Bin:            e.bin,
		Processes:      e.procs,
		Now:            func() time.Time { return testNow },
		CommandTimeout: 200 * time.Millisecond,
		FileTimeout:    200 * time.Millisecond,
		ApplyTimeout:   200 * time.Millisecond,
	})
	return e.svc
}

func (e *env) analyze(t interface {
	Fatal(...any)
	Helper()
}) map[recommendation.RecommendationID]Recommendation {
	t.Helper()
	if e.svc == nil {
		e.build()
	}
	rep, err := e.svc.Analyze(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	out := map[recommendation.RecommendationID]Recommendation{}
	for _, r := range rep.Recommendations {
		out[r.ID] = r
	}
	return out
}
