# Speech edit and lossless export

20 December 2026. The desktop opened three processed episode 98 recordings,
saved ten reversible edits and exported the reopened project. Both formats
matched an independent reconstruction at every sample. The next check is
to listen to the joins, especially the overlap 12.10 seconds into the edit.
This is a scripted trial, not a producer's choice of what to remove.

## Trial scope and criteria

The purpose was to complete a speech edit through the existing desktop,
save it, reopen without inference and export it. The trial used only
the processed episode 98 trio and a mixed-rate pair with different names
and no spoken count-in. No raw recordings or producer sessions were
edited. The trial excluded music placement, recording, mastering,
publishing, codec and resampler settings in the interface, and automatic
editorial decisions.

The fixed acceptance criteria were exact output length, no cumulative
shift, no contribution from the muted voice within its mute and identical
decoded samples from FLAC and WAV. The sample prediction had to be
independent of Studio's renderer. These checks had to pass after moving
and reopening the project, and again after restoring one edit without
losing the others. A five- to ten-minute passage with ten scripted
actions and a full episode render tested the same editor and exporter.
The unedited control used the same aligned tracks and programme bounds.

The local recogniser comparison was a separate check for lost neighbours,
unexpected survivors and shifts of retained speech. Overlaps, baseline
recognition misses and ambiguous matches had to be counted separately.
Neither matching words nor sample agreement established producer
acceptance.

## Review the trial project

For current Studio usage, see [Edit the conversation](../../wiki/Edit-the-Conversation.md)
and [Preview and export](../../wiki/Preview-and-Export.md). The controls
below describe the speech trial.

Open the private `Edit.jive` project, not the original recordings. Keep
the three FLACs in the folder above it. The two mixes are `Unedited.flac`
and `Edit.flac`, with corresponding WAVs. Copy the project before trying
changes if you want to keep the scripted decisions. Studio saves as you edit.

- In either layout, preview a marker with Enter. For a restart, use
  Shift+Enter for the other attempt. **Cut first** and **Cut second**
  remove only the indicated attempt. A hesitation or repetition offers
  **Cut**. No suggestion changes the audio by itself.
- Use **Mute** to remove one microphone in an overlap without moving
  the others. For a longer interruption, select several turns and press
  Delete. Confirm **Cut all voices** if the range includes unselected
  timed speech. A waveform selection already includes every microphone.
- Use Enter to check a join. **Restore** reverses one decision after
  reopening. Ctrl+Z and Ctrl+Shift+Z step through this session's audio
  edits and text corrections. Correct one timed word at a time. The
  original words and times remain available to the analysis.
- Ctrl+S writes the project. Ctrl+E renders the current decisions to
  both formats. A change during export applies to the next render.

A [project](../../internal/review/project.go) includes relative paths,
SHA-256 hashes, words, sound levels, corrections, sync points, Start, End,
cuts and mutes. It does not contain recordings. Opening the recordings
again uses the preparation cache, not subsequent changes to a named project.
Tests moved the project and sources away from the cache, rejected missing
and changed recordings and preserved the last good project on a failed save.

## What determines a sample

