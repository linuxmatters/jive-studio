# Calculating silence from the recording

## Summary

Use a measured threshold to **find** pauses, not to authorise cuts.
In a local trial, an adaptive detector found all 12 planted gaps without
cutting any of 12 quiet fragments. The same detector proposed removing
1.84 seconds across an intro fade in the [episode 98 mix](episode-mix.md).
Studio already knows where the music is. Protect it explicitly. [1, 2]

Keep the level calculation separate from how much time to leave. Test
handovers separately from pauses within a turn. Do not ask the editor
to set a decibel threshold. This is research, not a change to Studio.

## Findings

### What Audacity measures

Linux Matters uses Truncate Silence on the rendered mix as well as
making some manual cuts. The team uses the effect as supplied, without
measuring or choosing a threshold. The [historical study](historical-edits.md)
cannot attribute an individual change to either operation. [3]

I ran Audacity 3.7.7 in a temporary profile. Its factory parameters were
-20 dB, a 0.5 s minimum and 0.5 s retained. The existing profile on this
machine stored -40 dB, 1 s and 1 s as its current values. I tested both.
Neither proves what ran on any published episode. The difference does
not tell us how a value got there. [1, 4]

Audacity checks each sample against an absolute amplitude. A sample at
the threshold breaks the quiet run. With independent processing off,
silence must coincide across selected tracks and channels. That is
different from measuring one rendered track, where signals have already
combined. The effect removes time from the middle and blends up to 100
frames at the join. For an eligible interval of length `L`: [4, 5]

- Truncate leaves the smaller of `L` and the requested duration.
- Compress keeps the minimum plus a percentage of the excess. This
  preserves some variation between longer gaps. We tested Truncate only.

The core calculation also appears in Audacity 4.0.0. We used 3.7.7
because its scripting module supports repeatable imports, effects and
exports. We did not test the 4.0.0 executable. [5, 6]

### Which techniques transfer?

- **Measure the actual mix.** Auphonic demonstrates automatic cutting
  after mixing three voices and music. It also shows that earlier breath
  removal changes the gaps. This establishes processing order, not an
  error rate. In Studio, check the proposed interval against each audible
  microphone before committing a shared edit. [7]
- **Separate detection from timing.** Descript distinguishes the gap
  needed to trigger an edit from the duration to leave. FFmpeg offers
  several level measures, including peak and root mean square (RMS).
  Its streaming silence filter can pass audio while waiting to confirm
  silence. Do not equate that waiting time with a retrospective cut
  target. [8, 9]
- **Estimate the background.** Jive Vocals separates a distribution of
  measured levels using Otsu's method. It compares the quiet edge of
  speech with the loud edge of noise. Its 250 ms analysis step and
  speech regions of at least 10 seconds suit a different task. Use
  Studio's existing 10 ms measurements to check brief sounds. Do not
  reuse a loudness threshold as a peak or RMS threshold. [2, 10]
- **Check the limits of energy alone.** Kitaoka and colleagues used
  Otsu's method to initialise a speech detector and then adjusted it.
  Kinnunen and Rajan used energy to select examples for separate
  spectral models of speech and noise. They reported lower detection
  error on telephone conversations against automatic transcripts.
  Neither study measured whether a podcast edit was safe. [11, 12]

### A controlled comparison

The private Go experiment at `7c21ebe` used two 96-second versions of
the same signal. Each contained 24 pairs of active excerpts from the
episode 98 master, separated by 1.6 seconds. Twelve gaps contained
noise alone. In the others, a 200 ms excerpt interrupted the middle at
6, 12, 18 or 24 dB above the background. The synthetic background
changed between -72, -48 and -60 dBFS RMS. The second version was
18 dB quieter throughout. These are test conditions, not proposed
settings. The fragments were selected by energy, not by human labels. [1]

For this comparison only, keep one second. That isolates detection
from timing. A hit removed 600 ms within 20 ms of tolerance, inside
the correct gap and across its centre. Any overlap with a protected
fragment counted as a failure. The Audacity row uses the local profile
values. Its detector uses sample peaks, not 10 ms RMS, so the difference
between rows is not solely the result of adaptation. [1, 5]

