# Development and testing

To try Studio with your own recordings, follow [Getting started](https://github.com/linuxmatters/jive-studio/wiki/Getting-Started). To work on the desktop, use the Nix development shell from the repository root.

## Run the desktop

With Nix and Just installed, use `just build` to build only `bin/jive-studio`. Use `just run` to build and launch that same executable. Both commands enter the development shell when needed. Neither downloads transcription models. To work inside the shell and see the available commands:

```sh
nix develop
just --list
just run
```

The shell provides Go with CGO, SoXR and static CrispASR. Use `just run` or `just build` to include recognition. A plain `go build ./cmd/jive-studio` omits it. It links the pinned Statigo source, headers and default static library under `third_party/`. Use the same profile for development, tests and packages. Do not set `-tags=embedded` or install media commands. See the [media integration rules](https://github.com/linuxmatters/jive-studio/blob/main/docs/ARCHITECTURE.md#statigo-media-integration).

## Build and check a change

```sh
just build
./bin/jive-studio --version
just test
just lint
```

Run `just clean` to remove the desktop executable. It leaves models, projects and packages alone. For [packaging](https://github.com/linuxmatters/jive-studio/wiki/Releases#check-a-local-snapshot), use a disposable checkout. The packaging scripts put intermediate files in `build/` and packages in `artifacts/`. GoReleaser writes to `dist/`.

The version check tests the executable, not the installed runtime. To check the installed desktop and recognition process, build it from the same checkout:

```sh
nix build
./result/bin/jive-studio
```

When testing the editor, use a copy of a `.jive` project. Export to a separate folder. Compare the same task before and after at 940 × 560, 1150 × 760 and 1640 × 940. For example, mute one voice during an overlap, listen and restore it without losing your place.

Use the same prepared material and starting state in the horizontal layout. Exercise the interaction, not just its appearance. Record engineering checks separately from producer acceptance.

Change one interaction at a time. Record what the producer can find, predict and undo. A screenshot does not prove that an interaction behaves correctly. Match the playhead, selection, sync and applied edits before and after.

To check folds, open a disposable prepared project with a preamble containing sync, a multi-turn cut and an excluded ending. Check that all three start collapsed. Expand them, switch workspaces and return, then reopen the project. Only reopening should collapse them again. Review and restore the cut. Check that the transcript stays in place and the other recordings stay aligned.

To check the running order, place three segments out of order without audio, then attach the show music. Add a call to action between turns and test the shared boundary separately. Cut earlier speech, move a marker, undo, redo, save and reopen. Verify the assignments, voice entries, clip order and programme duration against mono and stereo FLAC and WAV exports. Compare a speech-only export before and after folding and placing unassigned markers. The samples must match.

Keep recordings, transcripts, models, listening answers, rendered episodes and episode screenshots out of Git and issue reports. Use synthetic material for public examples.

## Check a screen

When you change a screen:

- Check 940 × 560, 1150 × 760 and 1640 × 940, in the dark and light themes. No text may overlap or lose its end.
- Check a language with long texts, such as German, at 940 × 560.
- Use every control with the keyboard, and check that you can see the focus.
- Drop a file on the screen. It must do what it does on the screen behind it.
- Make an action fail, such as a save to a folder without permission. The error must stay beside the action, with a way to try again.

## Change a text of the interface

Write each text in the code as an `i18n.Message` with a fixed ID and the English text. Add a `Description` where a translator needs one, for example to say that "Cut" is a noun. Put the values in places, and never join parts of a sentence:

```go
locale.Say(i18n.Message{ID: "saved-file", Other: "Saved {{.File}}"}, locale.With{"File": name})
```

A text with a number needs `One` and `Other`, and the value must have the name `Count`. For an error that the producer reads, use `locale.Error`. When two places show the same text, declare one variable in `internal/desktop/texts.go`.

Then run `just lint correct`. It writes the English texts to `internal/locale/texts/active.en.json` and names each translation that is missing or old. Correct those in `active.<language>.json`. To get the new `hash` values, run this and copy the entries from the `translate` files:

```sh
work=$(mktemp -d)
go tool goi18n merge -format json -outdir "$work" internal/locale/texts/active.*.json
```

`just lint` also fails when a translation lacks a place such as `{{.File}}`.

## Verification tools

Studio has one application command, `cmd/jive-studio`. The tools below are for development only. Run the commands from the repository root in the development shell. Keep the generated files in a temporary directory outside the checkout.

### Synthetic recordings and offline preparation

Make the eSpeak NG 1.52 library and headers available to `pkg-config` as `espeak-ng`. Only the fixture generator needs this library.

```sh
work=$(mktemp -d)
go run -tags espeak ./tools/fixtures "$work/pair" >"$work/turns.tsv"
just run "$work/pair/"*.wav
```

The fixture has two recordings: `fern.wav` at 48 kHz with its sync cue at 1.250 s, and `moss.wav` at 44.1 kHz with its cue at 2.100 s. Align both before placing shared programme markers. Check individual cue moves and restoration, and protect the interruption and retry when cutting an abandoned sentence. The generated turn timings are synthesiser events, not human speech annotations. Use **Download and use** in Studio to install a recognition model if needed.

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

`transcribe prepare nano|cohere LANGUAGE OUTPUT TRACK [TRACK ...]` writes numbered transcripts starting at `0.json`. Choose one model identifier and one language code from the catalogue, such as `en`. Missing weights return exit status 3.

### Word timing benchmark

Prepare the [labelled Map Task sample](https://github.com/linuxmatters/jive-studio/blob/main/tools/wordbench/README.md) explicitly on Linux. The preparation script downloads and verifies the corpus, not the models. Use Studio to install both catalogue models before running this comparison. The benchmark keeps the inputs, manifest and recognition results in the supplied directory. Use a separate directory with the optional `replication` argument for the replication sample.

```sh
bash tools/wordbench/maptask/prepare.sh "$work/benchmark"
"$work/wordbench" infer "$work/benchmark" test cohere nano
"$work/wordbench" score "$work/benchmark" test cohere nano
"$work/wordbench" pairs "$work/benchmark" test cohere nano >"$work/pairs.jsonl"
```

Use `dev` for the development split of the original sample. The replication sample has only the `test` split. To compare saved recognition results, use `score` without rerunning `infer`. The [benchmark reference](https://github.com/linuxmatters/jive-studio/blob/main/tools/wordbench/README.md) defines the scoring rules and their limitations.

### Tagged editor checks

Compile the restart check and run it on the generated pair without speech recognition:

```sh
go test -c -tags joinstudy -o "$work/joins" ./internal/desktop
(cd "$work/pair" && "$work/joins" -test.run '^TestScriptedRestart$' -test.v)
```

### Tests that need private recordings

`TestJoinStudy` (build tag `joinstudy`), `TestCountIn` (tag `crispasr`) and `TestCutSafety` (tag `cutsafety`) need private recordings or a prepared corpus that a clean checkout does not hold. Each skips without its inputs, so a skip is not a pass. Read the test source for the environment variables that it needs.

When verification finishes, remove only the temporary directory you created for the checks.

## Find the engineering documents

The [design](https://github.com/linuxmatters/jive-studio/blob/main/docs/DESIGN.md) has the purpose of Studio and the interface rules. The [architecture](https://github.com/linuxmatters/jive-studio/blob/main/docs/ARCHITECTURE.md) has the rules that the code must keep. The [language rules](https://github.com/linuxmatters/jive-studio/blob/main/internal/language/README.md) have the sources of the word lists.

Edit the manual in `wiki/` in the source repository. Update [Home](https://github.com/linuxmatters/jive-studio/wiki) and the [sidebar](https://github.com/linuxmatters/jive-studio/wiki/_Sidebar) when you add or rename a page. Use absolute links to wiki pages and to files in the repository, because the GitHub wiki cannot follow a relative path. See [Releases](https://github.com/linuxmatters/jive-studio/wiki/Releases) for publication checks.
