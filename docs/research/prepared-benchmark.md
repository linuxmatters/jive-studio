# Word timing on separate microphones

20 December 2026. **Keep the original word times.** On two unseen
conversations, Nano placed both edges within 100 ms on 214/233 words,
against 205/233 for Cohere 2B. The ranking reversed on development.
Neither model reached 95% for starts on the unseen recordings. Only
Nano reached 90% for both edges among the four recognisers.
Filtering likely duplicate speech from a **copy** reduced insertion
errors. Keep the source transcript because the copy also lost matches.

## Final comparison

We fixed the methods before running the four held-out tracks. They totalled
235.2 seconds of input from 117.6 seconds of conversation. The timing columns
give counts out of **233 reference words**, followed by 95% Wilson intervals
in percent. These intervals treat words as independent. Words in the same
conversation are correlated. Do not use the intervals as uncertainty bounds
for new speakers or podcasts.

| Method | Sub / missing / inserted | WER | Partner | Unplaced | Timed | Starts | Both | Inference (s) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Cohere 2B | 9 / 4 / 115 | 54.9% | 94 | 0 | 229 | 216 (88.6 to 95.4) | 205 (83.2 to 91.6) | 15.03 |
| Nano | 10 / 3 / 123 | 58.4% | 109 | 0 | 230 | 221 (91.2 to 97.0) | 214 (87.6 to 94.7) | 4.02 |
| Parakeet | 13 / 4 / 159 | 75.5% | 74 | 1 | 229 | 122 (46.0 to 58.7) | 68 (23.7 to 35.3) | 16.75 |
| Whisper small.en | 26 / 11 / 116 | 65.7% | 11 | 49 | 190 | 33 (10.3 to 19.2) | 13 (3.3 to 9.3) | 10.33 |

Compared with 2B, Nano gained 11 ranges and lost two. Its two dialogues
scored 101/112 and 113/121, against 96/112 and 109/121 for 2B. Of 220
exact matches each, Nano placed 210 ranges and 2B placed 204. Four Nano
substitutions and one 2B substitution passed both edges too.
[Whisper](prepared-alternative.md) left 32 paired words untimed and
missed 11. Its 13 successes represent 6.8% of its 190 timed pairs but
only 5.6% of the reference.

### Changes to the 2B result

The [four separate comparisons](prepared-variants.md) used the same
four tracks. Gains and losses count individual references crossing the
100 ms threshold relative to unmodified 2B.

| Method | Timed / 233 | Starts (gains / losses) | Both (gains / losses) | WER |
| --- | ---: | ---: | ---: | ---: |
| Selective retries | 229 | 215 (0 / 1) | 205 (1 / 1) | 54.9% |
| Three-model agreement | 229 | 215 (0 / 1) | 204 (0 / 1) | 54.9% |
| Acoustic refinement | 229 | 215 (0 / 1) | 198 (2 / 9) | 54.9% |
| Filter likely bleed | 227 | 223 (7 / 0) | 212 (7 / 0) | 12.0% |

The filter removed 102 words. Twelve had previously paired with reference
words. All seven gains came from pairing a reference to a different
occurrence, not from changing any times. Insertions fell from 115 to
15, including six partner matches. Substitutions fell from nine to seven
but omissions rose from four to six. All output remained timed.

### Where placement failed

| Reference group | Words | 2B starts | 2B both | Nano starts | Nano both |
| --- | ---: | ---: | ---: | ---: | ---: |
| Ordinary speech | 189 | 180 (91.2 to 97.5) | 172 (86.1 to 94.3) | 186 (95.4 to 99.5) | 180 (91.2 to 97.5) |
| Short speech | 27 | 20 (55.3 to 86.8) | 18 (47.8 to 81.4) | 20 (55.3 to 86.8) | 20 (55.3 to 86.8) |
| Filled pause | 2 | 1 (9.5 to 90.5) | 1 (9.5 to 90.5) | 1 (9.5 to 90.5) | 1 (9.5 to 90.5) |
| Overlapping speech | 20 | 18 (69.9 to 97.2) | 17 (64.0 to 94.8) | 17 (64.0 to 94.8) | 16 (58.4 to 91.9) |

