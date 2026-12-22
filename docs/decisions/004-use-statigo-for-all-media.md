# Reuse Encoder and Visualiser through the Statigo Go bindings

Agreed 22 December 2026. This is the target architecture, not a report
that the migration has finished.

Start with the Go implementations in **Jive Encoder** and **Jive
Visualiser**. Adapt their working code to Studio. Use the
`github.com/linuxmatters/ffmpeg-statigo` Go bindings for every FFmpeg
operation, from reading a recording to inspecting and playing the export.
Keep the existing Go mixer, artwork and text code and native SoXR.

Do not invoke `ffmpeg`, `ffprobe`, `lame` or another command-line media
tool. This includes tests, probes, conversion, verification and fallback
paths. Do not build, download or bundle those programs for Studio.
Statigo's own command-line downloads are not the Go bindings. An encoder
such as `libmp3lame` linked into Statigo is not a separate executable.

This decision concerns media processing. It does not remove the isolated
CrispASR recogniser, the model downloader or the desktop file chooser.
Do not move command-line media work into a helper.

The sibling projects' Go packages are internal to their modules. Adapt
the necessary source and tests with attribution and licence notices.
Do not import across repositories, require adjacent checkouts, run their
commands, or retire either tool.

This supersedes the separate FFmpeg tools described in the original
[delivery study](../research/delivery.md#reuse-the-export-code) and the
first packaging attempt. A missing binding or codec is a gap to demonstrate
and resolve, not a reason to introduce another executable. The exact
Statigo profile and revision remain subject to [native verification](../DESIGN.md#statigo-media-integration).
