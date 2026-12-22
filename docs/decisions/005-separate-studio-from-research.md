# Separate Studio from research tools

Agreed 22 December 2026. This describes the target layout, not the
current location of every package.

Keep one application command, `cmd/jive-studio`. Put the editor in
`internal/desktop` and the pause analysis it uses in `internal/review`.
Studio must not import a demo, benchmark or fixture generator. The
recogniser still runs as a second process of the same executable.

The [desktop prototype](../research/guigui.md) became the editor.
Its old directory name now suggests that it is safe to delete.
Conversely, the presence of a command under `cmd/` suggests that
we distribute and support it. Only Studio fits that description.

Keep a development tool under `tools/` when a current check needs it.
The synthetic microphone pair and reference transcriber check the
packaged worker. The word benchmark and its labelled inputs check
recognition and word timings. These tools may import Studio packages,
not the other way round. Keep generated data outside the checkout.

Do not move the whole experiments tree under another name. Retire
completed studies with no current consumer. Keep their findings and
point historical instructions at the revision that ran them. Git can
recover source code, not ignored recordings, models or listening answers.

This decision changes package ownership, not the editor's behaviour.
It does not select a permanent toolkit, enable automatic editing or
change the project format. See the [package boundaries](../DESIGN.md#application-and-verification-tools).
