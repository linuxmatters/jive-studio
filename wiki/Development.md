# Development and testing

To try Studio with your own recordings, follow [Getting started](https://github.com/linuxmatters/jive-studio/wiki/Getting-Started). To work on the desktop, use the Nix development shell from the repository root.

## Run the desktop

With Nix and Just installed, use `just build` to build only `bin/jive-studio`. Use `just run` to build and launch that same executable. Both commands enter the development shell when needed. Neither downloads transcription models. To work inside the shell and see the available commands:

```sh
nix develop
just --list
just run
```

The shell provides Go with CGO, SoXR and static CrispASR. Use `just run` or `just build` to include recognition. A plain `go build ./cmd/jive-studio` omits it. It links the pinned Statigo source, headers and default static library under `third_party/`. Use the same profile for development, tests and packages. Do not set `-tags=embedded` or install media commands. See the [media integration design](https://github.com/linuxmatters/jive-studio/blob/main/docs/DESIGN.md#statigo-media-integration).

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

Keep recordings, transcripts, models, listening answers, rendered episodes and episode screenshots out of Git and issue reports. Use synthetic material for public examples.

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

Prepare the [labelled Map Task sample](https://github.com/linuxmatters/jive-studio/blob/main/docs/RECOGNITION-BENCHMARK.md) explicitly on Linux. The preparation script downloads and verifies the corpus, not the models. Use Studio to install both catalogue models before running this comparison. The benchmark keeps the inputs, manifest and recognition results in the supplied directory. Use a separate directory with the optional `replication` argument for the replication sample.

```sh
bash tools/wordbench/maptask/prepare.sh "$work/benchmark"
"$work/wordbench" infer "$work/benchmark" test cohere nano
"$work/wordbench" score "$work/benchmark" test cohere nano
"$work/wordbench" pairs "$work/benchmark" test cohere nano >"$work/pairs.jsonl"
```

Use `dev` for the development split of the original sample. The replication sample has only the `test` split. To compare saved recognition results, use `score` without rerunning `infer`. The [benchmark reference](https://github.com/linuxmatters/jive-studio/blob/main/docs/RECOGNITION-BENCHMARK.md) defines the scoring rules and their limitations.

### Tagged editor checks

Compile the restart check and run it on the generated pair without speech recognition:

```sh
go test -c -tags joinstudy -o "$work/joins" ./internal/desktop
(cd "$work/pair" && "$work/joins" -test.run '^TestScriptedRestart$' -test.v)
```

### Optional historical checks

These checks require specific external inputs. Neither the original episode recordings nor the complete prepared dialogue corpus is included in a clean checkout. The historical join cue table and full-dialogue extractor are in the private study history.

- `TestJoinStudy` uses the `joinstudy` binary above. Supply one row per episode on standard input: episode number, three cue positions in milliseconds (in the order of the recordings in the test), then a status label. Its working directory must contain the corresponding processed FLAC recordings. It checks the retained audio around each join without a window, playback device or recogniser.
- `TestCountIn` uses the `crispasr` build tag with `JIVE_STUDIO_RECORDINGS` set to the directory of the original processed recordings. It checks source-time selection for each locally installed catalogue model.
- `TestCutSafety` uses the `cutsafety` build tag and `JIVE_STUDIO_CORPUS` for the external prepared corpus. `CUT_STUDY=reserved` covers Map Task dialogues q3 to q8. `CUT_STUDY=dev` covers q1 and q2, and also requires `JIVE_STUDIO_RECORDINGS` and `EP98_SESSION` for the original private development recordings and saved session identifier. Store its three transcript JSON files (`0.json`, `1.json` and `2.json`) under `sessions/$EP98_SESSION/` inside the corpus directory.

The cut safety input contains the v2.2 annotation archive at `worddata/map.zip`, the full microphone WAVs at `events/<dialogue>.<g|f>.wav`, and the matching saved Cohere transcript JSON at each WAV path plus `.cohere.json`. The public word timing benchmark above supplies the annotation archive and checksummed short samples, not the full dialogues or their recognition results. Use the original full-dialogue extraction and saved results to reproduce the study. Once those inputs are available, run:

```sh
go test -tags cutsafety ./internal/desktop -run '^TestCutSafety$' -v
```

Set `CUT_STUDY` and `JIVE_STUDIO_CORPUS` as described above before invoking the test. The development comparison needs its additional inputs. An unavailable input or model can cause a check to skip, rather than pass.

When verification finishes, remove only the temporary directory you created for the checks.

## Find the engineering records

The [engineering index](https://github.com/linuxmatters/jive-studio/blob/main/docs/README.md) links to the brief, technical design, decisions and recognition benchmark. Use the [manual](https://github.com/linuxmatters/jive-studio/wiki) for the current controls.

Edit the manual in `wiki/` in the source repository. Update [Home](https://github.com/linuxmatters/jive-studio/wiki) and the [sidebar](https://github.com/linuxmatters/jive-studio/wiki/_Sidebar) when you add or rename a page. Use relative links so a checkout remains usable offline. See [Releases](https://github.com/linuxmatters/jive-studio/wiki/Releases) for publication checks.
