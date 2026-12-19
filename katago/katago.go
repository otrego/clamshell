// Package katago provides wrappers for analyzing games with katago.
package katago

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang/glog"
)

const katagoReadyStr = "Started, ready to begin handling requests"

// stopTimeout is how long Stop waits for katago to exit on its own after its
// input is closed before killing it.
const stopTimeout = 10 * time.Second

// maxLineBytes bounds a single line of katago output. Responses carry a
// principal variation for every candidate move and can be far larger than
// bufio.Scanner's 64 KiB default.
const maxLineBytes = 64 << 20

// stderrTailLines is how many of katago's last stderr lines are kept to
// explain a failed start.
const stderrTailLines = 20

// ErrAnalyzer is returned for failures of the katago process or its replies.
var ErrAnalyzer = errors.New("katago analyzer error")

// Analyzer is a katago-analyzer.
type Analyzer struct {
	// Model is the path to the model file.
	model string

	// Config is the path to the config file.
	config string

	// Number of analysis threads.
	analysisThreads int

	// newCmd builds the katago command. It is replaced in tests.
	newCmd func() *exec.Cmd

	// writeMu serializes writes to katago's stdin. It is separate from mu so
	// that a blocked write can never stop the output reader.
	writeMu sync.Mutex

	mu         sync.Mutex
	started    bool
	cmd        *exec.Cmd
	stdin      io.WriteCloser
	pending    map[string]*pendingQuery
	procErr    error // set once katago's output has ended
	stderrTail []string

	// ready is closed when katago reports it is ready for queries.
	ready     chan struct{}
	readyOnce sync.Once
	// stdoutDone and stderrDone are closed when the readers reach EOF, which
	// happens when the process exits.
	stdoutDone chan struct{}
	stderrDone chan struct{}

	stopOnce sync.Once
	stopErr  error
}

// pendingQuery collects the results of one query until all have arrived.
type pendingQuery struct {
	want   int // number of turns asked for
	seen   int
	got    AnalysisList
	result chan queryResult // buffered, so delivery never blocks
}

type queryResult struct {
	list AnalysisList
	err  error
}

// New creates a new analyzer. Before being used, the Start() must be called.
func New(model string, configPath string, analysisThreads int) *Analyzer {
	an := &Analyzer{
		model:           model,
		config:          configPath,
		analysisThreads: analysisThreads,
		pending:         make(map[string]*pendingQuery),
		ready:           make(chan struct{}),
		stdoutDone:      make(chan struct{}),
		stderrDone:      make(chan struct{}),
	}
	an.newCmd = an.createCmd
	return an
}

// Start the Katago Analyzer and ensures that it's ready to receive input. It
// returns an error if katago cannot be started or exits before it is ready.
func (an *Analyzer) Start() error {
	an.mu.Lock()
	if an.started {
		an.mu.Unlock()
		return fmt.Errorf("%w: analyzer was already started", ErrAnalyzer)
	}
	an.started = true
	an.mu.Unlock()

	glog.Info("Starting Katago analyzer")
	glog.Infof("Using model %q", an.model)
	glog.Infof("Using analysis config %q", an.config)

	cmd := an.newCmd()
	// Note: Pipes must be created before the command is run.
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}

	glog.V(2).Infof("Executing katago command: %v", cmd)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("%w: starting katago: %v", ErrAnalyzer, err)
	}
	an.mu.Lock()
	an.cmd = cmd
	an.stdin = stdin
	an.mu.Unlock()

	go an.readStderr(stderr)
	go an.readStdout(stdout)

	select {
	case <-an.ready:
		glog.Info("Katago Startup Complete")
		return nil
	case <-an.stdoutDone:
		// Katago exited without ever becoming ready, for example because the
		// model or config file could not be read.
		<-an.stderrDone
		waitErr := cmd.Wait()
		an.mu.Lock()
		tail := strings.Join(an.stderrTail, "\n")
		an.mu.Unlock()
		return fmt.Errorf("%w: katago exited before it was ready (%v); its last output was:\n%s", ErrAnalyzer, waitErr, tail)
	}
}

