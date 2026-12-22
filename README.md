<p align="center">
  <a href="wiki/Home.md"><picture><source media="(prefers-color-scheme: dark)" srcset="pages/hero-dark.svg"><img src="pages/hero-light.svg" alt="Jive Studio: Edit a multi-presenter podcast through its transcript."></picture></a>
</p>

<!-- tailor:social-links:start -->
<p align="center">
  <a href="https://bsky.app/profile/wimpys.world">Bluesky</a> ·
  <a href="https://wimpysworld.social/@martin">Mastodon</a> ·
  <a href="https://linkedin.com/in/martinwimpress">LinkedIn</a>
</p>
<!-- tailor:social-links:end -->

<!-- tailor:social-community:start -->
<p align="center"><a href="https://t.me/joinchat/Plfd07auVLayNLBD">Join the Linux Matters community on Telegram</a></p>
<!-- tailor:social-community:end -->

Jive Studio is a desktop editor for podcasts recorded with one microphone per presenter.
If someone coughs while another person is talking, select the cough on the waveform
and mute just that microphone. To remove a false start, select the words in the
transcript and cut across all microphones. Everyone stays in sync.

We built Studio for [Linux Matters](https://linuxmatters.sh/). You can use it for
your own show, from the first transcript to the finished audio, video and publication
drafts. Studio works locally and leaves the original recordings untouched.

## Features

- **Show:** Reuse artwork, intro music, bumpers and templates across episodes.
- **Edit:** Transcribe English speech locally, follow the conversation on aligned
  waveforms and correct a name without changing the audio.
- **Order:** Name chapters, place adverts and listen to the next voice come in
  over the music. Adjust the timing without cutting the original tracks.
- **Export:** Check the mix, cover and tags. Create audio, video, captions and
  a Markdown transcript. Prepare Show Notes and a video description with chapter times.

<!-- tailor:social-stats:start -->
<!-- tailor:social-stats:end -->

## Install

Studio is in development. We have tested the desktop on Linux x86-64.
There are no published packages yet.

With Nix and Just installed, try Studio from the repository root:

```sh
just run
```

To install the desktop application from the checkout, use `nix profile add .`.
See [Getting started](wiki/Getting-Started.md) for system requirements and model downloads.

Planned packages: Debian and Ubuntu, Fedora and openSUSE, Arch Linux,
macOS via Homebrew, and Nix and NixOS.

<!-- tailor:social-sponsors:start -->
<p align="center"><a href="https://github.com/sponsors/flexiondotorg">Support development on GitHub Sponsors</a></p>
<!-- tailor:social-sponsors:end -->

## Quick start

1. Drop two or more FLAC or WAV recordings into Studio, one per presenter.
   Choose **Download and use** if Studio asks for a transcription model.
2. In **Edit**, find a count-in or another spoken cue shared by all the recordings.
   Right-click the matching word on each microphone and choose **Set sync for** that presenter.
3. Choose **Save**. Studio creates a `.jive` project beside the first recording.
4. Select a few words from one presenter. Choose **Mute**, listen with **Review**,
   then choose **Restore** to bring the voice back.
5. Open **Export** to inspect the filenames and preview the programme.
   For the full audio mix, untick MP4, choose **Preview** and press **Play**.

Returning to an episode? Open the saved `.jive` project rather than importing
the recordings again. You do not need a model or a network connection to resume editing.

## Documentation

- [Studio manual](wiki/Home.md) and [your first episode](wiki/Getting-Started.md)
- [Save and hand over a project](wiki/Project-Handover.md)
- [Preview and export](wiki/Preview-and-Export.md) and [prepare publication text](wiki/Publication-Text.md)
- [Development and testing](wiki/Development.md) and [engineering documentation](docs/README.md)

## Support and contributing

See the [support guide](SUPPORT.md) and [contributing guide](CONTRIBUTING.md).
Use a synthetic example when reporting a problem. Keep private audio and transcripts out of issues.

<!-- tailor:social-stars:start -->
<!-- tailor:social-stars:end -->

<!-- tailor:social-contributors:start -->
<!-- tailor:social-contributors:end -->

<!-- tailor:social-footer:start -->
<p align="center"><a href="https://tailor.wimpys.world">Fitted by Tailor</a></p>
<!-- tailor:social-footer:end -->
