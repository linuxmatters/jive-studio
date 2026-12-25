# Jive Studio

Jive Studio is a Linux Matters project for editing multi-presenter podcasts through the transcript.

## Build and test

- From the repository root, run `just build` for the desktop binary only (`bin/jive-studio`).
  The Nix development shell supplies speech recognition. Use `just run` to build and launch the same binary.
  Use `just clean` to remove the local binary without touching release packages or user data.
- Rehearse packaging in a disposable checkout. Reserve `build/` for intermediate files, `artifacts/` for packages and `dist/` for GoReleaser output.
- Monitor host CPU, memory and free disk space during builds and checks.
  Use a temporary directory outside the checkout for each task.
  Afterwards, remove only the temporary files, packages, checkouts and virtual machines you created for those checks.
- Do not download model weights during builds, in Just recipes or tests, or at startup.
  Download only through Studio's **Download and use** action or an explicit, isolated CI model check.
- Keep downloaded models outside the checkout. Studio stores them under `jive-studio/models/` in the user configuration directory.
  Leave `JIVE_STUDIO_ROOT` unset unless a check needs isolation. For isolation, set it to the temporary directory's absolute path.

## Architecture notes

- Read `docs/DESIGN.md` before you change the interface, and `docs/ARCHITECTURE.md` before you change the code behind it.
  When a document conflicts with the code, report the difference.
- Put each fact in one place, and update it there when a change makes it wrong:
  - `README.md`: the introduction.
  - `wiki/`, from `wiki/Home.md`: what a producer does.
  - `wiki/Development.md` and `wiki/Releases.md`: repeatable checks.
  - `docs/DESIGN.md`: purpose, interface rules and open questions.
  - `docs/ARCHITECTURE.md`: rules that the code must keep.
  - A README beside the code: licences and sources, such as `internal/language` and `tools/wordbench`.
- Write documents about how Studio works now, as short instructions.
  Give a reason only when the code cannot show it and someone could undo the choice by mistake.
  Leave dates, trial figures, rejected options and old bugs to commit messages. Put proposals in Linear.
- Track work and producer acceptance in the Linear project `Jive Studio`, not in per-task proposal or goal files.
  Summarise the result, platform, commit and remaining checks on the relevant issue.
- Keep the production editor in `internal/desktop` and shared review analysis in `internal/review`.
  Check consumers before removing code. Studio must not import development tools.
  To isolate desktop transcription, launch the same Studio executable as a child process with the private `--studio-worker` flag.
  Keep `tools/transcribe/prepare.sh` for offline transcription research.
- Treat separate presenter tracks and stings as one conversation. Preserve the source recordings when applying edits.
- Prefer a clear default over another switch.
- Do not add recording or Jive Vocals to Studio. Both belong in separate applications, and Studio accepts finished tracks.
- Leave the user interface toolkit and speech recognition open until the project records a decision.
- For media work, start by reading the Go implementations in `../jive-encoder`, `../jive-visualiser` and `../jive-vocals`.
  Use only the [ffmpeg-statigo Go bindings](docs/ARCHITECTURE.md#statigo-media-integration) for FFmpeg work.
  Do not run `ffmpeg`, `ffprobe`, `lame` or other media commands, even in tests or packaging.

## Editor changes

- Change one interaction at a time. Start with the producer's task, the reported problem and the expected behaviour.
  Compare with the rules in `docs/DESIGN.md`.
- Keep the transcript central and waveforms visible. Prefer existing Guigui widgets.
  Keep common desktop shortcuts. Do not add Vim bindings or permanent controls for experiments.
- Compare the task before and after in the horizontal layout of a prepared project, not just the demo.
  Use the same material and starting state at 940 × 560, 1150 × 760 and 1640 × 940.
  For example, select overlapping speech, mute one voice, preview and restore without losing your place.
- Report engineering checks separately from Martin's acceptance. Until Martin reviews the interaction, mark it unreviewed.
  Continue unrelated work, but wait for acceptance before building on the change.

## Gotchas

- Keep `main.version` in the `jive-studio` entry point so builds can set it with `-X main.version`.
  Use `dev` when unset. Keep the `v` prefix on Git tags, not in `--version` output.

## Security and secrets

Keep private recordings, generated media, models, transcripts, listening answers and episode screenshots out of Git and Linear.
Keep private trial details and tracker references out of the README and producer guide.
