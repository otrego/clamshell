package katago

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeKatagoEnv, when set, turns this test binary into a stand-in for the
// katago analysis engine. Its value picks how the stand-in behaves.
const fakeKatagoEnv = "CLAMSHELL_FAKE_KATAGO"

func TestMain(m *testing.M) {
	if mode := os.Getenv(fakeKatagoEnv); mode != "" {
		fakeKatago(mode)
		return
	}
	os.Exit(m.Run())
}

// fakeKatago speaks just enough of the analysis engine's protocol: a ready
// line on stderr, then one JSON reply per analyzed turn for each query line
// on stdin, and a clean exit when stdin closes.
func fakeKatago(mode string) {
	if mode == "crash-on-start" {
		fmt.Fprintln(os.Stderr, "Could not open model file nope.bin.gz")
		os.Exit(1)
	}
	fmt.Fprintln(os.Stderr, "KataGo fake")
	fmt.Fprintln(os.Stderr, katagoReadyStr)

	out := bufio.NewWriter(os.Stdout)
	emit := func(v interface{}) {
		b, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		out.Write(b)
		out.WriteString("\n")
		out.Flush()
	}
	result := func(id string, turn int) map[string]interface{} {
		return map[string]interface{}{
			"id":         id,
			"turnNumber": turn,
			"moveInfos":  []interface{}{},
			"rootInfo":   map[string]interface{}{"scoreLead": float64(turn), "visits": 10},
		}
	}

	in := bufio.NewScanner(os.Stdin)
	in.Buffer(make([]byte, 0, 64<<10), maxLineBytes)
	for in.Scan() {
		var q Query
		if err := json.Unmarshal(in.Bytes(), &q); err != nil {
			emit(map[string]string{"error": "could not parse query"})
			continue
		}
		turns := q.AnalyzeTurns
		if len(turns) == 0 {
			turns = []int{len(q.Moves)}
		}

		switch mode {
		case "hang":
			continue // read the query and never answer
		case "die":
			os.Exit(3)
		case "error":
			emit(map[string]string{"id": q.ID, "error": "Could not parse rules", "field": "rules"})
			continue
		case "error-no-id":
			emit(map[string]string{"error": "Request missing field id"})
			continue
		case "warning":
			emit(map[string]string{"id": q.ID, "warning": "Unused field", "field": "mystery"})
		case "garbage":
			out.WriteString("this is not json\n\n")
			out.Flush()
		}

		// Results arrive in no particular order; send them backwards.
		for i := len(turns) - 1; i >= 0; i-- {
			r := result(q.ID, turns[i])
			switch {
			case mode == "during-search":
				partial := result(q.ID, turns[i])
				partial["isDuringSearch"] = true
				emit(partial)
			case mode == "no-results" && i == 0:
				r = map[string]interface{}{"id": q.ID, "turnNumber": turns[i], "noResults": true}
			case mode == "huge":
				// One line well past bufio.Scanner's default limit.
				r["moveInfos"] = []interface{}{map[string]interface{}{
					"move": "D4",
					"pv":   strings.Split(strings.Repeat("D4 ", 100000), " "),
				}}
			}
			emit(r)
		}
	}
}

// startFake starts an Analyzer backed by the stand-in above.
func startFake(t *testing.T, mode string) *Analyzer {
	t.Helper()
	an := newFake(mode)
	if err := an.Start(); err != nil {
		t.Fatalf("Start: %v", err)
	}
	t.Cleanup(func() { an.Stop() })
	return an
}

func newFake(mode string) *Analyzer {
	an := New("model.bin.gz", "analysis.cfg", 2)
	an.newCmd = func() *exec.Cmd {
		cmd := exec.Command(os.Args[0])
		cmd.Env = append(os.Environ(), fakeKatagoEnv+"="+mode)
		return cmd
	}
	return an
}

func testQuery(turns ...int) *Query {
	q := NewQuery()
	q.Moves = []Move{{"B", "D4"}, {"W", "Q16"}, {"B", "Q4"}}
	q.AnalyzeTurns = turns
	return q
}

func TestAnalyzeGame(t *testing.T) {
	an := startFake(t, "ok")
	got, err := an.AnalyzeGame(testQuery(1, 2, 3))
	if err != nil {
		t.Fatal(err)
	}
	if len(*got) != 3 {
		t.Fatalf("got %d results, expected 3", len(*got))
	}
	for i, r := range *got {
		if r.TurnNumber != i+1 {
			t.Errorf("result %d has turn %d; results should be sorted by turn", i, r.TurnNumber)
		}
		if r.RootInfo == nil || r.RootInfo.ScoreLead != float64(i+1) {
			t.Errorf("result %d: unexpected RootInfo %+v", i, r.RootInfo)
		}
	}
	if err := an.Stop(); err != nil {
		t.Errorf("Stop: %v", err)
	}
	if err := an.Stop(); err != nil {
		t.Errorf("second Stop: %v", err)
	}
}

func TestAnalyzeGameWithoutTurnsExpectsOneResult(t *testing.T) {
	an := startFake(t, "ok")
	got, err := an.AnalyzeGame(testQuery())
	if err != nil {
		t.Fatal(err)
	}
	if len(*got) != 1 || (*got)[0].TurnNumber != 3 {
		t.Errorf("got %v, expected one result for the final position", *got)
	}
}

