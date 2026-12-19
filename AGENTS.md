# Jive Studio

Jive Studio is a private Linux Matters project for editing multi-presenter podcasts through the transcript.

## Architecture notes

- Treat the assessment in `docs/DESIGN.md` as a proposal, not a specification.
  During discovery, discuss and document the design. Keep experiments disposable.
- Treat separate presenter tracks and stings as one conversation. Preserve the source recordings when applying edits.
- Prefer a clear default over another switch.
- Leave recording, the user interface toolkit, speech recognition and Vocals integration open until the project records a decision.
  Use `../jive-vocals` and `../jive-visualiser` as references, not dependencies.
- Put findings in `docs/research/` and agreed decisions in `docs/decisions/`. Create each directory when first needed.
  Use the Linear project `Jive Studio` only to track work.

## Gotchas

- Keep `main.version` in the `jive-studio` entry point so builds can set it with `-X main.version`.
  Use `dev` when unset. Keep the `v` prefix on Git tags, not in `--version` output.
- When this file and the code disagree, follow the code and report the difference.

## Security and secrets

Keep private recordings, generated media and models out of Git.
