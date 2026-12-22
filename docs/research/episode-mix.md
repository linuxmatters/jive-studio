# Mixing a complete episode from the transcript

The 20 December 2026 desktop trial produced matching mono and stereo
masters from a full episode and a mixed-rate pair. That trial used
processed voices and generated music. The later check below used the
approved show masters.

For current instructions, see [Order the programme](../../wiki/Order-the-Programme.md).
The proposals and results here describe the revisions under review.

The breaks are timing tests, not suggested edits. One deliberately splits
a sentence between words. The tests establish which samples play, not
whether a transition sounds natural.

## Running order and adverts

### Explaining a transition in Order

22 December 2026, `0ded105`. Keep **Order** for programme decisions and
**Clips** for reusable assets. A silent segment, an advert and a chapter
title are part of the programme even without a music assignment.

In the [current panel](https://github.com/linuxmatters/jive-studio/blob/cd1ce8b32f1a9671243dcded8a8bb9abb6b3a7cf/experiments/guigui/music_panel.go), Segment 2
showed three unrelated clocks at once. The recording marker was
`15:23.640`. The voice entered `00:02.120` into Bumper 1. The disabled
**Move to 01:04.600** referred to the current Edit position. None was
the chapter time of about `10:07` in the finished programme.

**Proposed reading order:**

1. List the programme in listening order on the left. Label the time
   column **In mix**. Use chapter starts, not source anchors or voice
   offsets. Keep adverts distinct from numbered segments. Use **Show in
   Edit** for source navigation. Put move and remove in **Marker**.
   Explain the move target in source time only when relevant.
2. Show the selected segment and editable chapter title once. Remove the
   redundant Running order heading, repeated profile name and footer
   instructions. Keep playback and history together in the top bar.
3. Above the waveforms, describe what happens **before the bumper**.
   Show the current gap treatment and any sound kept for review together.
   A shared advert plays in full before the bumper. Do not use the
   incoming voice handle to change the outgoing boundary.
4. Use a shared ruler with zero at **Clip start** and seconds on either
   side. Name the upper lane Intro, the chosen bumper, Advert or Outro,
   not Music. Show adjacent speech below. Distinguish clip start, clip
   end, the draggable voice entry point and the overlapping tail.
5. Below the waveforms, show **Voice entry point** with the offset into
   the clip and the overlap. On the copy, Bumper 1 lasted 4.185 s.
   Speech at 2.120 s left 2.065 s of overlap. Choosing Clip end moved
   the voice to 4.185 s. Undo returned it to 2.120 s. Neither an advert
   nor an outro needs an incoming cue. Show the last words by the outro.

| Existing control | Proposed interaction and effect |
| --- | --- |
| Default sting | Remove the permanent control. It came from reusable music in `7c21ebe`, not a requirement to set up every programme. Preserve saved inheritance. |
| Use default | Offer only when a shared assignment exists and the producer can return to it. Never change other segments when overriding one. |
| Intro, Outro and bumper buttons | Label the assigned clip. Use the lane menu for the available bumpers, choosing a file, replacing or detaching. Retain file drops and reuse from a project. |
| Detach clip | Remove the assignment but keep the marker. Do not silently reattach inherited music. |
| Remove marker | Remove the marker and its assignment, not the speech. Keep this out of playback controls. |
| Join ends | **After previous segment** places a new bumper at the outgoing end after protected audio and any full advert. |
| Restore gap | Show the actual previous treatment, **Original gap** or a legacy **Shortened gap**. Restore it without adding another cut. |
| Clip end | For overlap, **Start voice at clip end** changes timing. For automatic end, **Confirm clip end** changes only the warning. For confirmed end, show the state without another confirmation action. |

On the disposable older edit, changing Shortened gap to Join ends changed
the displayed retained interval from 0.12 s to 0.29 s. Restore gap first
returned to Shortened gap, then to Original gap. The figure describes
retained sound, not necessarily silence or the amount removed. Keep
unidentified sounds, quiet replies and music tails. Flag uncertainty
for listening instead of promising a silent join.

Test the three gap states independently of the three voice states. Use
timed captures to check cue dragging, pause, resume and restart through
both sides. Repeat the [decoded comparisons](#linux-checks-for-ww-1091-ww-1095-and-ww-1096)
after earlier cuts, shared adverts, overrides, restored gaps and offline
reopening. Confirm that automatic entries warn in Export but never block
preview or export. Compare the outro, chapters and captions, not just
the first transition. No layout change should retime a saved mix.

### Linux transition checks after 0ded105

The [Order panel](https://github.com/linuxmatters/jive-studio/blob/1f17ed21c91f5e207a31d3ee51aeda082ab84225/experiments/guigui/music_panel.go) now separates
the outgoing gap, the incoming voice and navigation to the recording.
The [programme list](https://github.com/linuxmatters/jive-studio/blob/1f17ed21c91f5e207a31d3ee51aeda082ab84225/experiments/guigui/running_order.go) used the
finished chapter times, 00:00, 10:07 and 18:18, on the prepared copy.
The [clip and marker menus](https://github.com/linuxmatters/jive-studio/blob/1f17ed21c91f5e207a31d3ee51aeda082ab84225/experiments/guigui/order_menu.go)
kept the inherited assignment distinct from an override. Removing a
marker and undoing restored its assignment. Moving a marker across
speech produced a warning. The source recordings did not change.

- At all three review sizes the playhead moved across the join. Two
  paused frames matched at each size. Resume and restart worked.
  Dragging changed the voice offset from 2.120 s to 3.709 s. Undo
  restored the first value. Picking Bumper 2 and then **Use default**
  restored Bumper 1 and its entry, including at a shared advert.
- The older shortened gap retained 0.12 s. **After previous segment**
  retained 0.29 s. The two restore actions returned to the shortened
  and original gaps in turn. Confirming automatic clip ends cleared
  three warnings without changing preview audio, masters, chapters
  or captions. The confirmed state offered no repeat action.
- In the separate shared-advert comparison at 44.1 kHz, the advert
  started at frame 1,670,298. All 132,300 frames preceded the first
  bumper at 1,802,598. The second bumper started at 3,034,298.
  Both matched the original samples. An override left 65,619 frames
  of overlap. A one-second earlier cut advanced the remaining mix by
  exactly 44,100 frames. Restoring the original gap reproduced the
  unshortened control.
- Eight desktop preview streams matched the baseline byte for byte.
  Seven offline handovers reproduced the decoded FLAC. A missing
  override blocked rendering. **Use default** recovered the inherited
  clip. See the [delivery measurements](delivery.md#linux-output-checks-after-0ded105)
  for the full programme, including the outro.

These are Linux engineering checks, not listening acceptance.

### Production review of the joins

22 December 2026. Martin reported a gap before the bumper for segment
two and found he could remove it with a waveform cut. That workaround
changes the transcript edit. He wants Studio to assemble the join.

The completed local reference has two stings with shortening enabled.
The intervals from the preceding cut to the incoming marker are 0.233 s
and 1.153 s in source time. They are **not** measurements of silence in
the mix. The second sting in programme order has a voice entry 2.200 s
into a 3.688 s clip. Do not confuse the second sting with segment two.
The [earlier trial](#shortening-the-gaps) left 9.187 s and 4.416 s
before its bumpers. Those results explain why measuring quiet alone
cannot guarantee a close join. They do not diagnose this export.

Compare the following on copies, against the same retained speech:

1. Start a new sting at the outgoing end, or immediately after the full
   advert at a shared marker. Protect speech, tails and uncertain sounds.
   Show any unresolved interval. Preview it and restore the original gap
   without writing a second cut. Keep old mixes unchanged on open.
2. For an automatic entry, play the complete intro, bumper or sting,
   then start the next voice. Show a non-blocking warning in Export
   naming the affected joins. Explicit **Clip end** clears the warning
   without changing a sample. A manual alignment can start speech sooner.
3. In Order, show the music and adjacent speech on the same clock.
   Move the incoming waveform immediately as the cue moves. For the
   outro show the closing speech instead. Preview from outgoing words
   through incoming speech. Check the shared cue and one override.
4. Repeat after an earlier cut, save, reopen and offline handover.
   Compare rendered frames, decoded audio, chapters and selectable
   captions through the outro. Leave listening acceptance to Martin.

### Linux checks for WW-1091, WW-1095 and WW-1096

22 December 2026. Reopening the saved mix did not move either transition
or the outro. The [delivery checks](delivery.md#linux-production-checks-after-f208b6a)
establish equivalence with the supplied exports. These are engineering
results, not listening approval.

For a known boundary, decode the lossless outputs and count frames from
zero at 44.1 kHz. After a 0.2 s cut the advert began at the outgoing end,
frame 79,380. The sting began at 90,405 and speech resumed at 112,455.
Separate trials preserved an earlier music tail and a quiet reply at
-55 dBFS. A new join now rejects a split through that reply. Muting
part of the last word moved the end to its last retained frame. Muting a
whole interruption removed it from the split check.

For a production comparison, keep passages around both transitions,
add a three-second advert at the first marker and use one shared sting
and one override. The joins kept 12,942 and 21,814 frames for review.
The advert played all 132,300 frames before the first sting.
The preview and decoded stereo export agreed at these boundaries:

| Output at 44.1 kHz | Clip starts | Voice starts |
| --- | ---: | ---: |
| Intro | 0 | 185,600 |
| First sting | 1,802,598 | 1,987,158 |
| Override | 3,034,298 | 3,196,954 |
| Outro | 4,133,196 | No incoming voice |

Automatic and confirmed ends produced identical preview audio, WAV,
FLAC, Markdown, WebVTT and chapter data. Confirmation removed only
the corresponding warning. A manual override at frame 97,037 left
65,619 frames of overlap without moving the shared cue. An earlier
one-second cut moved both joins and the outro by exactly 44,100 frames.
Restoring the gap reproduced the old unshortened mix. After two saves
and reopens under a separate offline configuration, the native samples
still matched the decoded FLAC in all seven trials. A missing override
blocked rendering.

### Profile music

**WW-1078, Linux x86-64:** the four [credited masters](../../internal/profile/CREDITS.md)
totalled 3,964,655 bytes as FLAC. Each decoded to exactly the original
16-bit stereo samples at 44.1 kHz. The intro, two explicit assignments
of Bumper 1, a Bumper 2 override and the full outro survived reopening
with the network blocked. A fresh local profile required activation
before preview. A missing revision prompted repair instead of changing
the music.

The two joins used frame 107,435 of Bumper 1. The override used the end
of Bumper 2 at frame 162,656. The shared advert played all 132,300
frames before the sting. Mono and stereo WAV and FLAC matched the
reference mixes from the original WAVs across all 4,028,717 frames.
These are test entries, not recommended cues. No default has listening
approval. At WW-1078 the producer had to set the voice entry or choose
**Clip end**. The production review above supersedes that requirement.

### Earlier generated clips

On 21 December 2026, the Linux desktop checks used disposable copies of
a prepared 50-second episode 98 excerpt and generated clips. Studio saved
and reopened seven markers before any clip was assigned. With the preamble
folded, the unassigned markers produced byte-identical FLAC and WAV files
to speech alone, each with 2,205,000 frames at 44,100 Hz.

The edit used an intro, a shared sting, an override, two adverts and an
outro. One segment had no sting and one ad break had no recording. An
earlier cut removed 65,268 frames. Moving the override from Segment 2
to Segment 4, undoing and redoing the move, then reopening preserved
the assignments and voice cues. Reusing music copied only the intro,
default sting, outro and their cues.

| Placement | First output frame at 44,100 Hz | Speech resumes |
| --- | ---: | ---: |
| Intro | 0 | 44,100 |
| Standalone advert | 563,158 | 673,408 |
| Shared advert | 979,462 | After the sting starts |
| Shared sting | 1,111,762 | 1,166,888 |
| Default sting | 1,577,018 | 1,632,144 |
| Override | 1,888,364 | 1,936,874 |
| Outro | 2,526,050 | No speech |

Both channel layouts produced 2,614,250 frames. An independent calculation
matched all 35,230,628 decoded channel samples across five pairs of 24-bit
FLAC and WAV files. Moving the project with its media reproduced both
stereo files byte for byte.

The editor played 1,307,125 frames per layout at 22,050 Hz. The shared
preview matched 203,963 frames of the stereo stream starting at frame
445,631 in both window sizes and both waveform layouts. The desktop
exports matched the checked mono and stereo files byte for byte.
These checks establish timing, not whether the transitions sound right.
Martin has not confirmed a listening check with the show's music.

## Episode 98 segment gaps

On 21 December 2026, a copy of the producer's saved edit contained two
assigned bumpers. The [arrangement](../../internal/render/music.go) gave
the same timings to 0.01 s at 22,050 and 44,100 Hz. The word gap runs
from the previous timed word's end to the incoming word. It is not a
measurement of silence.

| Incoming segment | Word gap | Quiet reused | Time before bumper | Voice entry into bumper | Music under speech |
| --- | ---: | ---: | ---: | ---: | ---: |
| Segment 2 | 24.38 s | 0.21 s | 24.17 s | 4.19 s | 0.00 s |
| Segment 3 | 10.71 s | 1.08 s | 9.63 s | 1.89 s | 1.80 s |

Studio searches backwards from the incoming word for uninterrupted quiet.
Brief sounds on one microphone stopped that search at both joins. Studio
inserted extra time to reach the voice cues but kept the earlier gaps.
Neither join produced a Pause suggestion. The original two-second preview
lead-in missed both outgoing lines. These measurements do not identify
the sounds or establish how much quiet to keep.

### Shortening the gaps

On the same day we opened a disposable copy of the saved edit on Linux
x86-64. Loading it kept the original timings. **Shorten gap** changed
only the selected transition. A new segment with an assigned sting uses
this adjustment automatically. **Restore gap** restores the original
timing. The project stores the choice, not another cut.

| Position in the programme | Original (s) | Both gaps shortened (s) |
| --- | ---: | ---: |
| Quiet and other sounds before bumper 2 | 24.170 | 9.187 |
| Bumper 2 / voice entry | 647.043 / 651.228 | 632.061 / 636.246 |
| Quiet and other sounds before bumper 3 | 9.630 | 4.416 |
| Bumper 3 / voice entry | 1164.921 / 1166.810 | 1144.725 / 1146.613 |
| Duration | 1904.107 | 1883.911 |

The [arrangement](../../internal/render/transition.go) checks the
retained microphones in 10 ms blocks. Each microphone must be at least
40 dB below its event threshold, never louder than -70 dBFS. Keep
150 ms on each side and ignore reductions below 100 ms. Protect
preceding markers, music tails and the quiet already in use. Both joins
kept unlabelled sounds and flagged them for review.

We checked Running order at 1150 × 760 and 940 × 560. Preview included
the outgoing words and the incoming speech. The restored playback
windows matched the originals byte for byte. Preview and export agreed
to the frame. Five comparisons of playback with the resampled WAV
gave correlations above 0.99994. Independently decoded FLAC and WAV
matched in mono and stereo. After an earlier one-second cut and reopening,
the shared advert played all 185,600 frames before the sting. These
checks do not establish that either join sounds natural.

## Earlier trial

The following sections record the earlier trial. Version 3 protects
ad breaks and segments without stings from older readers. Studio now
opens projects with missing or changed clips so the producer can repair
the assignments. It still blocks export until the producer fixes them.

## Trial scope and criteria

The original proposal used a regular Linux Matters running order as an
example, not a required template. The producer would mark two segment
breaks after setting Start and End, without opening another audio editor.
Shows with missing roles, no music or a different number of segments
were also in scope. The producer would set a voice entry once for each
intro or sting and reuse it without copying the speech or edits.
The entry is the intended beginning of the incoming voice, not
necessarily the start or end of a fade. Changes to a reusable cue
must not change the arrangement of an earlier episode.

The proposed defaults were mono for voices alone or with mono music,
and stereo when using stereo music. An explicit choice would survive
asset changes and reopening. Changing the channel layout must not move
any cue or change the source recording. The music would remain outside
recognition, microphone sync and automatic speech edits.

The trial required exact predicted sample counts and placement, no lost
or duplicated speech, no cumulative shift and no premature music cutoff.
The controls included known channel signals, short, absent and longer
gaps, a quiet reply, a removed anchor and restoration. Speech-only
reference exports tested compatibility with the renderer at `85c09be`.

The proposed interface check was whether a producer could find a late
voice entry, correct it and hear the result without losing their place.
The proposal called for a comparison of a single music waveform with the
same cue shown only in the transcript, in both layouts, rather than
shipping two display modes. The saved captures and desktop checks are
engineering evidence, not a producer's assessment of this workflow.

Recording, a general mixer, automatic mastering, topic detection,
codec and mastering controls, Jive Encoder and Jive Visualiser
integration and publishing were outside the trial.

## Listen or open a copy

Run these commands from the project root on the trial machine. The private
page contains five comparisons, nine clips and 100 seconds of audio. It
does not need a server. Any notes download locally.

```sh
D="$PWD/renders/episode-mix-GfUbXi6V"
xdg-open "$D/Listen.html"
xdg-open "$D/screens"
```

Studio saves changes automatically. Copy the project beside the original
to keep its relative paths valid. Change `98` to `pair` for the short example.
The steps below describe the trial workflow, not the current controls.

```sh
ep="$D/trial/moved/98"
copy=$(mktemp --suffix=.jive "$ep/Review-XXXXXXXX")
cp "$ep/Stereo.jive" "$copy"
just studio "$copy"
```

Each directory contains `Mono.jive`, `Stereo.jive` and the matching
`.flac` and `.wav` files. The `98/Edited` files have the same speech edits
without music. Keep the adjacent `music/` directory when moving either
project. Studio stores references, not copies of the media.

1. Open **Music**. Select **Intro**, **Default sting** or **Outro**, then
   drop one local FLAC or WAV. Alternatively, drop an earlier `.jive` into
   this panel. This copies the three roles and their cues, not the breaks,
   individual overrides, channel choice, microphones or transcript.
2. Click or drag on the intro or sting to place **Voice entry**. Use
   **Clip end** to wait. **Preview** plays the transition with up to two
   seconds of context on each side. The default sting needs a break to
   preview. An estimate labelled **Suggested** is a starting point.
3. Choose **Done**. Click an incoming word or an exact waveform point.
   Use **+ Break** with a default sting, **Alt+B** (Command+Option+B on
   macOS) or **Add break** in Music. Click **Segment end** to seek.
   The pink waveform seeks without playing or selecting a microphone.
4. To move a break, choose the new point first. Open **Music**, select
   the break and click **Move here**. A different file or cue on that row
   overrides only that break. **Use default** rejoins the shared sting.
   **Remove break** keeps all speech. Undo and Redo cover these choices.
5. Choose **Mono** or **Stereo** beside **Export**. Press Play to hear
   the layout. Clicking the initial choice also saves it. Export writes
   one 24-bit FLAC and PCM WAV pair. A name collision gives the next
   free suffix, not a replacement file.

Compare `screens/98-horizontal.png` and `98-vertical.png` with the
corresponding `-without.png` images. Only the waveform area changed.
The comparison used a private build, not a display preference. The
`-panel` and `-min` images show cue editing and the 940 × 560 window.

## Placement and recovery

The [arrangement](../../internal/render/music.go) keeps three clocks.
The conversation uses 22,050 frames per second relative to sync. A clip
stores its voice entry in native frames. Output counts the retained
speech and any inserted time at the preview or master rate. Convert
absolute positions to the nearest frame, not a series of rounded lengths.
The proposed five-second sting with a 3.5-second cue reused a clear
half-second gap, inserted three seconds and left 1.5 seconds of music
under speech. The trial checked that example and its controls.

- **Intro:** use Start, or the opening word within 100 ms of Start to
  allow for the editor's word padding. Keep the intervening audio.
- **Break:** measure backwards from the incoming point. Stop at a timed
  word, activity on any microphone, the previous break or Start. Count
  retained time only. Insert `max(0, cue - clear gap)` frames before the
  incoming passage. Start the clip one cue length before the shifted
  entry. Every subsequent voice moves together. Long pauses stay intact.
- **Outro:** start at End. Keep the last sample of every clip, including
  a tail that extends beyond the last voice. Start and End limit speech
  only. The editor can still reach the preamble and postamble.

The guard uses the saved 10 ms levels, not transcript gaps alone.
A block at or above -50 decibels relative to full scale counts as active.
A word across the split or activity on both sides on one microphone
blocks the break. An active partial block needs a timed onset. This
conservative rule can reject a usable point. It cannot prove that
quieter unrecognised speech is absent.

A transcript break remembers its track and original word index. If sync
moves that word, Studio asks for a new point. A waveform break keeps the
exact position relative to sync. A cut covering the anchor or a mute of
its incoming word also needs repair. The desktop names the break, falls
back to speech and blocks export. Restore recovers the original placement.
A text correction never changes the audio.

[Project version 2](../../internal/review/project.go) records the mix or
an explicit channel choice. Without either, Studio still writes version 1.
Reopening resolves relative paths and checks SHA-256 hashes. It never
recalculates a saved cue. A moved project opened with an empty home and
cache, no model and no executable on the search path. Missing music and
a one-byte change to an otherwise valid WAV both named the file and wrote
neither output. Failed saves preserved the previous project. Restore the
original file at its recorded path to reopen it in that trial build.

## Can the level suggest a voice entry?

[Essentia FadeDetection](https://essentia.upf.edu/reference/std_FadeDetection.html)
uses relative root mean square levels and a minimum duration.
[Mixxx](https://manual.mixxx.org/2.5/en/chapters/djing_with_mixxx)
distinguishes sound boundaries at -60 dB from points chosen for a mix.
Neither method tells us where a producer wants speech.

[Studio's estimate](../../internal/media/entry.go) scans 100 ms blocks
backwards for at least five reduced blocks 10 to 30 dB below the first
half. It sums channel powers so opposite polarities cannot fake silence.
These thresholds are trial choices. On a first assignment without an
estimate the cue stays at clip end.

| Generated example | Manual cue | Estimate | Error | Waiting for clip end |
| --- | ---: | ---: | ---: | ---: |
| Stereo intro, also with a false ending | 6.000 s | 5.700 s | 300 ms early | 2,000 ms late |
| Stereo sting, also with a quiet middle | 3.500 s | 3.400 s | 100 ms early | 1,500 ms late |
| Mono sting | 3.161293 s | 3.100 s | 61 ms early | 1,339 ms late |

Five clips had a known end to the programmed gain reduction. The manual
cue matches that label by construction. The estimator declined all three
controls: a level recovery without a final reduction, a quiet middle
alone and no clear cue. The eight checks took 0.05 s and peaked at
22,308 KiB. The examples use the manual cues, not the estimates.
Try the actual show music before changing the estimator.

## What determines a sample

The [decoder](../../internal/media/codec.go) uses the Statigo Go bindings.
It averages stereo presenters for speech and keeps the music channels
separate. [SoXR](resampler.md) converts whole sources to the highest
rate among the recordings and placed clips. An unused default sting
does not choose the rate or the channel count.

Let `V` be the sum of the retained voices after the speech join ramp.
For each clip use `L` and `R`, repeating a mono clip on both sides.
Stereo is `(V + sum(L), V + sum(R))`. Mono is `V + sum((L + R) / 2)`.
No speech ramp or extra ducking applies to the music.

The [master](../../internal/render/export.go) measures both polarities
across all channels. With `F = 8388608`, the common gain is the smallest
of 1, `1 / abs(negative peak)` and `(F - 1) / (F * positive peak)`.
Ignore absent polarities. Round once after multiplying by gain and F.
This protects signed 24-bit sample peaks. It does not measure loudness
or true peaks. The preview uses the same placements and fold-down but
measures its own peaks on the full editable timeline at 22,050 Hz.
It is not the source of the master.

## Checks against known audio

A separate program used libsndfile 1.2.2 for input and output. It
predicted the retained samples, offsets, sums and rounding without
calling Studio's planner or mixer. It did share the SoXR conversion,
so this does not independently verify the resampler.

- With a five-second sting and a 3.5 s cue, gaps of 0.5, 0 and 4 s
  needed 3, 3.5 and 0 s of extra time. An untranscribed -45 dB reply
  across the break and a removed anchor both stopped export. Restore
  and reopening recovered the expected samples.
- Left-only, right-only, identical and opposite sides exposed swaps,
  doubling and failed cancellation. Simultaneous peaks required gains
  of 0.761905 mono and 0.666667 stereo at 44,100 Hz. At 48,000 Hz
  mono stayed at unity and stereo needed 0.644204.
- The two masters contained 939,332 and 1,022,402 frames respectively.
  All 13,732,138 predicted samples per format matched across ten pairs,
  including an off-grid cue and a final impulse. This took 0.71 s and
  peaked at 137,968 KiB. A separate regression covers a padded recording
  where converting the preview end back lost one native frame.
- Six speech-only files matched the pre-change renderer byte for byte.
  Explicit stereo without music duplicated all 2,980,800 reference
  frames on both sides of both files. Sequential and partial preview
  reads matched. Bounded selections ended before the next lead-in.

## Full episodes

The baseline was `85c09be`. The trial used fresh private copies of the
processed episode 98 trio, the mixed-rate pair and generated fixtures,
not raw recordings or `LMP-81s-*`. The existing producer projects,
listening exercises and answers were left untouched.
The [speech trial](episode-export.md#episode-98)
supplied the 113 to 2,171 s bounds, eight shared cuts and two Martin mutes.
The scripted incoming points were Martin at 805.740 s and Popey at
1,485.000 s. They tested clear intervals, not topics.

| At 48,000 Hz | Before music | Reused gap | Inserted time | Incoming frame |
| --- | ---: | ---: | ---: | ---: |
| Episode 98, first break | 26,905,441 | 16,799 | 151,201 | 27,344,642 |
| Episode 98, second break | 59,509,921 | 15,839 | 152,161 | 60,101,283 |
| Pair, first break | 1,098,240 | 168,000 | 0 | 1,386,240 |
| Pair, second break | 1,981,440 | 20,160 | 131,582 | 2,401,022 |

The intro added 288,000 frames. Episode 98 retained 92,437,921 frames
of speech and started the outro at 93,029,283. The [mixed-rate pair](prepared-pair.md)
reused the three roles from the mono project, then used a distinct mono
sting at its second break. The 44,100 Hz cue at frame 139,413 became
151,742 at 48,000 Hz. Each outro added 288,000 frames.

| Master | Frames per file | Gain | Export both files | Peak memory |
| --- | ---: | ---: | ---: | ---: |
| Episode 98 mono | 93,317,283 | 0.743346 | 5.61 s | 2,393,072 KiB |
| Episode 98 stereo | 93,317,283 | 0.743346 | 6.27 s | 2,395,304 KiB |
| Pair mono | 3,688,382 | 0.571177 | 0.17 s | 83,784 KiB |
| Pair stereo | 3,688,382 | 0.571177 | 0.21 s | 98,592 KiB |

All 582,033,990 decoded samples in the eight music files matched the
predictions. The check took 9.66 s and peaked at 5,091,492 KiB. Repeating
the run reproduced all 14 files byte for byte. Input and reference hashes
matched. The delayed listening example moved only the first cue from
3.5 to 5 s. It added exactly 72,000 frames. Samples matched before the
entry and after accounting for the delay.

## Desktop and limits

Linux amd64, Go 1.27.5, AMD Ryzen AI Max+ 395. Xvfb used software
rendering and a null ALSA device. X11 clicks exercised cue adjustment,
break placement, movement and removal, all four previews, Beginning,
Play, channel selection, Save and both pair exports. The test called
the file drop, cut, mute and Restore handlers directly. It did not test
dragging from a file manager. A separate click on the transcript kept
track 2, original word index 23, at source frame 504,504 through typing
a correction, Undo, Redo and reopening.

The desktop run deliberately kept an extra one-second cut. Its FLAC
and WAV matched in each layout at 3,640,382 frames. Both outro stops
per project reached the exact preview end. The two mix durations differed
from their masters by 0.006 ms for episode 98 and 0.024 ms for the pair,
consistent with frame rounding. The first run exposed a playhead beyond
the bounded stream and an ignored click on the initial Mono choice.
Both passed after fixes. The desktop checks took 23.00 s and 26.05 s,
peaking at 1,713,260 and 333,568 KiB respectively.

These checks did not assess the sound. The offline player ran muted in Chromium.
We did not test physical audio output, macOS or Windows. Listen for a
late entry, a voice hidden by music, loss of detail in mono and an
abrupt end. The automatic first-cut rules, blind studies and source
recordings did not change. Nothing was published.

## Repeat the checks

The repository checks passed, including the race detector and lint:

```sh
go build ./...
just build
just test
go test -race -count=1 ./...
go vet ./...
just lint
git diff --check
```

These additional commands need the ignored files and the trial machine's
Nix tools. Run from the project root. Use a fresh destination each time.

```sh
D="$PWD/renders/episode-mix-GfUbXi6V"
T="$D/trial"
out=$(mktemp -d "$T/recheck-XXXXXXXX")
go run "$D/music/analyse.go" "$D/music"
go build -o "$D/proof/proof" "$D/proof/proof.go"
env PATH=/nonexistent "$D/proof/proof"
go run "$D/stale.go" "$D"
bash "$T/run.sh" "$out"
"$T/predict" "$T/moved" "$out"
(cd "$out" && sha256sum --quiet -c "$T/renders.sha256")
go run "$D/speech.go" "$D" "$D/desktop/check-KcBYpZ9x"
bash "$D/desktop/run-word"
bash "$D/desktop/run"
bash "$D/screens/capture.sh"
sha256sum --quiet -c "$D/sources.sha256" "$D/ref.sha256"
(cd "$D/music" && sha256sum --quiet -c music.sha256)
```