func TestAnalyzeGameConcurrentQueries(t *testing.T) {
	an := startFake(t, "ok")
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			q := testQuery(1, 2)
			got, err := an.AnalyzeGame(q)
			if err != nil {
				t.Errorf("query %s: %v", q.ID, err)
				return
			}
			for _, r := range *got {
				if r.ID != q.ID {
					t.Errorf("query %s received a result for %s", q.ID, r.ID)
				}
			}
			if len(*got) != 2 {
				t.Errorf("query %s: got %d results, expected 2", q.ID, len(*got))
			}
		}()
	}
	wg.Wait()
}

// Lines that are not results must not confuse or end a query.
func TestAnalyzeGameToleratesNoise(t *testing.T) {
	for mode, expResults := range map[string]int{
		"warning":       2,
		"garbage":       2,
		"during-search": 2,
		"no-results":    1,
		"huge":          2,
	} {
		t.Run(mode, func(t *testing.T) {
			an := startFake(t, mode)
			got, err := an.AnalyzeGame(testQuery(1, 2))
			if err != nil {
				t.Fatal(err)
			}
			if len(*got) != expResults {
				t.Errorf("got %d results, expected %d", len(*got), expResults)
			}
		})
	}
}

// Every way a query can fail must return an error instead of blocking.
func TestAnalyzeGameFailures(t *testing.T) {
	for _, mode := range []string{"error", "error-no-id", "die"} {
		t.Run(mode, func(t *testing.T) {
			an := startFake(t, mode)
			done := make(chan error, 1)
			go func() {
				_, err := an.AnalyzeGame(testQuery(1, 2))
				done <- err
			}()
			select {
			case err := <-done:
				if !errors.Is(err, ErrAnalyzer) {
					t.Errorf("got err %v, expected ErrAnalyzer", err)
				}
			case <-time.After(20 * time.Second):
				t.Fatal("AnalyzeGame did not return")
			}
		})
	}
}

func TestAnalyzeGameErrorNamesTheCause(t *testing.T) {
	an := startFake(t, "error")
	_, err := an.AnalyzeGame(testQuery(1))
	if err == nil || !strings.Contains(err.Error(), "Could not parse rules") || !strings.Contains(err.Error(), "rules") {
		t.Errorf("error should carry katago's message and field: %v", err)
	}
	// The analyzer is still usable for the next query's own outcome.
	if _, err := an.AnalyzeGame(testQuery(1)); !errors.Is(err, ErrAnalyzer) {
		t.Errorf("second query: got err %v", err)
	}
}

func TestAnalyzeGameAfterProcessDied(t *testing.T) {
	an := startFake(t, "die")
	if _, err := an.AnalyzeGame(testQuery(1)); !errors.Is(err, ErrAnalyzer) {
		t.Fatalf("got err %v, expected ErrAnalyzer", err)
	}
	// Later queries fail at once rather than writing into a dead pipe.
	if _, err := an.AnalyzeGame(testQuery(1)); !errors.Is(err, ErrAnalyzer) {
		t.Errorf("query after exit: got err %v, expected ErrAnalyzer", err)
	}
}

func TestAnalyzeGameContextDeadline(t *testing.T) {
	an := startFake(t, "hang")
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err := an.AnalyzeGameContext(ctx, testQuery(1))
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("got err %v, expected a deadline error", err)
	}
	an.mu.Lock()
	left := len(an.pending)
	an.mu.Unlock()
	if left != 0 {
		t.Errorf("%d abandoned queries still tracked", left)
	}
}

func TestStartFailsWhenKatagoExits(t *testing.T) {
	an := newFake("crash-on-start")
	done := make(chan error, 1)
	go func() { done <- an.Start() }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrAnalyzer) {
			t.Fatalf("got err %v, expected ErrAnalyzer", err)
		}
		if !strings.Contains(err.Error(), "Could not open model file") {
			t.Errorf("error should include katago's own output: %v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("Start did not return")
	}
}

func TestStartFailsWhenKatagoIsMissing(t *testing.T) {
	an := New("m", "c", 1)
	an.newCmd = func() *exec.Cmd { return exec.Command("/nonexistent/katago-binary") }
	if err := an.Start(); !errors.Is(err, ErrAnalyzer) {
		t.Errorf("got err %v, expected ErrAnalyzer", err)
	}
	if err := an.Stop(); err != nil {
		t.Errorf("Stop after a failed start: %v", err)
	}
}

func TestAnalyzerMisuse(t *testing.T) {
	an := New("m", "c", 1)
	if _, err := an.AnalyzeGame(testQuery(1)); !errors.Is(err, ErrAnalyzer) {
		t.Errorf("query before Start: got err %v", err)
	}
	if err := an.Stop(); err != nil {
		t.Errorf("Stop before Start: %v", err)
	}

	an = startFake(t, "ok")
	if err := an.Start(); !errors.Is(err, ErrAnalyzer) {
		t.Errorf("second Start: got err %v", err)
	}
	if _, err := an.AnalyzeGame(nil); !errors.Is(err, ErrAnalyzer) {
		t.Errorf("nil query: got err %v", err)
	}
	if _, err := an.AnalyzeGame(&Query{}); !errors.Is(err, ErrAnalyzer) {
		t.Errorf("query without an ID: got err %v", err)
	}
}

func TestCreateCmd(t *testing.T) {
	an := New("model.bin.gz", "analysis.cfg", 4)
	got := strings.Join(an.createCmd().Args, " ")
	exp := "katago analysis -model model.bin.gz -config analysis.cfg -analysis-threads 4"
	if got != exp {
		t.Errorf("got %q, expected %q", got, exp)
	}
}