// AnalyzeGame is a synchronous request for Katago to process a game. It
// returns one result per analyzed turn, sorted by turn number.
func (an *Analyzer) AnalyzeGame(q *Query) (*AnalysisList, error) {
	return an.AnalyzeGameContext(context.Background(), q)
}

// AnalyzeGameContext is AnalyzeGame with a context, which can be used to give
// up on a query after a deadline. It returns an error, rather than waiting
// forever, if katago rejects the query or exits.
func (an *Analyzer) AnalyzeGameContext(ctx context.Context, q *Query) (*AnalysisList, error) {
	if q == nil || q.ID == "" {
		return nil, fmt.Errorf("%w: a query must have an ID", ErrAnalyzer)
	}
	data, err := q.ToJSON()
	if err != nil {
		return nil, err
	}

	// Katago answers once per analyzed turn, or once for the final position
	// when no turns are listed.
	want := len(q.AnalyzeTurns)
	if want == 0 {
		want = 1
	}
	pq := &pendingQuery{want: want, result: make(chan queryResult, 1)}

	an.mu.Lock()
	switch {
	case an.stdin == nil:
		an.mu.Unlock()
		return nil, fmt.Errorf("%w: analyzer has not been started", ErrAnalyzer)
	case an.procErr != nil:
		err := an.procErr
		an.mu.Unlock()
		return nil, err
	case an.pending[q.ID] != nil:
		an.mu.Unlock()
		return nil, fmt.Errorf("%w: a query with ID %q is already running", ErrAnalyzer, q.ID)
	}
	an.pending[q.ID] = pq
	stdin := an.stdin
	an.mu.Unlock()

	an.writeMu.Lock()
	_, err = stdin.Write(append(data, '\n'))
	an.writeMu.Unlock()
	if err != nil {
		an.forget(q.ID)
		return nil, fmt.Errorf("%w: writing query to katago: %v", ErrAnalyzer, err)
	}

	select {
	case r := <-pq.result:
		if r.err != nil {
			return nil, r.err
		}
		return &r.list, nil
	case <-ctx.Done():
		an.forget(q.ID)
		return nil, ctx.Err()
	}
}

// forget drops a query that will no longer be waited for.
func (an *Analyzer) forget(id string) {
	an.mu.Lock()
	delete(an.pending, id)
	an.mu.Unlock()
}

// finish delivers the outcome of one query.
func (an *Analyzer) finish(id string, err error) {
	an.mu.Lock()
	pq := an.pending[id]
	delete(an.pending, id)
	an.mu.Unlock()
	if pq == nil {
		return
	}
	if err != nil {
		pq.result <- queryResult{err: err}
		return
	}
	pq.got.Sort()
	pq.result <- queryResult{list: pq.got}
}

// failAll fails every outstanding query, and, when the process has ended,
// every later one.
func (an *Analyzer) failAll(err error, processEnded bool) {
	an.mu.Lock()
	pending := an.pending
	an.pending = make(map[string]*pendingQuery)
	if processEnded {
		an.procErr = err
	}
	an.mu.Unlock()
	for _, pq := range pending {
		pq.result <- queryResult{err: err}
	}
}

// responseHeader holds the fields that say what kind of line katago sent.
type responseHeader struct {
	ID             string `json:"id"`
	Error          string `json:"error"`
	Warning        string `json:"warning"`
	Field          string `json:"field"`
	IsDuringSearch bool   `json:"isDuringSearch"`
	NoResults      bool   `json:"noResults"`
}

