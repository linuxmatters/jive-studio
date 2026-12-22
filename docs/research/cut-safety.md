# Does Delete miss a reply?

## Decision

20 December 2026. **Keep Delete unchanged.** On six reserved conversations,
checking relative levels caught 12 of 24 missed short-reply selections.
It also added 33 confirmations without a matching speech conflict.
On episode 98 it added 11.48 prompts per 100 selections against a limit
of two. No complete speech reference exists for that episode. We cannot
say how many of those prompts would help a producer.

The cost was interruptions, not computing time. Do not replace the current
warning with a sound detector or confirm every cut. A reply with no word
times can still disappear. Audition the original as well as the join:
listening only to the result cannot reveal every missing reply.

## Protocol set before scoring

Start at `1c1f652`. Use the original Cohere 2B words, microphone levels
and [complete dialogues](prepared-events.md#reference-and-method).
Develop on q1ec1, q2ec1 and processed episode 98, excluding `LMP-81s-*`.
Use the cached recordings and hypotheses under `renders/prepared/events/`.
Reserve q3ec1 through q8ec1 for one comparison.
Earlier studies used these recordings. They
do not establish accuracy on new podcasts.

For each spoken row, select its middle word (later if even), the whole
row unless identical, then the whole row and the next spoken row if
present. Use the editor's text spans, not suspected overlaps, reference
words, old edits or mix decisions. Count each selection once. Include
both same-speaker and mixed pairs. Use unedited, synchronised sessions.

Compare the current [Delete check](https://github.com/linuxmatters/jive-studio/blob/b34959c47109ff7b4cba06293c7ed501d5c8bee2/experiments/guigui/selection.go),
two additions and confirming every transcript cut. Never suppress an
existing warning. For a selection of one speaker only:

- **Level:** check each other audible microphone for six consecutive
  complete 10 ms blocks inside the cut at or above -38 dBFS. Ignore
  removed passages. Use the recorded delays.
- **Relative:** also require each block to be no more than 6 dB below
  the selected microphone at that block's midpoint. This rejects a
  quieter copy but risks missing a quiet speaker too.

These are sound checks, not voice identification. Neither addition
applies when the selection names multiple speakers. There is no single
microphone to compare against. Exact waveform selections remain explicit.

**Budget:** at most two extra confirmations per 100 selections overall
on the reserved dialogues, at most three on any one, and at most one
extra unmatched confirmation per 100 overall. Apply the two per 100
limit separately to episode 98. Require newly protected, naturally
unrepresented speech in at least two reserved conversations, no lost
warnings or changed frames and no new warning for silence or a quiet
copy alone in the controls. If both qualify, prefer fewer unmatched
prompts, then fewer misses. Otherwise keep Delete unchanged.

## What counts

Score only after making the decisions. Use [human timed units](timing-corpus.md)
on the original clock, rounded to the nearest playback frame. Keep
multiword intervals intact. Count a conflict if an unselected microphone
has at least 40 ms of one unit inside the cut. For mixed selections,
count only units wholly outside that speaker's selected time span.
Do not count a unit crossing its own span's edge as a second voice.
Report separately when an outer edge leaves at least 40 ms of the same
selected speaker's unit on **each** side. Neither a warning nor a fade
repairs a misplaced edge.

Count selections, not inferred mistakes. A miss is a conflict without
confirmation. An unmatched prompt has no such conflict. A clear
one-Delete selection has neither. Also report the stricter subset with
no measured edge split and some human speech on each selected microphone
in its selected span. None of these tests says what the producer wanted.

Identify short replies separately as runs of one or two timed units,
split at gaps of at least 500 ms. Count distinct runs as well as
selections because one reply can be at risk several times. A naturally
unrepresented unit has no intersecting timed hypothesis on that microphone,
regardless of spelling. Keep these separate from deliberate omissions
in controlled examples. Episode 98 has no complete independent reference.
Measure prompts and decision time there, not accuracy.

Before the reserved run, add two diagnostic breakdowns without changing
the selections, checks or limits. Count misses with speech on each
selected track. Count selections overlapping at least 40 ms of labelled
laughter on a wholly unselected track, with and without a speech
conflict. Order valid units by start within each microphone before
grouping runs. Count a run as missed if any selection exposes it.

## Full episode

We mapped 1,324 selections on all three processed episode 98 recordings
(47,900,892 aligned frames at 22,050 Hz). We used the original cues at
64,600, 64,590 and 64,520 ms in Mark, Martin and Popey's track order.
We read no saved cuts or programme boundaries. We excluded all 81s demos.

| Method | Prompts | Extra per 100 | Two rows (453) | Median | 95th percentile | Maximum |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Now | 180 | 0 | 78 | 4.61 µs | 8.55 µs | 280.68 µs |
| Level | 355 | 13.22 | 164 | 5.63 µs | 11.32 µs | 36.83 µs |
| Relative | 332 | 11.48 | 156 | 5.65 µs | 11.27 µs | 27.24 µs |
| Always | 1,324 | 86.40 | 453 | 4.04 µs | 4.72 µs | 13.32 µs |

The episode limit allowed 26 extra prompts. Relative added 152, including
78 on two-row selections. Each sound check left the 44 existing warnings
on 101 mixed-speaker selections alone. Timings are wall time from setting
the text range through `selectedAudio` and the decision on a loaded episode.
One sweep per method on Linux, nearest-rank percentiles. Excludes drawing,
input events, saving, playback and time the producer spends deciding.

## Complete conversations

The reserved run covered 4,367 selections and 7,123 valid human units
in six conversations. Development covered 949 selections and 1,590 units.
No source, transcript, timed unit or word placement was unavailable in
these inputs. This is not a guarantee that annotators labelled every sound.
A row, its middle word and a pair containing that row share audio.
These are workload comparisons, not independent trials or predictions
of how often producers will edit.

**Worst regression:** q3ec1. Level added 29 prompts, Relative 26.
Only one in each set matched another speech conflict. Neither caught a
new short reply there. Both exceeded three extra confirmations per 100
in this conversation, despite passing the two pooled limits. Level also
warned on a -12 dB copy alone. Neither method lost a current warning.
Relative avoided three unmatched prompts compared with Level, at the
cost of one missed short-reply selection in q6ec1.

### All speech conflicts

Each q number means q followed by that number and ec1. q1 and q2 are
development only. Figures in parentheses are per 100 selections in
that conversation. **New** counts additional conflicts caught versus
Now. **Unmatched** is the proxy for unnecessary confirmations, not a
listener judgement. **Clear** counts one-Delete cuts without a labelled
conflict. **Strict** is the subset defined above. **Extra** includes
both matched and unmatched additional confirmations.

| Set | Method | N | Missed | New | Unmatched | Clear | Strict | Extra |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| q1 | Now | 373 | 14 (3.75) | 0 (0.00) | 94 (25.20) | 88 (23.59) | 41 | 0 (0.00) |
| q1 | Level | 373 | 2 (0.54) | 12 (3.22) | 94 (25.20) | 88 (23.59) | 41 | 12 (3.22) |
| q1 | Relative | 373 | 2 (0.54) | 12 (3.22) | 94 (25.20) | 88 (23.59) | 41 | 12 (3.22) |
| q1 | Always | 373 | 0 (0.00) | 14 (3.75) | 182 (48.79) | 0 (0.00) | 0 | 102 (27.35) |
| q2 | Now | 576 | 7 (1.22) | 0 (0.00) | 163 (28.30) | 116 (20.14) | 70 | 0 (0.00) |
| q2 | Level | 576 | 2 (0.35) | 5 (0.87) | 163 (28.30) | 116 (20.14) | 70 | 5 (0.87) |
| q2 | Relative | 576 | 3 (0.52) | 4 (0.69) | 163 (28.30) | 116 (20.14) | 70 | 4 (0.69) |
| q2 | Always | 576 | 0 (0.00) | 7 (1.22) | 279 (48.44) | 0 (0.00) | 0 | 123 (21.35) |
| q3 | Now | 813 | 3 (0.37) | 0 (0.00) | 220 (27.06) | 221 (27.18) | 118 | 0 (0.00) |
| q3 | Level | 813 | 2 (0.25) | 1 (0.12) | 248 (30.50) | 193 (23.74) | 99 | 29 (3.57) |
| q3 | Relative | 813 | 2 (0.25) | 1 (0.12) | 245 (30.14) | 196 (24.11) | 100 | 26 (3.20) |
| q3 | Always | 813 | 0 (0.00) | 3 (0.37) | 441 (54.24) | 0 (0.00) | 0 | 224 (27.55) |
| q4 | Now | 324 | 2 (0.62) | 0 (0.00) | 93 (28.70) | 77 (23.77) | 35 | 0 (0.00) |
| q4 | Level | 324 | 2 (0.62) | 0 (0.00) | 93 (28.70) | 77 (23.77) | 35 | 0 (0.00) |
| q4 | Relative | 324 | 2 (0.62) | 0 (0.00) | 93 (28.70) | 77 (23.77) | 35 | 0 (0.00) |
| q4 | Always | 324 | 0 (0.00) | 2 (0.62) | 170 (52.47) | 0 (0.00) | 0 | 79 (24.38) |
| q5 | Now | 887 | 19 (2.14) | 0 (0.00) | 196 (22.10) | 183 (20.63) | 98 | 0 (0.00) |
| q5 | Level | 887 | 12 (1.35) | 7 (0.79) | 198 (22.32) | 181 (20.41) | 96 | 9 (1.01) |
| q5 | Relative | 887 | 12 (1.35) | 7 (0.79) | 198 (22.32) | 181 (20.41) | 96 | 9 (1.01) |
| q5 | Always | 887 | 0 (0.00) | 19 (2.14) | 379 (42.73) | 0 (0.00) | 0 | 202 (22.77) |
| q6 | Now | 726 | 10 (1.38) | 0 (0.00) | 150 (20.66) | 269 (37.05) | 186 | 0 (0.00) |
| q6 | Level | 726 | 2 (0.28) | 8 (1.10) | 153 (21.07) | 266 (36.64) | 183 | 11 (1.52) |
| q6 | Relative | 726 | 3 (0.41) | 7 (0.96) | 153 (21.07) | 266 (36.64) | 183 | 10 (1.38) |
| q6 | Always | 726 | 0 (0.00) | 10 (1.38) | 419 (57.71) | 0 (0.00) | 0 | 279 (38.43) |
| q7 | Now | 639 | 3 (0.47) | 0 (0.00) | 168 (26.29) | 148 (23.16) | 73 | 0 (0.00) |
| q7 | Level | 639 | 2 (0.31) | 1 (0.16) | 171 (26.76) | 145 (22.69) | 71 | 4 (0.63) |
| q7 | Relative | 639 | 2 (0.31) | 1 (0.16) | 171 (26.76) | 145 (22.69) | 71 | 4 (0.63) |
| q7 | Always | 639 | 0 (0.00) | 3 (0.47) | 316 (49.45) | 0 (0.00) | 0 | 151 (23.63) |
| q8 | Now | 978 | 6 (0.61) | 0 (0.00) | 240 (24.54) | 189 (19.33) | 105 | 0 (0.00) |
| q8 | Level | 978 | 4 (0.41) | 2 (0.20) | 240 (24.54) | 189 (19.33) | 105 | 2 (0.20) |
| q8 | Relative | 978 | 4 (0.41) | 2 (0.20) | 240 (24.54) | 189 (19.33) | 105 | 2 (0.20) |
| q8 | Always | 978 | 0 (0.00) | 6 (0.61) | 429 (43.87) | 0 (0.00) | 0 | 195 (19.94) |
| Reserved | Now | 4367 | 43 (0.98) | 0 (0.00) | 1067 (24.43) | 1087 (24.89) | 615 | 0 (0.00) |
| Reserved | Level | 4367 | 24 (0.55) | 19 (0.44) | 1103 (25.26) | 1051 (24.07) | 589 | 55 (1.26) |
| Reserved | Relative | 4367 | 25 (0.57) | 18 (0.41) | 1100 (25.19) | 1054 (24.14) | 590 | 51 (1.17) |
| Reserved | Always | 4367 | 0 (0.00) | 43 (0.98) | 2154 (49.32) | 0 (0.00) | 0 | 1130 (25.88) |

### Short replies and natural omissions

A short reply can have accurate times and still be at risk. Conversely,
a missing word can belong to a long turn. **Short** counts selections
exposing a short reply. **Now misses** and the two additional catches
include rates per 100 of all selections above. **Runs** counts distinct
short replies exposed. **Absent** counts selections exposing any
unrepresented unit. **Both** requires that unit itself to belong to
a short reply. Triples give misses for Now / Level / Relative. Always
misses zero, so adds all Now misses.

| Set | Short | Now misses | Level adds | Relative adds | Runs | Runs missed | Absent | Missed | Both | Missed |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| q1 | 72 | 13 (3.49) | 12 (3.22) | 12 (3.22) | 32 | 6 / 1 / 1 | 16 | 13 / 1 / 1 | 14 | 13 / 1 / 1 |
| q2 | 66 | 6 (1.04) | 5 (0.87) | 4 (0.69) | 33 | 4 / 1 / 2 | 14 | 7 / 2 / 3 | 9 | 6 / 1 / 2 |
| q3 | 63 | 0 (0.00) | 0 (0.00) | 0 (0.00) | 34 | 0 / 0 / 0 | 15 | 2 / 2 / 2 | 2 | 0 / 0 / 0 |
| q4 | 39 | 1 (0.31) | 0 (0.00) | 0 (0.00) | 16 | 1 / 1 / 1 | 11 | 1 / 1 / 1 | 10 | 1 / 1 / 1 |
| q5 | 156 | 15 (1.69) | 5 (0.56) | 5 (0.56) | 80 | 10 / 6 / 6 | 34 | 17 / 10 / 10 | 22 | 14 / 9 / 9 |
| q6 | 80 | 8 (1.10) | 8 (1.10) | 7 (0.96) | 39 | 7 / 0 / 1 | 18 | 9 / 1 / 2 | 12 | 8 / 0 / 1 |
| q7 | 63 | 0 (0.00) | 0 (0.00) | 0 (0.00) | 27 | 0 / 0 / 0 | 29 | 3 / 2 / 2 | 3 | 0 / 0 / 0 |
| q8 | 177 | 0 (0.00) | 0 (0.00) | 0 (0.00) | 88 | 0 / 0 / 0 | 32 | 5 / 4 / 4 | 2 | 0 / 0 / 0 |
| Reserved | 578 | 24 (0.55) | 13 (0.30) | 12 (0.27) | 284 | 18 / 7 / 8 | 139 | 37 / 20 / 21 | 51 | 23 / 10 / 11 |

All additional short-reply catches involved a naturally unrepresented
unit in a short reply. The gain came entirely from q5 and q6. Both
methods also caught unrepresented speech in q7 and q8. Counting only
selections with some human speech on every selected microphone, misses
involving unrepresented speech fell from 29 to 14 or 15.

### Where the checks stop helping

- **Multiple turns:** 814 of the 1,524 two-row selections exposed a
  conflict. Misses fell from 26 to 16 with either addition. Unmatched
  prompts rose from 218 to 221. Of those pairs, 1,096 selected both
  voices. All three checks missed 13 of 463 conflicts on these mixed
  selections and gave 177 unmatched prompts.
- **Word placement:** 903 selections split a selected speaker's unit.
  In 1,219 selections at least one selected microphone had no human
  word intersecting its selected span. These groups can overlap.
  [Partner speech transcribed on the wrong track](prepared-benchmark.md#changes-to-the-2b-result)
  is one possible explanation. We did not reassign or remove words.
- **Laughter:** 39 selections covered labelled laughter on an unselected
  mic. Of the 21 without a speech conflict, Now warned on six and both
  additions warned on ten. A producer can value the laughter. An
  unmatched prompt is not necessarily a bad prompt.

## Controlled cuts

### Scripted pair

Use the [scripted recordings](prepared-pair.md) with their unequal source
rates and 1,250 and 2,100 ms cues. Give each scripted line one timed token,
rounding its boundaries to the nearest source millisecond. Select each
of 17 lines separately. One overlap gives two conflicts, one in each
direction. Keep the selected track fixed and change only the partner's
labels. Now caught both with intact labels and with all partner times
120 ms early or late. When the overlapping partner line was omitted,
Now missed both (11.76 per 100). Level and Relative caught both.
All three left 15 of 17 clear selections per variant available with one
Delete. Always added 15 unmatched prompts per variant.

Separately, insert the unlabelled 414 ms "Yes" on Moss at 37 seconds
after sync and select Fern's line starting at 35.700 seconds. Now
missed the reply. Both additions flagged it. The cut removed 8,953
nonzero samples of Moss. All 69 explicit waveform selections went
through without a warning. The rounded text limits differed from the
exact waveform limits by at most 11 frames. Each path kept its own limits.

### Three microphones

In four-second slots, select "will now go" from 1.4 to 2.6 seconds on A.
Place a synthesised "yes" on B at -20 or -44 dBFS root mean square,
or simultaneous clear "yes" and "no" on B and C. Centre each inside,
cross either edge by 80 ms or leave 20 ms clear just outside either
edge. Count one conflict per selection with at least 40 ms of another
reply, not one per speaker. The exact row includes four non-speech
controls. Each cell gives missed conflicts / unmatched prompts /
clear one-Delete cuts.

| Timing | N | Conflicts | Now | Level | Relative | Always |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Intact and controls | 19 | 9 | 0 / 0 / 10 | 0 / 2 / 8 | 0 / 1 / 9 | 0 / 10 / 0 |
| Other labels omitted | 15 | 9 | 9 / 0 / 6 | 3 / 0 / 6 | 4 / 0 / 6 | 0 / 6 / 0 |
| Other labels 120 ms early | 15 | 9 | 3 / 3 / 3 | 1 / 3 / 3 | 2 / 3 / 3 | 0 / 6 / 0 |
| Other labels 120 ms late | 15 | 9 | 3 / 3 / 3 | 1 / 3 / 3 | 1 / 3 / 3 | 0 / 6 / 0 |
| All | 64 | 36 | 15 / 6 / 22 | 5 / 8 / 20 | 7 / 7 / 21 | 0 / 28 / 0 |

Level recovered ten of 15 misses, Relative eight. Neither recovered
any of the five missed quiet replies. Relative failed on two clear
left-edge cases that Level caught. Both marked -30 dBFS noise. Neither
marked silence or a -24 dB copy. Only Level marked a -12 dB copy.
Separately, each addition detected two of three overlapping synthetic
"ha ha" bursts and neither of the two outside. These are proxies, not
human laughter.

Shift only A's labels by 120 ms. The warning counts stayed the same as
for intact labels. Early text lost 2,423 nonzero A frames outside the
intended cut and left 2,421 inside. Late text lost 1,899 and left 2,424.
Exact waveform cuts lost or left none in error. All 117 transcript cuts
after any necessary confirmation and all 117 unprompted waveform cuts
saved exactly the requested frames. Undo restored each session.

### What changed on disk and in playback?

The corpus comparison uses the editor's real selection and overlap
functions and invokes Delete on blocked selections. The two controlled
studies ran actual Delete, confirmation where needed and Undo. The
candidate checks ran alongside Delete, never in production.

A separate temporary three-microphone session already contained a
one-frame cut at `[7301,7302)`. Delete warned about both other speakers.
All seven saved files, undo history and 546,848 bytes of stereo audio
stayed identical. **Cut all voices** removed `[24257,37487)`. Waveform
Delete removed `[24264,37479)` without a prompt. Undo, Redo, Restore
and reopening retained the expected frames across 12 live and 12
reopened states. We checked 1,534,768 stereo frames against the source
and the [11-frame ramps](passage-joins.md). Restoring the last cut
recovered all 68,357 original frames.

## Reproduce offline

Run this historical protocol from [revision b34959c](https://github.com/linuxmatters/jive-studio/tree/b34959c) in a disposable checkout. The retained tagged checks in `internal/desktop` use external paths, as described in [development and testing](../../wiki/Development.md#tagged-editor-checks).

Use the cached [complete dialogues and hypotheses](prepared-events.md#reproduce-on-linux),
`renders/prepared/worddata/map.zip`, processed episode 98 FLACs in
`testdata/` and its three cached transcripts. Run from the repository
root in the development shell with cached Go dependencies. The
[study](https://github.com/linuxmatters/jive-studio/blob/b34959c47109ff7b4cba06293c7ed501d5c8bee2/experiments/guigui/cutsafety_test.go) rebuilds levels and
uses in-memory sessions. The [two sound checks](https://github.com/linuxmatters/jive-studio/blob/b34959c47109ff7b4cba06293c7ed501d5c8bee2/experiments/guigui/cutrisk_test.go)
exist only in the tagged study. No model, display or playback device
is needed. The clipboard library can report that it cannot open X11.

```sh
set -eu
umask 077
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
unset DISPLAY WAYLAND_DISPLAY
export EP98_SESSION=$(basename renders/prepared/sessions/fd03*)
out=$(mktemp -d renders/cuts-XXXXXXXX)
go -C experiments/guigui test -tags cutsafety -c -o "$PWD/$out/study" .
CUT_STUDY=dev "$out/study" -test.run '^TestCutSafety$' -test.v
CUT_STUDY=reserved "$out/study" -test.run '^TestCutSafety$' -test.v
```

The original Linux run also used a local seccomp filter to deny sockets.
We checked the protocol, source and binary hashes before and after the
single reserved comparison. Repeating it is reproduction, not a new
validation set. The development and reserved inputs use the
[Map Task source terms](timing-corpus.md#sources-and-terms).

These commands replay the disposable controls on this workstation.
They depend on ignored Go overlays and cached fixtures, not a clean
checkout. The construction and counts above describe them independently.

```sh
bash renders/safety/script/run.sh
bash renders/safety/triple/run.sh
bash renders/safety/state/run.sh
```

## Blind listening: what prompted the episode 98 warnings?

Open `renders/cut-listening/index.html` locally. The 16 comparisons
contain 3 minutes 25 seconds of audio in total. The page shows only
the words selected for removal, not the warning or the rule. Nothing
uploads. Keep the page private because it contains unpublished audio.

1. Play the original. The highlighted interval would disappear from
   every microphone. What else do you hear during that interval?
   Would you keep it? If you cannot tell, choose **Unsure**.
2. Play the edit. Did the join cut through a word? Judge the edges
   separately from whether you agree with removing the passage.
3. After clip 16, choose **Download answers**. Save the file as
   `testdata/episode-98-cut-answers.json`. The browser draft is not
   the answer file.

### How we chose the clips

We reproduced the 1,324 decisions from `b34959c` in a temporary session.
The four disjoint groups contained 180 current warnings, 152 new
Relative warnings, 23 Level-only warnings and 969 selections that
all three checks allowed. For each group we drew a middle word,
two whole rows separately and one two-row passage. Each group covers
all three presenters. We shuffled the 16 cases before assigning IDs.

We required a single selected speaker so that every group could
include the same kind of selection. We allowed 0.2 to 9 seconds of
selected audio and added 2.5 seconds of context on each side. We kept
the complete clips between 140 and 2,160 seconds on the shared clock.
We excluded the earlier marker clips and the pilot clips with 14 seconds
of extra context on either side. At least one second separates clips.
We sampled without reading the text or listening to the audio.

This deliberately balanced set can explain failures, not estimate
their frequency. It does not test mixed-speaker selections. The three
microphones play together, so a listener cannot always distinguish a
quiet reply from microphone bleed. The sample contains no independent
word boundaries. No producer has rated these cuts yet.

### Checks and scoring

For each case we used Delete, confirmed if required, captured the
edited playback and checked that Undo restored the original. We
compared all 2,760,662 original and 1,764,000 edited frames against
an independent sum of the processed recordings, including the 11-frame
ramps. Both stereo channels matched. Each embedded mono WAV retained
one channel at 22,050 Hz in 32-bit floating point without changing gain.

We tested the local page in muted Chromium with synthetic responses.
We checked playback of all 32 clips, keyboard controls, narrow and wide
layouts, progress after reload and the downloaded answer format. This
verifies the exercise, not the sound of an edit.

After listening, run the private scorer from the repository root:

```sh
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local
go run renders/cut-listening/score.go \
  renders/cut-listening/.checks/key.json testdata/episode-98-cut-answers.json
```

The scorer checks the pack and all 16 IDs before reporting group
counts. Look for a distinct reply the producer would keep, other
sounds worth keeping and cut words separately. Report uncertainty
rather than assigning it to either side. The key, page, scorer and
generation scripts are local research files, not part of a clean checkout.
