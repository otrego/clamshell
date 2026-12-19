# Katalyze

Katalyze analyzes go games with [KataGo](https://github.com/lightvector/KataGo)
and writes out the positions where a player made a large mistake, as problem
SGFs.

It requires that `katago` be available on the system path.

From the repository root:

```shell
go run ./katalyze \
  -model=katalyze/testdata/g170e-b10c128-s1141046784-d204142634.bin.gz \
  -config=katalyze/testdata/analysis_example.cfg \
  -output_dir=output \
  katalyze/testdata/example-game.sgf
```

Arguments may be SGF files or directories containing them. The model and
config can also be given through the environment:

```shell
export KATAGO_MODEL=katalyze/testdata/g170e-b10c128-s1141046784-d204142634.bin.gz
export KATAGO_ANALYSIS_CONFIG=katalyze/testdata/analysis_example.cfg
go run ./katalyze katalyze/testdata/example-game.sgf
```

Problems are written to `<output_dir>/gen_problems`. Pass `-v=2` to see
KataGo's stderr and `-v=3` for very detailed logs.

`smoketest.sh` runs the tool over the files in `testdata`.