Within a channel, gaps of 500 ms or more separate runs of words. A run
of one or two words stands in for a short reply. This does not classify
the speaker's intent. The filler tag comes from the corpus. Overlap means
a partner's word intersects the reference word. A repeat is the later
copy of an immediately repeated word within a run. There were no such
copies in the final sample. On development, 2B and Nano each placed
both edges on 2/2 copies (34.2% to 100%). These groups can overlap.
Ordinary words belong to none of the other groups.

## How to read the scores

We used the [HCRC Map Task recordings and human timed units](timing-corpus.md).
Each comparison uses exactly the same two channels per dialogue. Development
uses q1ec1 and q2ec1. We reserved q3ec1 and q4ec1 for the final comparison.
Neither the episode 98 pilot nor constructed examples contribute any words.

The [scorer](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/cmd/wordbench/score.go) matches occurrences in order on
each speaker's own channel. It minimises word edits, then prefers more exact
matches. Ties favour pairing the earliest words, then a deletion before an
insertion. It never uses the times under test to break a tie. One detected
copy of an immediate repeat can therefore map to the wrong occurrence.
We ignore case and outer punctuation except hyphens. We keep fragments,
contractions and filler spellings. There is no number expansion.

- Word error rate (WER) divides substitutions, deletions and insertions
  combined by the number of reference words. It can exceed 100%.
- A start passes if the absolute error is at most 100 ms. Both edges must
  pass on the **same** word for a range to pass. We include substitutions.
  A sequence match does not prove speaker identity or which sound was meant.
- The denominator includes every reference word. Missing words and words
  without a timed span cannot pass. Coverage counts references paired to
  timed output. Unplaced counts **all** untimed output, even insertions.
- An insertion can be real speech on another microphone. The partner count
  checks for the same normalised word on the other speaker's reference
  within 100 ms of the inserted start, in order without reuse. This
  diagnostic depends on the model's timing. It never reduces the error count.

## Development

The four tracks totalled 178.1 seconds. A second run of the three original
models reproduced all 12 transcripts byte for byte. In both tables inference
excludes model loading, weight checks and decoding. Concurrent local work
affects the wall times.

| Method | Sub / missing / inserted | WER | Partner | Unplaced | Timed / 203 | Starts / 203 | Both / 203 | Inference (s) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Cohere 2B | 14 / 1 / 168 | 90.1% | 137 | 0 | 202 | 185 | 179 | 9.73 |
| Nano | 19 / 7 / 165 | 94.1% | 130 | 0 | 196 | 175 | 166 | 4.03 |
| Parakeet | 14 / 3 / 166 | 90.1% | 72 | 0 | 200 | 90 | 57 | 9.22 |
| Whisper small.en | 20 / 16 / 153 | 93.1% | 16 | 6 | 186 | 51 | 25 | 7.67 |

The two Cohere 2B dialogues had 104/121 and 75/82 ranges within tolerance.
Eight of the 14 substitutions passed both edges. Selective retries and
three-model agreement each tied the original on both measures. Independent
acoustic refinement lost four starts and traded 11 previously correct
ranges for one gain. Filtering likely microphone bleed on a copy reduced
insertions to 19 and WER to 17.2%, but increased omissions from one to
three. The copy covered 200 words, with 195 starts and 188 ranges in
tolerance. Filtering changes which words the scorer pairs, not the times
of the words it keeps.

## Separate replication

After the final comparison we specified a further check on eight new
speakers. We reused the same binaries without tuning. We took up to
90 seconds from the beginning of each dialogue, stopping both channels
at the last word boundary that cut no word. We stopped before any unit
spanning multiple words. This shortened the first two samples considerably.

| Method | Sub / missing / inserted | WER | Timed / 459 | Starts / 459 | Both / 459 |
| --- | ---: | ---: | ---: | ---: | ---: |
| Cohere 2B | 56 / 8 / 212 | 60.1% | 451 | 418 (88.1 to 93.3) | 387 (80.7 to 87.4) |
| Nano | 68 / 10 / 222 | 65.4% | 449 | 408 (85.7 to 91.4) | 373 (77.4 to 84.6) |
| 2B filtered | 53 / 12 / 38 | 22.4% | 447 | 427 (90.3 to 95.0) | 396 (82.8 to 89.1) |

