# Jive Studio

Jive Studio is a private Linux Matters project for editing multi-presenter podcasts through the transcript.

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

- Start design work with `docs/BRIEF.md`. Follow the brief for agreed intent and the code for current behaviour.
  When this file or the brief conflicts with the code, report the difference rather than rewriting the brief.
- When a discussion changes our understanding, update the relevant sections in place before handover.
  Keep `README.md` as the introduction. Update the producer guide in `wiki/` starting from `wiki/Home.md`.
  Use `docs/README.md` as the engineering index.
  Put lasting product conclusions, workflows and open questions in `docs/BRIEF.md`.
  Put technical conclusions, proposals and trade-offs in `docs/DESIGN.md`.
  Record only agreed decisions in `docs/decisions/`. Link to them from the brief or design rather than repeating them.
- Keep the public recognition benchmark procedure, attribution, licence and scoring rules in `docs/RECOGNITION-BENCHMARK.md`.
  Put repeatable development checks in `wiki/Development.md` and release checks in `wiki/Releases.md`.
  Leave superseded assessments and obsolete research protocols in private Git history, not in the working tree.
- Track work and producer acceptance in the Linear project `Jive Studio`, not in per-task proposal or goal files.
  Summarise the result, platform, commit and remaining checks on the relevant issue.
- Keep the production editor in `internal/desktop` and shared review analysis in `internal/review`.
  Check consumers before removing code. Studio must not import development tools.
  To isolate desktop transcription, launch the same Studio executable as a child process with the private `--studio-worker` flag.
  Keep `tools/transcribe/prepare.sh` for offline transcription research.
- Treat separate presenter tracks and stings as one conversation. Preserve the source recordings when applying edits.
- Prefer a clear default over another switch.
- Leave recording, the user interface toolkit, speech recognition and Vocals integration open until the project records a decision.
  Use `../jive-vocals` as a reference, not a dependency.
- For media work, start by reading and reusing the Go implementations in `../jive-encoder` and `../jive-visualiser`.
  Adapt the code in Studio without adding dependencies on the sibling repositories.
  Use only the [ffmpeg-statigo Go bindings](docs/decisions/004-use-statigo-for-all-media.md) for FFmpeg work.
  Do not run `ffmpeg`, `ffprobe`, `lame` or other media commands, even in tests or packaging.

## Editor changes

- Change one interaction at a time. Start with the producer's task, the reported problem and the expected behaviour.
  Compare with the reviewed interactions and later agreed changes in `docs/DESIGN.md`.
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
