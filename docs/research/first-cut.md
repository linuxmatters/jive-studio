# A first cut that can be undone

Keep this as an experiment, not the default editor. On the nine historical
episodes with matching count-in words, Studio made 14 edits in 5 hours
25 minutes of conversation. It changed nothing on four episodes. Those
results show the cost of being cautious. They do not establish that the
remaining audio needs no work.

The trial aimed to make the draft playable and
measure its behaviour without deciding for the producer what sounds good.
The retired [Go experiment](https://github.com/linuxmatters/jive-studio/blob/85c09beb9ae3a241ba35d779b25984ffd61db083/experiments/firstcut/README.md) wrote a new
project and a private record of every candidate. It did not change the
manual editor, its warnings or any source recording.

## Listen to the comparison

On the trial workstation, run this from the project root:

```sh
xdg-open "$PWD/renders/first-cut-sXGvAQEb/Listen.html"
```

The page contains 12 listening tasks, with about three minutes of audio
if each clip plays once. It makes no network requests. Download notes
before closing if you want to keep them. The previous blind exercises
are separate and unchanged.

- Compare the seven edits from episodes 98 and 77 with their originals.
  Listen for clipped syllables, lost replies and pauses worth keeping.
- Check the two attempts in episode 98 and the long waits in 70 and 71.
  Studio left all three passages intact.
- Listen to 20 seconds from one third of the way through each of 98
  and 77. These start times do not depend on the markers. Note any
  distractions the draft missed. Two excerpts cannot measure recall.

The clips use the exact corresponding mix intervals, converted to 16-bit
PCM for the browser. For the full 24-bit comparison use the FLAC or WAV
files under `comparison/`. To try Restore, open a copy of the draft next
to it so that the recording paths still resolve:

```sh
D="$PWD/renders/first-cut-sXGvAQEb"
ep="$D/episodes/98"
copy=$(mktemp --suffix=.jive "$ep/Review-XXXXXXXX")
cp "$ep/Draft.jive" "$copy"
just studio "$copy"
```

To list only the passages left for review, use the editor's source
clock in seconds. Change `98` to another episode number for its list.

```sh
ep="$PWD/renders/first-cut-sXGvAQEb/episodes/98"
jq -r '.Draft[] | select(.Action == "review") | [(.Start / 22050), .Kind, .Reason] | @tsv' "$ep/comparison/decisions.json"
```

The transcript clock includes the preamble. The draft mix starts at zero.
For example, the first shortened pause in 98 starts at 05:36.655 in the
editor and 03:43.655 in the draft. This lies **inside** the telephone
interruption in the earlier [scripted edit](episode-export.md). Studio
shortened a pause there but did not identify or remove the call. When a
producer already knows they want a whole passage removed, do that first.

## What the rules change

The [frozen protocol](https://github.com/linuxmatters/jive-studio/blob/85c09beb9ae3a241ba35d779b25984ffd61db083/experiments/firstcut/README.md#protocol-fixed-before-the-historical-comparison)
gives the exact rules. We used the [prior-art comparison](prior-art.md#editing-methods-to-test)
to separate three questions: where is there a gap, what is audible across
the microphones, and how much time should remain? Both pause methods
shorten the quiet middle. One retains one second. The other retains the
upper quartile of comparable gaps, with a 400 ms minimum. Each speaker
has a reference for pauses within a turn. Handovers share a separate one.

A spoken edit needs a marked hesitation, one continuous sound, quiet edges
and no evidence of another voice. The control would cut every marker
without these checks. Immediate repetitions can express emphasis. Later
attempts can contain different information. Neither justifies choosing a
winner. The separate sound trial tested whether unexplained bursts could
justify muting one microphone. None of its proposals entered the drafts.

Studio stores ordinary cuts, not instructions to rerun the experiment.
A corrected word or earlier edit protects its interval and 100 ms either
side. Reopening does not reapply a restored change. The private log
distinguishes a review recommendation from a decision to leave sound
alone. It does not hide existing markers in the desktop.

## Evidence for a draft

The trial used processed episode 98 and controlled examples for
development, with the manual editor at `62933a0` as the baseline.
The [cue table](passage-joins.md#individual-episodes) defined three
groups before scoring. It describes count-in evidence, not verified
alignment.

| Historical episodes | Count-in evidence | Use |
| --- | --- | --- |
| 70, 71, 77, 79, 81, 82, 83, 84, 85 | Matching words on all three tracks | Main comparison, with offset sensitivity checks |
| 68, 69, 72, 74, 76, 78, 80 | One cue inferred from sound | Separate sensitivity check |
| 73, 75 | No usable count | Check refusal of shared edits without sync |

The existing episode 98 export bounds were 113 to 2,171 seconds.
The trial kept its scripted edits out of the baseline and did not
use them as editorial targets. Earlier episodes test a new editing
policy on the same show, not accuracy on unseen podcasts. The
[timed conversations](timing-corpus.md) test damage to known speech,
not the producer's intended cuts. Count conversations, not microphones.

The [frozen protocol](https://github.com/linuxmatters/jive-studio/blob/85c09beb9ae3a241ba35d779b25984ffd61db083/experiments/firstcut/README.md#protocol-fixed-before-the-historical-comparison)
required positive controls and rejected methods that damaged protected
speech, laughter, breaths or replies. It kept uncertain speech intact.
The draft was a separate project, not a queue of proposed cuts to approve.

## Podcast results

We used one set of processed recordings per episode. We excluded raw
tracks and the short `81s` demonstration. We reused the prepared episode
98 without its scripted cuts. We prepared the 18 complete trios from
`../jive-vocals/testdata/corpus-0.6.1/out/` once each. We recorded hashes
of the code, tools, thresholds and [cue table](passage-joins.md#individual-episodes)
before scoring the historical comparison. We did not adjust the rules
after seeing those results.

For each historical episode with cues, we started 120 seconds after
the count-in and stopped 10 ms before the shortest aligned track ended.
These trial windows exclude the count-in, not necessarily every setup
remark. They can omit programme speech. They are not suggested trims.

Use episode 98 for development, not a historical score. Between 113 and
2,171 seconds, Studio shortened four of 69 gaps over one second, leaving
600 to 730 ms. The fixed comparison shortened six. Context removed
3.60 seconds versus 2.57 seconds for the control. Studio removed one of
13 marked hesitations, 580 ms on Martin's microphone with no other voice
detected. The edit removed that time across all tracks. It left all 32
immediate repeats and deferred the seven-word restart. The second attempt
came 15.86 seconds later, with other sound in between.

For the [nine matched episodes](#evidence-for-a-draft),
the original editor had 185 pause markers, 178 hesitations, 242 immediate
repetitions, two restarts and 75 overlaps in the trial windows. A pause
marker and a gap between timed words are different populations. We
assessed the same 520 gaps with both pause methods:

- 400 lacked clear evidence, 12 clear waits exceeded three seconds and
  38 gaps fell within the usual range. The last sound check ruled out
  another 65. Context shortened five gaps, including one handover, by
  3.47 seconds in total. The fixed control shortened 25 by 5.72 seconds.
- Isolation accepted nine of 178 hesitation markers, removing 5.71
  seconds instead of the unprotected control's 95.66 seconds. Neither
  duration is a measure of the work saved.
- Of 942 candidates, 914 stayed, 14 changed and 14 went to review.
  The latter comprise the 12 waits and both restarts, or 2.58 checks
  per hour. These are proposed checks, not measured producer actions.

The seven episodes with one inferred cue form a separate check. Across
4 hours 9 minutes the draft shortened five gaps within turns and removed
eight hesitations. It left 718 candidates alone and flagged two waits
and one restart, or 0.72 checks per hour. The fixed pause method would
have removed 4.64 seconds in 18 cuts instead of 3.35 seconds in five.
The unprotected marker rule would have removed 75.97 seconds instead
of 4.97. These episodes had 104 original pause markers and 96 overlaps.

### Results by episode

Episode 98 is development. The next nine rows have matching count-ins.
The final seven each have an inferred cue. In the gap and filler
columns the first number counts edits and the second counts candidates.
Fixed counts cuts the one-second control would make on the same gaps.
The two repeat counts are immediate repeats and later restarts. We kept
every immediate repeat and referred every restart for review. The other
reviews are long waits. Cost covers opening a prepared project, choosing
edits and writing the new files, not recognition.

| Episode | Gaps | Fixed | Fillers | Repeats | Applied/review/kept | Reviews/h | Removed (s) | Cost (s) | Peak MiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 98 | 4/69 | 6 | 1/13 | 32/1 | 5/1/109 | 1.75 | 4.18 | 0.20 | 53.3 |
| 70 | 0/56 | 2 | 0/19 | 34/0 | 0/1/108 | 1.64 | 0 | 0.22 | 62.7 |
| 71 | 0/54 | 1 | 0/19 | 28/0 | 0/1/100 | 1.87 | 0 | 0.18 | 61.2 |
| 77 | 1/57 | 4 | 1/15 | 18/0 | 2/0/88 | 0 | 1.24 | 0.21 | 62.7 |
| 79 | 1/64 | 5 | 0/18 | 24/1 | 1/4/102 | 6.93 | 0.51 | 0.19 | 51.8 |
| 81 | 0/48 | 2 | 5/25 | 21/1 | 5/5/85 | 8.78 | 3.26 | 0.20 | 49.6 |
| 82 | 3/49 | 6 | 2/13 | 23/0 | 5/1/79 | 1.81 | 3.54 | 0.18 | 53.3 |
| 83 | 0/76 | 2 | 0/17 | 40/0 | 0/0/133 | 0 | 0 | 0.27 | 71.4 |
| 84 | 0/65 | 3 | 1/20 | 35/0 | 1/1/118 | 1.44 | 0.63 | 0.21 | 59.0 |
| 85 | 0/51 | 0 | 0/32 | 19/0 | 0/1/101 | 1.73 | 0 | 0.22 | 61.0 |
| 68 | 0/39 | 2 | 2/23 | 21/0 | 2/1/80 | 2.19 | 1.23 | 0.15 | 41.3 |
| 69 | 0/43 | 2 | 1/16 | 21/0 | 1/1/78 | 1.85 | 0.56 | 0.17 | 56.6 |
| 72 | 0/41 | 0 | 1/17 | 33/0 | 1/0/90 | 0 | 0.52 | 0.18 | 52.3 |
| 74 | 1/54 | 3 | 2/19 | 45/1 | 3/1/115 | 1.50 | 1.84 | 0.21 | 58.0 |
| 76 | 1/76 | 3 | 1/31 | 43/0 | 2/0/148 | 0 | 1.19 | 0.26 | 66.7 |
| 78 | 2/81 | 6 | 1/20 | 22/0 | 3/0/120 | 0 | 2.26 | 0.21 | 54.8 |
| 80 | 1/33 | 2 | 0/21 | 34/0 | 1/0/87 | 0 | 0.72 | 0.20 | 57.9 |

Episodes 73 and 75 lacked usable cues. Both attempts stopped with
`set a sync point on every microphone first`. Neither wrote a draft.
No recording was missing. Across the 16 historical windows with cues,
Studio removed 17.50 seconds in 9 hours 35 minutes. Episode 81 had the
most review requests. Episode 83 had no requests and no edits despite
133 candidates. We do not know how many merited an edit.

### How sensitive are the cuts to sync?

**Check sync before generating a draft.** If a cue needs correction,
adjust a copy of the baseline and generate a new draft. Moving a cue
after a cut does not recalculate the edit.

For each historical cut we moved one microphone at a time by 90 ms
in either direction. On the ten shortened pauses, no timed word or
10 ms block reaching -70 dBFS entered the cut in 30 original and 60
shifted microphone checks. The fixed control also passed all 129
original and 258 shifted checks.

For the 17 isolated fillers the other two microphones passed all 34
original and 68 shifted checks. In contrast, taking every filler marker
would encounter sound on 161 of 650 checks of the other microphones
and timed words on 16. With shifted cues those counts rose to 319 and
33 out of 1,300.

At the original cues each isolated cut contained exactly one complete
timed filler. When we moved the **speaker's own** cue but kept the cut,
all 34 shifts left part of the timed filler behind. None reached another
timed word. That is a risk when changing sync after editing, not evidence
that the original cuts clipped speech. Only the machine timings and levels
are available for these episodes. We cannot count lost unlabelled speech.

## Independent speech checks

With known inputs the contextual rule reduced two-second gaps to 600 ms
within a turn and 800 ms at a handover. The hesitation rule removed
980 to 1,560 ms around a known 520 ms sound. The negative controls
included a quiet reply, untimed sound, a nearby breath, a shifted onset,
missing measurements, a repeated emphasis and a reply between attempts.
None produced a cut. Existing cuts, mutes and corrected words took
precedence over competing edits.

We also ran the frozen command on three generated 25-second recordings.
It removed the predicted intervals at 6.90 to 8.30, 17.20 to 18.40 and
19.37 to 19.95 seconds, rounded to the nearest playback frame. It kept
a second filler with a quiet overlapping signal on another microphone
and a pause containing three untranscribed bursts. The 44.1 kHz draft
matched all 962,262 expected samples in both formats. Restoring the
first pause brought the length to 1,024,002 samples.

For the [scripted pair](prepared-pair.md), Studio left the immediate
repeat, flagged the 4.15 second wait and the later restart, and made
no edit. Both exports matched their respective originals byte for byte.

We reused the [HCRC Map Task recordings and human annotations](timing-corpus.md#sources-and-terms)
and the [eight complete dialogue transcripts](prepared-events.md). We used
q1ec1 and q2ec1 for development. We scored q3ec1 to q8ec1 once with the
frozen rules. These six conversations contain 2,760.338 seconds of speech
and pauses. The labels did not drive the decisions. They are not editorial
judgements. We counted gaps in annotation longer than 1 ms separately
from damage. The 12 gaps totalled about 605 ms across the microphones.
None intersected a proposed marker cut or overlap mute.

**Neither pause method nor isolation made any cut on these six dialogues.**
Both pause methods kept 363 gaps and deferred two. Isolation declined
the only hesitation marker. Eight immediate repetitions remained. Zero
applied edits provide no positive evidence of safe automatic cuts on
natural speech. The recogniser and marker rules identified only one
candidate among 57 labelled fillers.

For comparison, cutting the one exact hesitation marker would have
removed only part of the intended filler and intersected five words
on another microphone. Muting the joining voice on all 22 overlap
markers would have affected labelled words in every case, 90 distinct
units in total. Neither control is an editor action.

### Can unexplained sound identify coughs?

No. The detector measured 10 ms blocks and set each microphone's gate
12 dB above its 20th percentile, limited to -50 through -35 dBFS. It
joined gaps up to 50 ms and required a 100 to 800 ms burst with 100 ms
of quiet on both sides and a peak 10 dB above the gate. The second rule
excluded words within 80 ms on that microphone. The third also required
a peak in the first 100 ms and a final 50 ms at least 6 dB quieter.

| Rule | Bursts | Hit speech, laughter or breath | Distinct coughs touched out of 35 |
| --- | ---: | ---: | ---: |
| Sound alone | 777 | 726 | 12 |
| No nearby machine word | 107 | 69 | 10 |
| Also fast onset and decay | 41 | 25 | 6 |

Of the 107 unexplained bursts, 34 touched speech, 19 breaths and 17
laughter. Categories overlap. Another microphone carried speech during
38. Only one cough fell entirely within a proposed mute. In q6ec1,
25 of 42 bursts touched protected labels. On episode 98 the same rules
found 393, 166 and 102 bursts respectively. A second voice had timed
words during 104 of the 166. None became a prompt or mute.

The historical trial found 2,617 unexplained bursts. Of these, 1,727
coincided with a timed word on a different microphone. Episode 76 alone
would have generated 307 prompts. The table shows successively stricter
filters on the same bursts. All stayed in the recordings. The final column
shows elapsed time to prepare all three presenter tracks and save the
baseline, not time spent detecting bursts.

| Episode | Sound alone | No nearby word | Also fast decay | Preparation (s) |
| --- | ---: | ---: | ---: | ---: |
| 68 | 345 | 146 | 66 | 63.1 |
| 69 | 374 | 156 | 89 | 92.3 |
| 70 | 327 | 124 | 77 | 99.1 |
| 71 | 320 | 133 | 88 | 72.1 |
| 72 | 338 | 179 | 117 | 76.8 |
| 73 | No sync | | | 60.4 |
| 74 | 373 | 157 | 96 | 96.3 |
| 75 | No sync | | | 81.0 |
| 76 | 570 | 307 | 209 | 99.0 |
| 77 | 340 | 146 | 85 | 75.1 |
| 78 | 421 | 260 | 162 | 93.6 |
| 79 | 328 | 152 | 103 | 75.5 |
| 80 | 377 | 140 | 79 | 87.2 |
| 81 | 284 | 120 | 75 | 85.0 |
| 82 | 276 | 96 | 60 | 108.6 |
| 83 | 467 | 220 | 131 | 125.1 |
| 84 | 385 | 168 | 103 | 115.7 |
| 85 | 303 | 113 | 69 | 95.9 |

An injected pulse changed exactly 6,400 of 40,000 frames in the
controlled mute. The other voice stayed. Independent sample checks
also passed on the intact and muted dialogue renders, including the
gain reduction on q8ec1. Muting the intended track works. Identifying
what to mute is the problem.

## Playback and export

We repeated the decision calculation from each prepared project. We
compared the complete decision logs byte for byte, then compared the
reopened cuts, cues, recordings, transcript, bounds and corrections.
An existing destination stopped the command without overwriting it.

For each of the 13 changed drafts we opened a disposable copy in the desktop code
under a virtual display with no sound output. We compared both channels
of the 22,050 Hz playback stream with a separate source mask, including
the join ramps, late seeks and the final frame. We previewed each cut,
used Restore on the first, then reopened and repeated the checks without
inference. Later edits stayed on their original passages. The restored
FLAC and WAV samples agreed. A separate control combined adjacent cuts,
two different muted voices, a manual cut and a transcript correction.
Across the podcast drafts we checked 32 previews before Restore and
19 afterwards. The two passes covered 1,303,366,435 stereo frames.

For example, the episode 98 programme played for 45,286,729 frames.
Restore put back 17,640 frames, or 800 ms. These checks test what
Studio sends to the audio device. They do not test how the joins sound.

We chose episodes 98, 70, 71, 77 and 68 before comparing the historical
drafts. We decoded the original tracks separately with libsndfile 1.2.2.
We aligned them by their cues, summed them, omitted the selected samples,
applied the 22-sample ramps on retained audio and calculated peak gain
and 24-bit rounding independently of Studio. All 1,731,646,276 samples
across 20 files matched, including both copies of each mix. The unedited
controls in 70 and 71 also produced byte-identical files.

## What recognition can and cannot verify

We transcribed each pair of FLAC files locally using the
[same recogniser](prepared-compute.md). The [scorer](https://github.com/linuxmatters/jive-studio/blob/85c09beb9ae3a241ba35d779b25984ffd61db083/experiments/exportstudy/README.md)
starts with retained presenter words. It excludes misses and ambiguous
matches in the original mix, then ambiguous matches in the draft.
Only words found in both mixes qualify for the final timing check.

| Episode | Retained words | Original missed | Original ambiguous | Draft ambiguous | Missing in draft | Start off by more than 100 ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 98 | 5,538 | 120 | 258 | 1/5,160 | 3/5,159 | 3/5,156 |
| 70 | 6,429 | 115 | 403 | 0/5,911 | 0/5,911 | 0/5,911 |
| 71 | 5,263 | 71 | 292 | 0/4,900 | 0/4,900 | 0/4,900 |
| 77 | 5,636 | 109 | 244 | 6/5,283 | 22/5,277 | 5/5,255 |
| 68 | 4,723 | 112 | 200 | 0/4,411 | 3/4,411 | 0/4,408 |

All 18 immediate neighbours of the nine cuts matched within tolerance.
All four removed filler tokens matched the original mix and none matched
the draft. None met the scorer's four-character distinctiveness rule.
The trial bounds split two words each in 70 and 77 and one in 68.
No automatic cut split a timed word in these five episodes.

Of 1,000 retained words in overlaps, the original mix missed 277 and
gave 90 ambiguous matches. Of the remaining 633, the draft missed one
in 98. Two of the 632 matched starts moved beyond tolerance, both in 77.
This is why a mix transcript alone cannot establish that a quiet reply
survived.

Episode 77 had the most apparent regressions. We compared every missing
or shifted word with its projected place in the draft, including 300 ms
on either side. **All 36 windows were sample-identical** after adjusting
for the planned cuts. The nearest was over 21 seconds from a join.
The recogniser changed its output, not the sound at those positions.

To check the saved comparison for a different episode in the
[historical checkout](https://github.com/linuxmatters/jive-studio/tree/85c09be),
change the episode number below. The command reads the existing transcripts.

```sh
ep="$PWD/renders/first-cut-sXGvAQEb/episodes/77/comparison"
go run ./experiments/exportstudy "$ep/Draft.jive" "$ep/asr/0.json" "$ep/asr/1.json"
```

## Cost and reproduction

Run this historical protocol from [revision 85c09be](https://github.com/linuxmatters/jive-studio/tree/85c09be) in a disposable checkout. The automatic-draft and export comparison commands have been retired.

We used Linux x86-64, Go 1.27.5, a Ryzen AI Max+ 395 with Radeon 8060S,
Mesa RADV, Vulkan, CrispASR 0.8.61 and Cohere Transcribe 2 2B Q8_0 with
eight threads. The transcription helper denied network sockets. Some
jobs overlapped on the same machine. These are elapsed times and peak
resident memory, not isolated benchmarks or measures of GPU memory.

- Preparing 54 historical tracks and opening the cached episode 98 took
  26 minutes 42 seconds, peaking at 2.25 GiB. Counting and choosing edits
  on a prepared episode took a median 1.08 ms, excluding file access.
- Across the five export comparisons, checking and exporting both projects
  took 5.37 to 7.67 seconds per pair, peaking at 2.74 GiB. Recognising
  both FLACs took 80 to 114 seconds per pair, peaking at 2.25 GiB.
- The build, tests, race detector and lint checks passed. We checked the
  100 original input and project hashes again, along with the dialogue
  inputs and frozen rules. All matched.

To make a fresh draft from an existing project, use the
[experiment command](https://github.com/linuxmatters/jive-studio/blob/85c09beb9ae3a241ba35d779b25984ffd61db083/experiments/firstcut/README.md). To repeat
the checks locally, run these commands from the repository root in the
development shell. The private scripts need the trial directory. The
first two commands do not need the recordings.

```sh
go test -count=1 ./experiments/firstcut
go test -race -count=1 ./...
export D="$PWD/renders/first-cut-sXGvAQEb"
sha256sum --quiet -c "$D/frozen.sha256" "$D/sources.sha256"
bash "$D/verify/run" "$D/episodes/98"
ep="$D/episodes/98/comparison"
out=$(mktemp -d "$D/recheck-XXXXXXXX")
bash experiments/transcription/prepare.sh "$out" "$ep/Baseline.flac" "$ep/Draft.flac"
go run ./experiments/exportstudy "$ep/Draft.jive" "$out/0.json" "$out/1.json"
```

## What to learn from a producer

Start with the [short listening comparison](#listen-to-the-comparison).
Which cuts would you restore or move? Did a shortened pause change
the meaning or the rhythm? Was a deferred passage worth interrupting
the edit for? Note distractions in the continuous excerpts too.

Then compare a complete draft with a normal edit. Record time spent
finding missed edits, repairing cuts and checking the result separately
from preparation and export. Do not treat the small review count as
proof that a producer can finish in ten minutes. The subsequent
[historical study](historical-edits.md) measured agreement with published
timing, not editorial quality. Collect producer examples of missed edits
before changing thresholds or adding another detector.