| Detector | Original: gaps found | Fragments cut | Quieter: gaps found | Fragments cut |
| --- | ---: | ---: | ---: | ---: |
| Audacity, fixed reference | 8/12 | 3/12 | 12/12 | 10/12 |
| One calculated split for the recording | 12/12 | 5/12 | 12/12 | 5/12 |
| Local split alone | 12/12 | 6/12 | 12/12 | 6/12 |
| Local split with a limit from the quieter group | 12/12 | 0/12 | 12/12 | 0/12 |

The last two rows matter. Recalculating more often did not by itself
protect quiet sounds. The useful difference on this fixture was limiting
the split using the distribution of the quieter samples. Applying the
same limit to the whole recording did not help. The quieter Audacity
run also made one cut outside the two counted categories. [1]

The private implementation measured non-zero 10 ms RMS blocks in dBFS.
It found the partition with the greatest variance between the two groups
and used the midpoint of their mean levels. The local version repeated
this once a second, using up to eight seconds centred on that second.
The limited version used the lower of that midpoint and the quieter
group's upper quartile plus three interquartile ranges. Exact zeros
counted as quiet but did not set the distribution. This limit and
window are experimental choices, not published optima. [1, 11]

### What happened on the full mix?

I imported the same 48 kHz, 1,944.11 s mono master for each Audacity
run. An independent Go scan predicted the exported frame count exactly
for both settings on all three inputs. This checks total duration,
not sample identity at the joins. The Go candidates below are proposals,
not Audacity exports. [1, 2]

| Method | Proposed or applied cuts | Seconds removed | Touch music | Touch timed words |
| --- | ---: | ---: | ---: | ---: |
| Audacity, factory values | 361 | 150.55 | 3 | 25 |
| Audacity, saved values | 39 | 41.81 | 0 | 0 |
| Whole recording, calculated | 40 | 46.95 | 0 | 0 |
| Local, calculated and limited | 44 | 29.41 | 1 | 0 |

The factory run changed both duration and level. It is not a like-for-like
threshold comparison. Its settings reduced the quieter synthetic file
to 0.5 s. The two adaptive methods proposed the same cuts after an
18 dB reduction of the master. Neither gain stability nor absence of
timed words establishes silence. [1]

**The local method failed on music.** The proposed cut from 6.31 to
8.15 s overlapped the intro. Its calculated thresholds ranged from
-134.03 to -25.25 dBFS. A distribution can split music, nearly digital
silence or continuous speech into two groups without finding room tone.
The limit made no difference to the cuts on this master. Moving the
analysis grid by half a second preserved some overlap for all 43
interior proposals but only 38 kept both boundaries. [1]

As a separate diagnostic, I mapped the cuts back through Studio's
actual arrangement. I checked the full music clips, retained timed
words and each audible microphone's own local level estimate. The
microphone check flagged 17 of 44 local proposals, including the intro.
The remaining 27 totalled 5.90 s. This is **not** a validated safe set.
A single 10 ms block can veto a long cut. Studio's stored levels also
stop at -120 dBFS, unlike the full mix measurement. [1, 2]

### Why not learn one target duration?

Roberts and Francis found that a change from 700 to 800 ms before
the same recorded answer changed perceived willingness in scripted
requests. Templeton and colleagues manipulated response times in
conversation excerpts. Listeners perceived more connection when
responses came sooner. Neither experiment established an ideal pause
length for podcasts. The same words can convey a different impression
after a timing edit. [13, 14]

## Open questions

The [follow-up trial](adaptive-pauses.md) excluded known music, checked
individual microphones and varied the analysis window. It protected
quiet replies in the test but missed most planted gaps on amplified
loops. On [unmodified Jive Vocals outputs](processed-pauses.md),
a simple level check found the reference gaps without adding
processing.

The [conversational timing study](conversational-timing.md) then found
that separating handovers from pauses within turns improved predictions
of usual timing, but not the selection of gaps to shorten.