Neither target held. Of 459 words, 392 came from the last two dialogues.
All output was timed. Filtering reduced insertions again but added four
omissions. Ten ranges gained and one lost a passing score. The lost range
survived unchanged at 24,180 to 24,530 ms on the q8ec1 follower channel.
The scorer now paired it to the previous instance of the same word.
This is a matching ambiguity, not evidence of a bad edit. In development
the filter did remove one correctly spelt word with both edges in tolerance.

The filtered copy scored 35/55 ranges for short speech (50.4% to 75.1%),
6/12 fillers (25.4% to 74.6%), 2/3 repeats (20.8% to 93.9%) and 71/84
overlapping words (75.3% to 90.7%). For 410.82 track seconds, 2B inference
took 21.36 seconds, Nano 7.23 seconds and filtering another 0.43 seconds.

In the checkout for the [historical benchmark](#reproduce-locally), build
[wordvariants](prepared-variants.md#reproduce-locally) first. The
[extractor](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/experiments/transcription/maptask/main.go) stops at
10,305, 15,340, 89,984 and 89,781 ms for q5ec1 through q8ec1.
Use a fresh output directory for inference. To check saved results,
run only the assignments, directory change and final score command.

```sh
binaries="$PWD/renders/prepared"
filter="$PWD/renders/transcription-IzGeUb8O/offline.bpf"
bash experiments/transcription/maptask/prepare.sh replication
ln -s "$PWD/models" "$binaries/replication/models"
cd "$binaries/replication"
setpriv --no-new-privs --seccomp-filter "$filter" "$binaries/wordbench/wordbench" infer test cohere nano
setpriv --no-new-privs --seccomp-filter "$filter" "$binaries/variants/wordvariants" test bleed
"$binaries/wordbench/wordbench" score test cohere nano cohere-bleed
```

## Reproduce locally

Run this historical protocol from [revision dbd16e0](https://github.com/linuxmatters/jive-studio/tree/dbd16e0) in a disposable checkout. For the retained benchmark, see [current development commands](../../wiki/Development.md#word-timing-benchmark).

Prepare the [timing corpus](timing-corpus.md), the [original CPU models,
CrispASR 0.8.61 and socket filter](transcription-trial.md#reproduce-the-comparison)
and the [Whisper weights](prepared-alternative.md#reproduce-the-independent-comparison). The command verifies
the local weights and creates private files, not a published dataset.
Run from the repository root in the development shell. Use a fresh
workspace for inference. The command refuses to overwrite a transcript.
To inspect cached results, skip the inference commands.

```sh
set -eo pipefail
umask 077
cpu="$PWD/bin/asr/avx512/libcrispasr-linux-x86_64-avx512"
export CGO_CFLAGS="-I$cpu/include" CGO_LDFLAGS="-L$cpu/lib"
export LD_LIBRARY_PATH="$cpu/lib:$(dirname "$(g++ -print-file-name=libstdc++.so.6)"):${LD_LIBRARY_PATH:-}"
export OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
out=renders/prepared/wordbench
mkdir -p "$out"
go build -tags crispasr -o "$out/wordbench" ./cmd/wordbench
for split in dev test; do
    setpriv --no-new-privs --seccomp-filter renders/transcription-IzGeUb8O/offline.bpf \
        "$out/wordbench" infer "$split" cohere nano parakeet whisper
    "$out/wordbench" score "$split" cohere nano parakeet whisper
    "$out/wordbench" pairs "$split" cohere nano parakeet whisper >"$out/$split.jsonl"
done
```

The command reads `renders/prepared/worddata/manifest.json`.
Each directory under `renders/prepared/hypotheses/` holds one
[`transcription.Transcript`](../../internal/transcription/transcript.go)
per recording ID, named `<id>.json`. Pass directory names to `score` to
compare saved methods. Gains and losses are relative to the first.
`pairs` returns one JSON line per reference word and model, with the
original zero-based word indices. A hypothesis index of -1 means missing.

A controlled seven-word check accepted a substitution and a 100 ms shift,
rejected a 101 ms shift, preserved the first occurrence of a repeated word
and counted its omitted copy. Untimed output earned no timing credit.
Empty output recorded seven deletions.