// handleLine takes one line of katago's output and decides what to do with
// it.
func (an *Analyzer) handleLine(line []byte) {
	if len(strings.TrimSpace(string(line))) == 0 {
		return
	}
	var head responseHeader
	if err := json.Unmarshal(line, &head); err != nil {
		glog.Warningf("katago stdout: ignoring a line that is not JSON: %.200s", line)
		return
	}

	switch {
	case head.Warning != "":
		// A warning does not stop the query; its results still follow.
		glog.Warningf("katago warning for query %q, field %q: %s", head.ID, head.Field, head.Warning)
		return
	case head.Error != "":
		err := fmt.Errorf("%w: katago rejected the query: %s", ErrAnalyzer, head.Error)
		if head.Field != "" {
			err = fmt.Errorf("%w (field %q)", err, head.Field)
		}
		if head.ID != "" {
			an.finish(head.ID, err)
		} else {
			// Katago could not tell which query was at fault, so no caller
			// may be left waiting.
			an.failAll(err, false)
		}
		return
	case head.IsDuringSearch:
		return // a partial result; the final one follows
	}

	var res *AnalysisResult
	if !head.NoResults {
		var err error
		if res, err = ParseAnalysis(string(line)); err != nil {
			an.finish(head.ID, fmt.Errorf("%w: decoding katago result: %v", ErrAnalyzer, err))
			return
		}
	}

	an.mu.Lock()
	pq := an.pending[head.ID]
	done := false
	if pq != nil {
		if res != nil {
			pq.got = append(pq.got, res)
		}
		pq.seen++
		done = pq.seen >= pq.want
		glog.V(3).Infof("katago: %d/%d results for query %s", pq.seen, pq.want, head.ID)
	}
	an.mu.Unlock()

	if pq == nil {
		glog.Warningf("katago stdout: result for unknown query %q", head.ID)
		return
	}
	if done {
		an.finish(head.ID, nil)
	}
}

// Stop the Katago Analyzer and wait for the process to exit. Queries still
// running are failed. Stop is safe to call more than once.
func (an *Analyzer) Stop() error {
	an.stopOnce.Do(func() {
		an.mu.Lock()
		cmd, stdin := an.cmd, an.stdin
		an.mu.Unlock()
		if cmd == nil {
			return // never started
		}
		glog.Infof("Shutting down Katago analyzer")

		// Katago exits when its input is closed.
		stdin.Close()
		killed := false
		select {
		case <-an.stdoutDone:
		case <-time.After(stopTimeout):
			glog.Warningf("katago did not exit within %v; killing it", stopTimeout)
			killed = true
			cmd.Process.Kill()
			<-an.stdoutDone
		}
		<-an.stderrDone
		if err := cmd.Wait(); err != nil && !killed {
			an.stopErr = fmt.Errorf("%w: katago exited with %v", ErrAnalyzer, err)
		}
	})
	return an.stopErr
}

// createCmd creates the Katago analysis command.
func (an *Analyzer) createCmd() *exec.Cmd {
	return exec.Command("katago", "analysis", "-model", an.model, "-config", an.config, "-analysis-threads", strconv.Itoa(an.analysisThreads))
}

func (an *Analyzer) readStderr(stderr io.Reader) {
	defer close(an.stderrDone)
	glog.V(3).Infof("katago stderr: started")
	scanner := bufio.NewScanner(stderr)
	scanner.Buffer(make([]byte, 0, 64<<10), maxLineBytes)
	for scanner.Scan() {
		text := scanner.Text()
		glog.V(2).Infof("katago stderr: %v\n", text)

		an.mu.Lock()
		an.stderrTail = append(an.stderrTail, text)
		if len(an.stderrTail) > stderrTailLines {
			an.stderrTail = an.stderrTail[1:]
		}
		an.mu.Unlock()

		if strings.Contains(text, katagoReadyStr) {
			glog.V(2).Infof("katago stderr: Katago ready-string found; ready to process input.")
			an.readyOnce.Do(func() { close(an.ready) })
		}
	}
	glog.V(2).Infof("katago stderr: returned")
}

func (an *Analyzer) readStdout(stdout io.Reader) {
	defer close(an.stdoutDone)
	glog.V(2).Infof("katago stdout: started")
	scanner := bufio.NewScanner(stdout)
	scanner.Buffer(make([]byte, 0, 64<<10), maxLineBytes)
	for scanner.Scan() {
		glog.V(3).Infof("katago stdout: %s\n", scanner.Bytes())
		an.handleLine(scanner.Bytes())
	}
	err := fmt.Errorf("%w: katago is no longer running", ErrAnalyzer)
	if scanErr := scanner.Err(); scanErr != nil {
		err = fmt.Errorf("%w: reading katago output: %v", ErrAnalyzer, scanErr)
	}
	// Nothing more will arrive, so nobody may be left waiting.
	an.failAll(err, true)
	glog.V(2).Infof("katago stdout: returned")
}
