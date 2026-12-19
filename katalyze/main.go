// Binary katalyze analyzes games, looking for problems.
//
// To process a single sgf, from the repository root:
//
//	go run ./katalyze \
//	  -model=katalyze/testdata/g170e-b10c128-s1141046784-d204142634.bin.gz \
//	  -config=katalyze/testdata/analysis_example.cfg \
//	  katalyze/testdata/example-game.sgf
//
// The model and config may also be given with the environment variables
// KATAGO_MODEL and KATAGO_ANALYSIS_CONFIG.
//
// To get higher visibility into logs, pass -v=2 to show katago's stderr or
// -v=3 for very detailed logs.
//
// For more about the analysis engine, see
// https://github.com/lightvector/KataGo/blob/master/docs/Analysis_Engine.md
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/golang/glog"
	"github.com/otrego/clamshell/katago"
	"github.com/otrego/clamshell/storage"
)

var (
	storageProvider = flag.String("storage_provider", "", "Storage provider where analyzed games will be stored. Only localdisk (the default) is implemented.")
	outputDir       = flag.String("output_dir", "", "Directory for returning the processed SGFs. By default, uses current directory")
	modelFlag       = flag.String("model", "", "The model to use for katago. If not set, looks for env var $KATAGO_MODEL. Example: g170-b10c128-s197428736-d67404019.bin.gz")
	configFlag      = flag.String("config", "", "The analysis config file to use. If not set, looks for env var $KATAGO_ANALYSIS_CONFIG. Example: analysis_example.cfg")
	analysisThreads = flag.Int("analysis_threads", 8, "The number of analysis threads")

	startFromMove = flag.Int("start_from_move", 0, "Start all games from the specified move number; this is primarily used for debugging")
	maxMoves      = flag.Int("max_moves_per_game", 0, "Only allow this many moves per game to be analyzed. If specified at zero, analyze the whole game")
)

func main() {
	flag.Set("logtostderr", "true")
	flag.Parse()

	model := os.Getenv("KATAGO_MODEL")
	if *modelFlag != "" {
		model = *modelFlag
	}

	if model == "" {
		glog.Exit("--model=<katago-model> must be specified, but was empty")
	}

	analysisConfig := os.Getenv("KATAGO_ANALYSIS_CONFIG")
	if *configFlag != "" {
		analysisConfig = *configFlag
	}
	if analysisConfig == "" {
		glog.Exit("--config=<analysis-config> must be specified, but was empty")
	}

	files, err := filterSGFs(flag.Args())
	if err != nil {
		glog.Exit(err)
	}
	if len(files) == 0 {
		glog.Exit("No SGF files specified -- must be specified as args to katalyze")
	}

	// Check everything that can be checked before paying for katago's
	// startup.
	if *storageProvider != "" && *storageProvider != "localdisk" {
		glog.Exitf("storage provider %q is not implemented; only localdisk is", *storageProvider)
	}
	store, err := getDiskStore()
	if err != nil {
		glog.Exit(err)
	}

	an := katago.New(model, analysisConfig, *analysisThreads)
	if err = an.Start(); err != nil {
		glog.Exitf("error booting Katago: %v", err)
	}
	proc := &problemProcessor{
		an: an,
		fs: store,
	}

	// glog.Exit does not run deferred calls, so stop katago explicitly on
	// both paths rather than leave the process behind.
	genErr := proc.genProblems(files)
	if err := an.Stop(); err != nil {
		glog.Warningf("stopping katago: %v", err)
	}
	if genErr != nil {
		glog.Exitf("error processing files: %v", genErr)
	}
}

func getDiskStore() (storage.Filestore, error) {
	outDir, err := resolveOutputDir(*outputDir)
	if err != nil {
		return nil, err
	}
	glog.Infof("Writing files to output dir %v", outDir)
	return storage.NewDiskStore(outDir)
}

// resolveOutputDir returns the directory to write to, creating it if needed.
// An empty dir means the current directory; a relative one is taken from the
// current directory.
func resolveOutputDir(dir string) (string, error) {
	outDir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(outDir, storage.DefaultDirPerms); err != nil {
		return "", fmt.Errorf("error creating output dir %v: %v", outDir, err)
	}
	return outDir, nil
}

// filterSGFs expands the arguments into SGF files. A directory stands for the
// .sgf files directly inside it; other files are ignored.
func filterSGFs(args []string) ([]string, error) {
	var out []string
	for _, fname := range args {
		fi, err := os.Stat(fname)
		if err != nil {
			return nil, fmt.Errorf("error stating file %v: %v", fname, err)
		}

		var files []string
		switch m := fi.Mode(); {
		case m.IsDir():
			list, err := os.ReadDir(fname)
			if err != nil {
				return nil, fmt.Errorf("error reading dir %v: %v", fname, err)
			}
			for _, l := range list {
				if !l.IsDir() {
					files = append(files, filepath.Join(fname, l.Name()))
				}
			}
		case m.IsRegular():
			files = []string{fname}
		}
		for _, fin := range files {
			if strings.EqualFold(filepath.Ext(fin), ".sgf") {
				out = append(out, fin)
			}
		}
	}
	return out, nil
}
