# Development and testing

To try Studio with your own recordings, follow [Getting started](Getting-Started.md). To work on the desktop, use the Nix development shell from the repository root.

## Run the desktop

With Nix and Just installed, use `just build` to build only `bin/jive-studio`. Use `just run` to build and launch that same executable. Both commands enter the development shell when needed. Neither downloads transcription models. To work inside the shell and see the available commands:

```sh
nix develop
just --list
just run
```

The shell provides Go with CGO, SoXR and static CrispASR. Use `just run` or `just build` to include recognition. A plain `go build ./cmd/jive-studio` omits it. It links the pinned Statigo source, headers and default static library under `third_party/`. Use the same profile for development, tests and packages. Do not set `-tags=embedded` or install media commands. See the [media library decision](../docs/decisions/004-use-statigo-for-all-media.md).

## Build and check a change

```sh
just build
./bin/jive-studio --version
just test
just lint
```

Run `just clean` to remove the desktop executable. It leaves models, projects and packages alone. For [packaging](Releases.md#check-a-local-snapshot), use a disposable checkout. The packaging scripts put intermediate files in `build/` and packages in `artifacts/`. GoReleaser writes to `dist/`.

The version check tests the executable, not the installed runtime. To check the installed desktop and recognition process, build it from the same checkout:

```sh
nix build
./result/bin/jive-studio
```

When testing the editor, use a disposable project with copies of the recordings and clips. Preserve relative paths and timestamps. Export to a separate folder. Compare the same task before and after at 940 × 560, 1150 × 760 and 1640 × 940. For example, mute one voice during an overlap, listen and restore it without losing your place.

Keep recordings, transcripts, models, listening answers, rendered episodes and episode screenshots out of Git and issue reports. Use synthetic material for public examples.

## Verification tools

Studio has one application command, `cmd/jive-studio`. The tools below are for development only. Run the commands from the repository root in the development shell. Keep the generated files in a temporary directory outside the checkout.

### Synthetic recordings and offline preparation

Make the eSpeak NG 1.52 library and headers available to `pkg-config` as `espeak-ng`. Only the fixture generator needs this library.

```sh
work=$(mktemp -d)
go run -tags espeak ./tools/fixtures "$work/pair" >"$work/turns.tsv"
just run "$work/pair/"*.wav
```

The [pair study](../docs/research/prepared-pair.md) explains the two sample rates and sync positions. Use **Download and use** in Studio to install a recognition model if needed.

On Linux x86-64, the offline helper builds a reference transcriber with the pinned runtime and applies a socket filter. It needs cached Go dependencies and verified local Cohere 2B weights. It accepts an empty output directory and one or more input tracks, without running a previous trial.

```sh
mkdir "$work/transcripts"
bash tools/transcribe/prepare.sh "$work/transcripts" "$work/pair/"*.wav
```

Use the reference command to compare transcripts with the packaged Studio worker. To build the reference and benchmark tools:

```sh
export CGO_CFLAGS="-I$JIVE_STUDIO_CRISPASR/include ${CGO_CFLAGS-}"
export CGO_LDFLAGS="-L$JIVE_STUDIO_CRISPASR/lib $(<"$JIVE_STUDIO_CRISPASR/lib/ldflags") ${CGO_LDFLAGS-}"
BASH_ENV='' go build -tags "$JIVE_STUDIO_TAGS" -o "$work/" ./tools/transcribe ./tools/wordbench
"$work/transcribe" check
```

`transcribe prepare nano|cohere OUTPUT TRACK [TRACK ...]` writes numbered transcripts starting at `0.json`. Choose one model identifier. Missing weights return exit status 3.

### Word timing benchmark

Prepare the [labelled Map Task sample](../docs/research/timing-corpus.md) explicitly on Linux. The preparation script downloads and verifies the corpus, not the models. Use Studio to install both catalogue models before running this comparison. The benchmark keeps the inputs, manifest and recognition results in the supplied directory. Use a separate directory with the optional `replication` argument for the replication sample.

```sh
bash tools/wordbench/maptask/prepare.sh "$work/benchmark"
"$work/wordbench" infer "$work/benchmark" test cohere nano
"$work/wordbench" score "$work/benchmark" test cohere nano
"$work/wordbench" pairs "$work/benchmark" test cohere nano >"$work/pairs.jsonl"
```

Use `dev` for the development split of the original sample. The replication sample has only the `test` split. To compare saved recognition results, use `score` without rerunning `infer`. See the [original scoring protocol](../docs/research/prepared-benchmark.md) for the comparison rules and their limitations.

### Tagged editor checks

Compile the restart check and run it on the generated pair without speech recognition:

```sh
go test -c -tags joinstudy -o "$work/joins" ./internal/desktop
(cd "$work/pair" && "$work/joins" -test.run '^TestScriptedRestart$' -test.v)
```

The `TestJoinStudy` check reads the cue table from standard input and the corresponding recordings from its working directory. See the [join study protocol](../docs/research/passage-joins.md#reproduce).

The recognition check uses the `crispasr` build tag and `JIVE_STUDIO_RECORDINGS` for the directory of source recordings. `TestCutSafety` uses the `cutsafety` build tag and `JIVE_STUDIO_CORPUS` for the external prepared corpus. The development comparison also needs `JIVE_STUDIO_RECORDINGS` and `EP98_SESSION`. See the [cut safety protocol](../docs/research/cut-safety.md#reproduce-offline) for its inputs.

When verification finishes, remove only the temporary directory you created for the checks.

## Find the engineering records

The [engineering index](../docs/README.md) links to the brief, technical design, decisions and research protocols. The studies describe particular revisions. Use the [manual](Home.md) for the current controls.

Edit the manual in `wiki/` in the source repository. Update [Home](Home.md) and the [sidebar](_Sidebar.md) when you add or rename a page. Use relative links so a checkout remains usable offline. See [Releases](Releases.md) for publication checks.