[Statigo](statigo-audio.md) decodes local mono and stereo FLAC or PCM WAV
in process. Studio averages stereo channels. It accepts 16-, 24- and
32-bit integer WAV and 32-bit float WAV. This trial used the embedded
v8.1.3.0 archive. [Current builds](delivery.md#bindings-only-delivery)
use the default archive with matching bindings and headers. The linked
`AVVersionInfo` probe reported `n8.1.3`.

[Standalone SoXR](resampler.md) makes 16 kHz recognition input, 44.1 kHz
sound measurements and 22.05 kHz playback. The master uses the highest
recording rate. Convert whole tracks before cutting. At equal rates leave
the original rate alone. Never render from the preview.

Store half-open ranges in frames at 22,050 Hz. Round absolute positions
to the nearest sample, halfway away from zero. For each microphone,
convert the common origin and its cue separately, then subtract. The
final playback boundary maps to the actual end of the recording, including
a partial frame. Converting a rounded length back can lose a sample.

The [shared plan](../../internal/render/plan.go) skips time for a cut and
omits only the named voice for a mute. Apply the existing 11-frame
playback ramp on retained samples either side of a jump. This is 22
samples at 44.1 kHz and 24 at 48 kHz. A mute does not start a new ramp.

The [exporter](../../internal/render/export.go) sums the voices in float64.
Keep unity gain unless a peak would exceed signed 24-bit range. Then use
one constant reduction for the whole programme. Round once and encode
the same mono samples twice. This protects sample peaks, not intersample
peaks. It is not loudness mastering. Preview uses its own playback level.

## Controlled checks

- A [48 kHz fixture](../../internal/render/export_test.go) with two
  different signals put the source cues at samples 1,199 and 662. The
  required delay was 537 samples, not 538. Hand-selected sample slices
  predicted all 485,764 samples after adjacent cuts, a mute, a late cut
  and bounds in silence. Both formats matched before and after reopening,
  then matched the new prediction after restoring the mute.
- Two simultaneous full-scale signals needed half gain. Both files
  retained sample 44,237. A separate 1,000-sample recording exposed the
  end-rounding fault. After the fix its last impulse survived an explicit
  End and disappeared when muted to the end of that microphone.
- The [mixed-rate pair](prepared-pair.md) had no spoken count-in. Set
  the two clap points at playback frames 27,563 and 46,305. Compare
  eight non-sequential one-second reads after the gap with sequential
  playback. Repeat after cutting 20 to 21 seconds. All 16 reads matched
  byte for byte. Studio seeks in decoded audio, not by container timestamp.
  Both formats decoded to 2,980,800 samples before the cut and 2,932,800
  after at 48 kHz. Samples outside the cut and ramps matched exactly.
- In the desktop, a mute changed 13,230 of 68,355 preview frames without
  shortening playback. A cut reduced 97,020 frames to 83,790 and ramped
  22 retained frames. Restore recovered both originals. A text correction
  survived immediate close and reopen. Undo and Redo kept it separate
  from the audio cut.

## Episode 98

Use fresh copies of only the three Jive Vocals outputs. Preparation found
5,708 words and 80 markers. The suggested cues for Mark, Martin and Popey
were 64.700, 64.760 and 64.660 seconds. The 44.1 kHz delays were 2,646,
0 and 4,410 samples. SHA-256 checks before and after matched the processed
originals and the existing session files.

The script called the desktop handlers with Start at 113 seconds and End
at 650 seconds, a passage of 8 minutes 57 seconds. Times below are on the
aligned source clock, not the edited clock. The phone selection covered
42 transcript rows. The last two cuts used waveform selections.

| Action | Source ranges in seconds |
| --- | --- |
| Cut first attempt | 115.65 to 117.33 |
| Mute Martin only | 123.79 to 124.35 and 126.37 to 127.31 |
| Cut hesitation | 125.59 to 126.16 |
| Cut repetitions | 206.34 to 206.63, 222.43 to 222.61 and 523.15 to 523.44 |
| Cut interruption | 263.75 to 390.95 |
| Shorten pauses | 587.90 to 588.90 and 591.55 to 592.55 |

Undo left nine decisions. Redo restored all ten. After rendering the
passage, set End to 2,171 seconds and reopen. For the baseline remove
only the decisions in memory. Keep the same bounds and cues. Eight
shared cuts removed 132.210 seconds. The two mutes removed no time.

| Output pair | Duration | Samples per file | Gain | Seconds to write both |
| --- | ---: | ---: | ---: | ---: |
| Edited passage | 6:44.790 | 17,851,240 | 0.905869 | 1.785 |
| Full trial without edits | 34:18.000 | 90,757,800 | 0.743578 | 3.035 |
| Full trial with edits | 32:05.790 | 84,927,340 | 0.743578 | 3.072 |

An independent check decoded inputs and outputs with libsndfile 1.2.2.
It summed the padded sources, subtracted muted intervals, masked the
cuts, applied the retained ramps and calculated the gain without using
Studio's renderer. All 387,072,760 sample comparisons matched. The full
mixes ranged from -7,703,897 to 8,388,607 and the passage from -6,106,919
to 8,388,607. Each file reached the positive limit once with no clipped
samples. A second run produced six byte-identical files.

## What the recogniser heard

Use the [same local model and settings](prepared-compute.md) on both FLACs.
The recogniser returned 5,454 words before and 5,175 after. Of the source
words, 169 were outside the bounds and three crossed an edge. The
[scorer](https://github.com/linuxmatters/jive-studio/blob/62933a088ec43ba0057b007c052fae5db675cbae/experiments/exportstudy/README.md) requires a unique match
within 750 ms. It excludes baseline misses and ambiguous matches before
counting losses or unexpected survivors. Neighbours and partners are
subsets of retained words. The scorer requires sync and explicit Start
and End. It assumes a speech-only edit and does not account for music
or time inserted by the arrangement.

| Source group | Words | Baseline missed / ambiguous | Edited ambiguous | Missing or unexpectedly present | Start error over 100 ms |
| --- | ---: | ---: | ---: | ---: | ---: |
| Retained, alone | 5,098 | 24 / 233 | 2 of 4,841 | 12 of 4,839 | 4 of 4,827 |
| Retained, overlapping | 103 | 31 / 6 | 0 of 66 | 3 of 66 | 1 of 63 |
| Neighbour, alone | 15 | 1 / 3 | 0 of 11 | 0 of 11 | 0 of 11 |
| Neighbour, overlapping | 2 | 0 / 0 | 0 of 2 | 1 of 2 | 0 of 1 |
| Other voice during mute | 8 | 8 / 0 | None eligible | None eligible | None eligible |
| Cut, alone | 326 | 63 / 18 | 0 of 245 | 0 of 245 | Not applicable |
| Cut, overlapping | 6 | 1 / 1 | 0 of 4 | 0 of 4 | Not applicable |
| Muted, overlapping | 3 | 0 / 0 | 0 of 3 | 0 of 3 | Not applicable |

Of 4,905 comparable retained words, 4,890 matched. Five of those starts
moved by more than 100 ms from the predicted shift. No distinctive cut
word survived among the 52 comparable examples out of 65. The baseline
missed 13. Neither of two distinctive muted words survived.

The unmatched neighbour starts at 127.35 seconds on the aligned clock,
40 ms after the second mute. The baseline already missed all eight partner
words. Recognition therefore cannot confirm whether the quieter voice
was audible. The sample comparison tests the mix, not intelligibility or
how natural a join sounds. No listening results or editing times came
from this trial. The blind exercise and warning policy did not change.

## Cost and reproduction

Run this historical protocol from [revision 62933a0](https://github.com/linuxmatters/jive-studio/tree/62933a0) in a disposable checkout. The export comparison tool has been retired.

Linux x86-64, Ryzen AI Max+ 395, Radeon 8060S with RADV Vulkan,
CrispASR 0.8.61, Cohere Transcribe 2 2B Q8_0, eight threads. Fresh
preparation through project save took 89.91 seconds for the episode
and 4.81 seconds for the pair. Peak resident memory was 2,363,772 and
2,364,312 KiB respectively. The desktop trial took 2.64 seconds to
reopen and prepare waveforms. Its peak was 3,757,016 KiB across the
three renders. Both mix transcriptions together took 84.39 seconds
including the helper build, with 62.83 seconds of inference and a peak
of 2,363,536 KiB. These are process measurements, not total GPU memory.

I built the Nix package from a clean copy of the working files. Under
Xvfb the installed binary opened a moved project from `/` with
`PATH=/nonexistent`, no development shell and no models. Ctrl+S preserved
the project byte for byte. Ctrl+E produced the expected 62.100 seconds.
For a fresh import I kept the development tools but removed every
directory providing `ffmpeg` or `ffprobe` from the search path. Studio
transcribed 77 and 90 words. Manually placing the two cues gave 51 more
output samples than the exact scripted points. Each pair of files decoded
identically. Both runs preserved the source hashes. Finally I opened a
copy of the episode 98 project in the installed desktop with the same
empty search path. Ctrl+E reproduced both scripted full edit files byte
for byte. The project contents did not change.

From the development shell, run the controlled tests and score the private
trial. The local Go overlay drives the same desktop handlers and writes a
new trial directory each time. It needs the prepared source project. The
second command group reruns recognition in a new directory.

```sh
umask 077
go test ./internal/review ./internal/render ./experiments/guigui
D="$PWD/renders/export-3bMJDQRr"
go test -overlay="$D/trial.json" -c -o "$D/replay" ./experiments/guigui
env D="$D/soxr" PATH=/nonexistent "$D/replay" -test.run '^TestRealEdit$' -test.v

T="$D/soxr/episode/trial-3748828409"
out=$(mktemp -d "$T/recheck-XXXXXXXX")
bash experiments/transcription/prepare.sh "$out" "$T/Unedited.flac" "$T/Edit.flac"
go run ./experiments/exportstudy "$T/Edit.jive" "$out/0.json" "$out/1.json"
```

The overlay, project, recordings, transcripts and mixes stay outside Git.
Initial transcription still needs the development shell, cached Linux
runtime and model. New projects and export pairs need a filesystem that
supports hard links. The renderer holds decoded tracks and output in
memory. I did not test macOS, Windows or another physical computer.
