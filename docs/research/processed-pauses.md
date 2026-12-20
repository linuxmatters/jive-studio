# Finding pauses after Jive Vocals

Use one level threshold calculated from the programme to **find gaps**.
Leave noise removal to Jive Vocals. The simple check found quiet audio
at the centre of all 102 inferred historical reductions and all 24
previously selected quiet gaps in episode 98. These examples favour
clear gaps. They do not measure recall across an entire show.

**Do not shorten every gap the detector finds.** Across eight shows,
leaving half a second would shorten 655 passages where the release
appears to have kept the timing. Checking each microphone as well
would still shorten 623 of them. The next question is which pauses
interrupt the conversation, not how to remove more noise.

## What went into the detector

On 20 December 2026 we checked 51 processed FLACs against the hashes
in their projects and the Jive Vocals outputs. All matched. All 51
processing reports recorded noise removal and an enabled soft speech
gate. The detector did not need the reports.

We used the [aligned programmes](historical-edits.md#corpus-preparation-and-provenance)
from episodes 68 to 85 except 73 and 75, which lacked alignment.
We also used the [episode 98 baseline](episode-export.md#episode-98)
before any scripted cuts. Across 17 programmes we measured 36,556.57
seconds, just over ten hours. We did not use raw microphones, the
`81s` demos, amplified loops or the external speech corpus.

The Go probe decoded the original 44.1 kHz samples, aligned them using
the project cues and summed the three voices in floating point. No
resampling, filtering, gain changes or added noise. The initial run
stopped on episode 98 because two microphones ended before the project
end. We limited analysis to the last complete 10 ms block shared by
all presenters. That excluded the final 1.51 seconds of episode 98.
The other 16 programmes and the separate music check reproduced their
first outputs byte for byte. We froze predictions before scoring.

## Two checks on the same gaps

1. Measure root mean square level in 10 ms blocks. Use Otsu's method
   to split non-zero levels in decibels into two groups. Use the
   midpoint of their means as the threshold for the whole programme.
   Count exact zeros as quiet. The mix thresholds ranged from -43.88
   to -39.34 dBFS. These are measurements, not suggested settings.
2. Find continuous quiet runs of at least 200 ms. Exclude programme
   edges and mark runs over three seconds for review. Exclude known
   music from the calculation and skip runs within 150 ms of music.
3. Test a centre cut that leaves 500 ms. Repeat with 1,000 ms as a
   comparison. Require at least 100 ms of shortening. Reject any cut
   within 100 ms of a timed word. Both durations are experimental
   controls, not proposed defaults or simulations of Audacity.
4. Compare those proposals with the subset where every microphone
   also stayed below its own calculated threshold throughout the cut
   and 100 ms on either side. Use the same calculation as for the mix.

| Across 17 programmes | Leave 500 ms | Leave 1,000 ms |
| --- | ---: | ---: |
| Before checking word times | 2,667 | 459 |
| Mix and word check | 2,611 | 446 |
| Also check each microphone | 2,290 | 407 |
| Seconds removed with both checks | 865.62 | 193.98 |

The probe marked 102 waits for review across the 17 programmes.
These are unrelated to the 102 historical reductions below.
Of the 321 extra rejections at 500 ms, 197 crossed a microphone
threshold inside the proposed cut. The other 124 crossed it only in
the surrounding 100 ms. A disagreement does not identify a sound.

We also tested the [arranged master](episode-mix.md) separately.
That check used the 48 kHz mix, its existing 16 kHz microphone copies
and four marked music clips. Neither the 152 mix proposals nor the
108 passing the microphone check touched music at 500 ms. This tests
known placements, not recognition of unmarked music.

## How often did we find the same gap?

The [historical maps](historical-edits.md) identify reductions between
two matching sounds. The release combines manual edits and automatic
truncation. We cannot identify the operation or the precise splice.
Both the mapping and the earlier episode 98 selection favoured quiet
passages. Neither used these new proposals.

We counted a detection when a run covered the midpoint between the
two sounds. For a shortening, the entire proposed cut had to fit
between them. We counted at most one cut per gap, using the longer
of two in one episode 77 gap. No cut counted towards two gaps.

| Reference | Gaps | Midpoint detected | Mix, 500 ms | Also microphones, 500 ms | Mix, 1,000 ms | Also microphones, 1,000 ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Episodes 71, 77, 79, 81 | 45 | 45 | 37 | 27 | 25 | 21 |
| Episodes 82 to 85 | 57 | 57 | 52 | 44 | 26 | 24 |
| Episode 98, natural quiet intervals | 24 | 24 | 24 | 24 | 5 | 5 |

For episode 98 we used the original coordinates of 24 quiet intervals
from the [earlier controls](historical-edits.md#what-the-measuring-method-could-recover),
not the modified audio or the planted reductions. All were between
600 and 2,200 ms with strong sounds on either side.

Of the 102 historical gaps, the 500 ms mix rule left nine long waits,
three short runs and one near a word. The microphone check rejected
another 18. Only nine of the 89 mix cuts and seven of the 71 passing
both checks matched the inferred reduction within 50 ms.

### What else would change?

As a further check after scoring, we used the original map comparison
to look for **unchanged time** between matched sounds. This is not
a judgement that the sound survived or that the producer preferred it.
The following counts are proposed cuts on the eight historical shows,
not unique gaps. The episode 77 pair counts twice.

| Rule | Proposed | Overlap an inferred reduction | Timing unchanged in release | Unresolved or outside map |
| --- | ---: | ---: | ---: | ---: |
| Mix, 500 ms | 1,202 | 90 | 655 | 457 |
| Also microphones, 500 ms | 1,078 | 72 | 623 | 383 |
| Mix, 1,000 ms | 229 | 51 | 24 | 154 |
| Also microphones, 1,000 ms | 208 | 45 | 22 | 141 |

Of the 655 proposals on apparently unchanged time, 632 came from
quiet runs shorter than 1.1 seconds. The one-second rule would leave
those alone but miss many reductions too. The maps cannot classify
most proposals from the one-second rule. Neither rule establishes
an ideal duration.

## Would the cuts remove quiet sounds?

We lack human labels for these recordings. An independent search
selected bursts without seeing the detector output. It used sound
levels, repetition in the waveform and proximity to speech. These
are examples to inspect, not verified breaths or replies.

- Of 78 breath-like sounds, the 500 ms mix rule touched 14. The
  microphone check protected four of those. The one-second rule
  touched three with or without the extra check.
- Of five untimed sounds resembling replies, both 500 ms checks
  would remove 70 ms of the same 180 ms example. Neither one-second
  check touched it. A tonal noise can resemble a reply.
- All intersections involved the faint subset. No cut touched any
  of five timed reply examples. They share the transcript with the
  detector and are not an independent test of recognition.

Check these sounds by ear before treating them as errors. Keep the
microphone measurements as warnings. The [timing study](conversational-timing.md)
separated handovers from pauses within a turn and compared which
gaps to shorten separately from how much time to leave.

## Local listening and evidence

Open the private page on the study machine. It contains 12 unedited
clips, about 72 seconds in total. The first six span different lengths
of historical gaps, chosen independently of the detector. The other
six deliberately sample ambiguous sounds. Listen for what is audible
and decide whether to shorten the pause. Download
`jive-gap-answers.json` before closing or reloading. Browser tests
verified playback and the download, not listener preferences.

```sh
D=renders/processed-SEGDxs0Z
xdg-open "$PWD/$D/Listen.html"
sha256sum --quiet -c "$D"/{sources,frozen,pred,evidence,_sounds/sounds}.sha256
python3 -B "$D/score.py"
python3 -B "$D/diagnostics.py"
```

The private probe used Studio at `7c21ebe`. The frozen method and
evidence manifests start with `a80355b4e3e6b570` and `02db6d7a5cba7fd6`.
See `protocol.md`, `_ref/README.md` and `_sounds/method.md` for selection
and clocks. The historical timing check is in `clock.txt`. We changed
neither Studio nor the source audio.
