# Jive Studio

Jive Studio is a private Linux Matters project for editing multi-presenter podcasts through the transcript.

## Architecture notes

- Start design work with `docs/BRIEF.md`. Follow the brief for agreed intent and the code for current behaviour.
  Report conflicts rather than rewriting the brief to match the code.
- When a discussion changes our understanding, update the relevant sections in place before handover.
  Update `docs/BRIEF.md` for product direction, workflows and open questions.
  Update `docs/DESIGN.md` for technical design, proposals and trade-offs. Preserve the original assessment as context.
- Record findings in `docs/research/`. Update the existing study when a result changes the conclusion.
  Put only agreed decisions in `docs/decisions/`.
  Link to the relevant evidence and decisions from the brief or design rather than repeating them.
- Track work and producer acceptance in the Linear project `Jive Studio`, not in per-task proposal or goal files.
- Check consumers before removing experiments. Studio imports `experiments/guigui` and preparation runs `experiments/transcription/prepare.sh`.
- Treat separate presenter tracks and stings as one conversation. Preserve the source recordings when applying edits.
- Prefer a clear default over another switch.
- Leave recording, the user interface toolkit, speech recognition and Vocals integration open until the project records a decision.
  Use `../jive-vocals` and `../jive-visualiser` as references, not dependencies.

## Editor changes

- Change one interaction at a time. Start with the producer's task, the reported problem and the expected behaviour.
  Compare with the reviewed interactions and later agreed changes in `docs/research/guigui.md`.
- Keep the transcript central and waveforms visible. Prefer existing Guigui widgets.
  Keep common desktop shortcuts. Do not add Vim bindings or permanent controls for experiments.
- Compare the task before and after in a prepared project, not just the demo.
  Use the same material and starting state at matching small and normal window sizes throughout.
  Before removing Vertical, record a baseline for both layouts. Compare the horizontal layout with its baseline at each stage.
  After removal, check only the horizontal layout at both sizes.
  For example, select overlapping speech, mute one voice, preview and restore without losing your place.
- Report engineering checks separately from Martin's acceptance. Until Martin reviews the interaction, mark it unreviewed.
  Continue unrelated work, but wait for acceptance before building on the change.

## Gotchas

- Keep `main.version` in the `jive-studio` entry point so builds can set it with `-X main.version`.
  Use `dev` when unset. Keep the `v` prefix on Git tags, not in `--version` output.

## Security and secrets

Keep private recordings, generated media, models, transcripts, listening answers and episode screenshots out of Git and Linear.