Compare unedited, shortened and proportionally compressed gaps
without revealing which method made each version. Ask whether the
response still sounds natural and conveys the same intent. Keep manual
hesitation removal separate. A before-and-after pair from an ordinary
production session would test the actual workflow. This trial used a
scripted mix and generated music, not a published episode. [2, 3, 13]

## Local evidence

From the project root, play the original, the saved Audacity comparison
and the unguarded local proposal. The last clip uses a direct splice,
not a test of join quality. Replace `intro` with `gap`, `mixed` or
`fragment` for a near agreement, a microphone disagreement or a
protected synthetic example. No listener rated the clips. [1]

```sh
D=renders/silence-Hql6Kgdl
sha256sum --quiet -c "$D/manifest.sha256"
mpv --no-config --no-video "$D"/listen/intro-{original,audacity,local}.wav
head -n 20 "$D"/{report,cross,guard,sensitivity}.txt
```

## Sources

[1] Private experiment, 20 December 2026, `renders/silence-Hql6Kgdl/`.
`master.log` and `control.log` record the commands and exports.
`_generate`, `_analyse`, `_cross`, `_sensitivity`, `_guard` and `_listen`
contain the Go probes. In the files, `saved` and the Audacity filename
suffix `-local` mean the saved profile comparison. The detector called
`local` uses the calculated limit in `report.txt` and omits it in
`cross.txt`. The manifest hash starts with `c20e31abe7e63c57`.

[2] [Episode 98 arrangement](episode-mix.md), [render timeline](../../internal/render/music.go)
and [microphone levels](../../internal/review/sound.go). Known inputs,
music placement and source measurements.

[3] [Linux Matters editing workflow](../BRIEF.md#editing-review-and-delivery)
and [historical comparison](historical-edits.md). The production sequence
and limits of attribution.

[4] [Audacity manual](https://manual.audacityteam.org/man/truncate_silence.html)
and [scripting reference](https://manual.audacityteam.org/man/scripting_reference.html).
Parameters, channel selection and two duration rules.

[5] [Audacity 3.7.7 processing](https://github.com/audacity/audacity/blob/Audacity-3.7.7/libraries/lib-builtin-effects/TruncSilenceBase.cpp#L317-L648)
and [4.0.0 processing](https://github.com/audacity/audacity/blob/Audacity-4.0.0/au3/libraries/au3-builtin-effects/TruncSilenceBase.cpp#L269-L603).
Sample comparisons, centre cuts and blends.

[6] [Audacity scripting](https://manual.audacityteam.org/man/scripting.html)
and [4.0.0 release notes](https://www.audacityteam.org/changelog/4.0.0/).
Choice of executable.

[7] [Auphonic cutting examples](https://auphonic.com/features/automatic-cutting).
Mix order and interaction with breath removal.

[8] [Descript word gaps](https://help.descript.com/script-editing/shorten-word-gaps).
Separate eligibility and duration controls.

[9] [FFmpeg silence removal](https://ffmpeg.org/ffmpeg-filters.html#silenceremove)
and [filter source](https://www.ffmpeg.org/doxygen/9.0/silenceremove__template_8c_source.html#l00390).
Level measures and streaming behaviour.

[10] Jive Vocals at `2a624c3`, `internal/processor/analyser_vad.go` and
`internal/processor/adaptive_speech_gate.go` in the adjacent checkout.
Voice region analysis and noise estimates.

[11] [Kitaoka and colleagues](https://www.jstage.jst.go.jp/article/ast/30/5/30_5_363/_pdf).
Energy partitioning for speech detection.

[12] [Kinnunen and Rajan](https://cs.joensuu.fi/pages/tkinnu/webpage/pdf/adaptive_vad.pdf).
Adaptive spectral models on telephone conversations.

[13] [Roberts and Francis](https://web.ics.purdue.edu/~francisa/Articles/Roberts-Francis_JASAEL13.pdf).
Effect of silence on the interpretation of requests.

[14] [Templeton and colleagues](https://pmc.ncbi.nlm.nih.gov/articles/PMC8794835/).
Experimental changes to response timing and perceived connection.
