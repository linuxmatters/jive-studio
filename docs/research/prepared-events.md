# Which speech events did the markers find?

20 December 2026. **Keep the existing speaker rules.** The broad rules
found 68 of 120 labelled fillers and repetitions instead of eight. They
also raised the number of unmatched prompts from one to 42 in 46 minutes.
No listener judged these passages for editorial relevance. Finding a sound
does not mean it distracted anyone. The [80% editorial coverage target](prepared-review.md#what-still-needs-ears)
and editorial false alarms per hour remain unscored.

## Reference and method

We used both microphones throughout eight [HCRC Map Task
dialogues](timing-corpus.md#sources-and-terms), not just the short word
timing excerpts. We split each original stereo recording into two mono
files without changing level, sample rate or duration. We kept the other
speaker's voice audible on each microphone. For all eight pairs the
median left/right level difference during the giver's words favoured
the left by 18.7 to 30.8 dB. During the follower's words it favoured the
right by 10.8 to 23.2 dB.

We used q1ec1 and q2ec1 for development (646.54 seconds). We reserved
q3ec1 through q8ec1 for one comparison after fixing the rules. These
are six other conversations with 12 different speakers, not 12
independent conversations. We checked the participant IDs in
`Data/corpus-resources/maptask-corpus.xml`. The dialogues reuse maps.
We did not use [PodcastFillers](https://podcastfillers.github.io/license/).
Adobe limits use of the metadata to academic research and teaching.

[Branigan, Lickley and McKelvie, section 1.2](https://www.internationalphoneticassociation.org/icphs-proceedings/ICPhS1999/papers/p14_0387.pdf)
describe manual disfluency coding with a waveform, spectrogram and
replay. The [word times](timing-corpus.md#what-the-labels-mean) are
hand-segmented. We took:

- **Fillers:** timed `tu` tokens "uh", "um", "er", "erm", "eh" or "ehm".
  These matched six of six `fp` tags in development and 57 of 66 held
  out. The remaining nine were "mm", which can acknowledge a speaker.
- **Repetitions:** each `disf` marked `r`, including nested repairs,
  from its start to the interruption point (`ip`). This covers the first
  attempt, including fragments. We did not treat insertions,
  substitutions or deletions as labelled programme restarts.
- **Other sounds:** `noi` marked `breath`, `inbreath` or `outbreath`
  together, plus `laugh` and `cough`. We do not know that these labels
  cover every audible sound.

The [scorer](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/cmd/eventstudy/main.go) compares the same Cohere 2B
CPU transcript and 10 ms levels in each run. Match once in order on the
same microphone, separately by type. Require overlapping ranges and
starts within 250 ms, as in the [marker comparison](marker-placement.md#counts-and-omissions).
Timing, not spelling, identifies a match. This does not prove correct
edges or a successful first audition.

## Speaker markers

The [baseline](../../internal/review/speaker.go) checks duration and
punctuation as well as level. **Level** changes only the -30 dBFS gate.
Sort all 10 ms levels per track, subtract 12 dB from the 95th percentile
and limit the result to -50 through -30 dBFS. **Broad** uses that gate
and accepts all four baseline filler spellings with ordinary word
support. It drops the comma, positive gap and minimum pair duration for
single-word repeats. It lowers the restart minimum from six matching
words to three. Neither method changes a word, time or recording.

In development the baseline found 0/6 fillers and 5/20 repetitions
from 0 and 5 prompts. Level found 3 and 7 from 3 and 9 prompts.
Broad found 5 and 9 from 5 and 12 prompts. The three methods also
proposed 0, 1 and 4 possible restarts. These lack a reference.

### Held-out conversations

We scored 2,760.338 seconds of conversation. Recall is the fraction of
labels found. Precision is the fraction of prompts matched to labels.
Brackets give 95% Wilson intervals in percent. These describe event
counts, not uncertainty across new speakers. Events within a recording
are correlated. Unmatched prompts per hour measure review workload
against these labels, not listener-confirmed false alarms.

| Event | Rules | Recall [95%] | Precision [95%] | Unmatched per hour |
| --- | --- | ---: | ---: | ---: |
| Filler | Baseline | 1/57 [0.3 to 9.3] | 1/1 [20.7 to 100] | 0 |
| Filler | Level | 3/57 [1.8 to 14.4] | 3/4 [30.1 to 95.4] | 1.3 |
| Filler | Broad | 45/57 [66.7 to 87.5] | 45/73 [50.2 to 71.9] | 36.5 |
| Repetition | Baseline | 7/63 [5.5 to 21.2] | 7/8 [52.9 to 97.8] | 1.3 |
| Repetition | Level | 14/63 [13.7 to 33.9] | 14/22 [43.0 to 80.3] | 10.4 |
| Repetition | Broad | 23/63 [25.7 to 48.9] | 23/37 [46.1 to 75.9] | 18.3 |

One speaker, the q8ec1 giver, supplied 31 of the 57 fillers. Broad
found 29 of those 31. On the other microphones it found 16/26 with
41 prompts. Broad found more repetitions than the baseline in five
conversations. Both missed all three in q6ec1. Broad proposed six
possible restarts against none for either other method. The corpus
cannot establish whether these were retakes.

The same held-out levels and transcripts took 0.95 ms for baseline
speaker detection, 38.70 ms for Level and 37.03 ms for Broad in one
run, excluding decoding. Neither alternative needs more inference.
Across both splits, completed CPU transcriptions took 903.79 seconds
of inference. The first process stopped with signal 15 after q5ec1.
We ran q6ec1 to q8ec1 separately. The total excludes the interrupted
track attempt, loading and decoding.

## Sound without text

The [original diagnostic](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/cmd/markers/main.go) looks outside timed
words for runs of at least 200 ms above or at -45 dBFS. The alternative
sets that threshold 6 dB above the microphone's 20th percentile, limited
to -60 through -40 dBFS. We matched against the three types together
to prevent counting the same prompt twice. These are **untyped** prompts.
Finding a laugh here does not mean the detector recognised laughter.

In development the fixed gate found 5/77 breaths, 4/5 laughs and 0/1
cough with 22 prompts. The alternative found 28, 5 and 1 with 124.

| Held-out sound | Fixed gate [95%] | Background gate [95%] |
| --- | ---: | ---: |
| Breath | 47/556 [6.4 to 11.1] | 187/556 [29.8 to 37.7] |
| Laughter | 26/45 [43.3 to 71.0] | 40/45 [76.5 to 95.2] |
| Cough | 6/35 [8.1 to 32.7] | 20/35 [40.9 to 72.0] |
| Prompts matching any of these | 79/384 [16.8 to 24.9] | 247/630 [35.5 to 43.1] |

The background gate found more of each sound, but 383 of its prompts
matched none of the three. They can include other noises or speech
missing from the transcript. Keep both diagnostics out of the interface.
Ask a producer to mark distracting events in continuous unseen excerpts
before testing a wider set of prompts.

## Eight old misses

We used the [pilot's original token indices](marker-placement.md#counts-and-omissions)
only for diagnosis. Baseline and Level gave the same 51 speaker prompts
on the processed episode. Neither matched any of the eight by type and
start. Broad proposed 117 (57 fillers, 56 repetitions, four possible
restarts) and matched four:

- Two of four fillers survived recognition but failed the baseline
  duration check. Broad found both. The other two became ordinary words.
- Broad found the short pair and the pair with no gap. It could not
  recover the third occurrence. It marked a filler rather than a
  repetition at the other repeated run.
- All three rules treated the short restart as a repetition. The transcript
  lost the intervening word. A lower phrase minimum cannot restore it.

The two original possible restarts have matching sequences of seven
and ten words. The marker now carries the second range separately:
115.66 to 117.34 s and 133.20 to 135.02 s, then 1598.16 to 1600.45 s
and 1602.52 to 1605.61 s. Check both by ear. We did not use the
unopened listening exercise.

## Reproduce on Linux

Run this historical protocol from [revision 363f5ee](https://github.com/linuxmatters/jive-studio/tree/363f5ee) in a disposable checkout. The event study command and its full-dialogue extractor have been retired.

Use both the [Map Task downloads](timing-corpus.md#reproduce-locally)
and the [replication set](prepared-benchmark.md), plus
the [CPU runtime and weights](transcription-trial.md#reproduce-the-comparison).
From the development shell at the repository root, use a fresh output
directory for inference. For saved runs, skip to the scoring commands.

```sh
set -eu
umask 077
out=renders/prepared/events
mkdir -p "$out"
go run ./experiments/transcription/maptask events
cpu="$PWD/bin/asr/avx512/libcrispasr-linux-x86_64-avx512"
export CGO_CFLAGS="-I$cpu/include" CGO_LDFLAGS="-L$cpu/lib"
export LD_LIBRARY_PATH="$cpu/lib:$(dirname "$(g++ -print-file-name=libstdc++.so.6)"):${LD_LIBRARY_PATH:-}"
export OMP_NUM_THREADS=4 OPENBLAS_NUM_THREADS=1 GOMAXPROCS=4
go build -tags crispasr -o "$out/transcribe" ./cmd/transcribe
taskset -c 6-9 "$out/transcribe" cohere "$out" "$out"/q?ec1.?.wav
```

We restricted the eight recognition threads to four logical CPUs.
Choose four available CPUs for the local machine.

```sh
go run ./cmd/eventstudy dev
go run ./cmd/eventstudy test
go run ./cmd/eventstudy episode >renders/prepared/events/episode.json
```

Sum each method and type over the CSV rows. Count duration once per
conversation, not per microphone. The sound rows repeat the total
prompt count for each type. Count that column only once per microphone
and method. The last command needs the private processed sources and
saved 2B pass. It returns the baseline, Level and Broad speaker ranges
in order, without writing to the original review.
