# Jive Studio

Jive Studio is a private Linux Matters project for editing multi-presenter podcasts through the transcript.

## Architecture notes

- Start design work with `docs/BRIEF.md`. Consult the relevant proposals in `docs/DESIGN.md`.
  Where they differ, follow the brief.
- When a discussion changes our understanding, update the relevant sections in place before handover.
  Update `docs/BRIEF.md` for product direction, workflows and open questions.
  Update `docs/DESIGN.md` for technical proposals and trade-offs. Preserve the original assessment as context.
- Put findings in `docs/research/` and only agreed decisions in `docs/decisions/`. Create each directory when first needed.
  Link to the relevant evidence and decisions from the brief or design rather than repeating them.
  Use the Linear project `Jive Studio` only to track work.
- Keep discovery experiments disposable.
- Treat separate presenter tracks and stings as one conversation. Preserve the source recordings when applying edits.
- Prefer a clear default over another switch.
- Leave recording, the user interface toolkit, speech recognition and Vocals integration open until the project records a decision.
  Use `../jive-vocals` and `../jive-visualiser` as references, not dependencies.

## Gotchas

- Keep `main.version` in the `jive-studio` entry point so builds can set it with `-X main.version`.
  Use `dev` when unset. Keep the `v` prefix on Git tags, not in `--version` output.
- When this file and the code disagree, follow the code and report the difference.

## Security and secrets

Keep private recordings, generated media and models out of Git.
