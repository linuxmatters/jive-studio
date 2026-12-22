# Can another pass improve the saved transcript?

20 December 2026. **Keep the original words and times.** No timing method
beat Cohere 2B on the two unseen conversations. Filtering likely microphone
bleed on a separate copy cut word errors from 128 to 28. It also removed a
correct overlapping word on development. Do not hide or delete words in
the editor on this evidence.

## Three independent timing checks

The [experiment](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/cmd/wordvariants/main.go) read audio and saved
hypotheses, not reference words. We ran each method separately on the
[development dialogues](timing-corpus.md). None improved the number of
correct ranges, so we did not combine them. We fixed all four methods,
including the separate bleed check below, before running q3ec1 and q4ec1.

| Method | Dev starts / both of 203 | Test starts of 233 | Test both of 233 | Both gained / lost on test |
| --- | ---: | ---: | ---: | ---: |
| Original 2B | 185 / 179 | 216 (88.6 to 95.4) | 205 (83.2 to 91.6) | 0 / 0 |
| Selective retry | 185 / 179 | 215 (88.1 to 95.1) | 205 (83.2 to 91.6) | 1 / 1 |
| Recogniser agreement | 185 / 179 | 215 (88.1 to 95.1) | 204 (82.7 to 91.2) | 0 / 1 |
| Acoustic refinement | 181 / 169 | 215 (88.1 to 95.1) | 198 (79.8 to 89.0) | 2 / 9 |
| Bleed check, different word matches | 195 / 188 | 223 (92.3 to 97.7) | 212 (86.6 to 94.0) | 7 / 0 |

The [benchmark](prepared-benchmark.md) counts starts and both edges of the
same word within 100 ms. Brackets give 95% Wilson intervals in percent.
They treat words as independent, although words share speakers and
recordings. Two conversations cannot establish a population error rate.

1. **Retry.** Flag a word lasting at most 80 ms, over 700 ms or following
   at least one second without a timed word. Run 2B on up to six seconds
   starting two seconds before the word, clipped to the file. Reuse this
   window for further flags if it extends 500 ms past the word or reaches
   the recording end. Average each original edge with its matching retry.
2. **Agreement.** Require the same word in Nano and Parakeet. Take the
   median of the three starts and the median of the three ends.
3. **Acoustic refinement.** Supply the timed 2B words to
   [English wav2vec2](word-alignment.md) in the original recognition
   chunks. Average each original edge with the corresponding aligned edge.

We required proposed spans of at least 40 ms with neither edge moving
more than 300 ms before averaging or taking the median. For recognised
text we ignored case and outer punctuation. We required a unique match in
both directions, in order. For fixed text we checked labels in order.
We restored both original spans whenever proposals overlapped, repeating
until ordered. Missing or weak evidence left the original untouched.

All three methods preserved every source word. Test coverage stayed at
229/233 timed pairs, with nine substitutions, four omissions, 115
insertions and no untimed output. Of 344 output words, retry flagged 89
and moved 24. Agreement found 245 matches and moved 85. Acoustic refinement
accepted 199 proposals and moved 197. The changes affected 23, 56 and
177 of the 229 timed pairs respectively.

All three lost the same start, the follower's first overlapping word in
q4ec1. The original was 70 ms late. Retry, agreement and refinement put
it 135, 120 and 175 ms late. Retry improved the end of the giver's first
word in q3ec1 from 159 to 99 ms late. The aligner improved that end too,
but made several other ends too early.

### Both edges by group on unseen speakers

| Group | Words | Original | Retry | Agreement | Acoustic | Bleed copy |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Ordinary | 189 | 172 (86.1 to 94.3) | 173 (86.7 to 94.7) | 172 (86.1 to 94.3) | 169 (84.2 to 93.0) | 176 (88.6 to 95.9) |
| Short | 27 | 18 (47.8 to 81.4) | 18 (47.8 to 81.4) | 18 (47.8 to 81.4) | 15 (37.3 to 72.4) | 21 (59.2 to 89.4) |
| Filled pause | 2 | 1 (9.5 to 90.5) | 1 (9.5 to 90.5) | 1 (9.5 to 90.5) | 0 (0 to 65.8) | 1 (9.5 to 90.5) |
| Overlap | 20 | 17 (64.0 to 94.8) | 16 (58.4 to 91.9) | 16 (58.4 to 91.9) | 16 (58.4 to 91.9) | 19 (76.4 to 99.1) |

Groups can overlap. No immediate repetitions occurred on test. All methods
placed both edges of both repeated copies on development (34.2 to 100%).
These figures do not measure editorial relevance or the quality of a cut.

## Is the other microphone picking up the same word?

The recordings share a sample clock. On development, 137 of 168 insertions
matched the partner's reference word within 100 ms of its start. We tested
a separate copy of 2B, without changing the time of any retained word.
Match the two channels' hypotheses using the same uniqueness and proximity
rules as above. Require at least four shared 10 ms frames. Omit a copy
only if that microphone is at least 9 dB quieter in more than half those
frames. The [level measurement](../../internal/review/sound.go) needs no
speech model.

| Split | Output words before / after | Substitutions | Missing | Insertions | Word error rate | Timed pairs |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Development | 370 / 219 | 14 / 13 | 1 / 3 | 168 / 19 | 90.1% / 17.2% | 202 / 200 |
| Held out | 344 / 242 | 9 / 7 | 4 / 6 | 115 / 15 | 54.9% / 12.0% | 229 / 227 |

On test, all 102 omissions from the copy came from the followers'
microphones. Of those, 98 had the same word on the partner's reference
within 100 ms of the start. None matched the local speaker by that check.
The two newly missing short words had previously matched substitutions
11.46 and 7.94 seconds early. Filtering changed which occurrences the
scorer paired. It did **not** measure more precise boundaries. Correct
ranges rose from 96 to 98 of 112 in q3ec1 and from 109 to 114 of 121 in
q4ec1. On development we gained ten correct ranges but lost one. The
giver in q1ec1 spoke over the follower at 33.063 seconds. The rule
removed the giver's correctly timed word.

The [separate replication](prepared-benchmark.md#separate-replication)
on four more dialogues also reduced insertions, from 212 to 38. Missing
words rose from eight to 12. Only 427/459 starts and 396/459 ranges passed.
Neither timing target held.

**Episode 98 diagnostic only.** On the saved 2B pass we added the saved
sync delay to each track's word times and 10 ms levels from the processed
FLACs. Among 5,709 output words across three microphones, just one pair
passed the matching and overlap checks. It was the shared count-in, not
a duplicate to remove. The quieter-frame counts were 22 and one of 62,
so the rule kept both. The third 80 ms span ended too early to match.
No other words qualified, including replies and fillers. This is not
evidence about missed speech or listener preferences.

## Extra CPU cost

| Additional work | Dev wall (s) | Test wall (s) | Test inference (s) | Test audio passed to models (s) |
| --- | ---: | ---: | ---: | ---: |
| Original 2B for comparison | 12.16 | 17.96 | 15.03 | 235.20 |
| Retry | 17.61 | 37.48 | 33.57 | 241.42 |
| Nano and Parakeet for agreement | 14.65 | 22.03 | 20.76 | 470.40 |
| Acoustic refinement | 17.50 | 27.65 | 27.40 | 226.80 |
| Bleed check | 0.17 | 0.20 | 0 | 0 |

The 41 overlapping test retries cost more audio than one complete pass.
Agreement took about 1 ms with cached transcripts. The table includes both
extra recognisers, run sequentially. Alignment skipped chunks with no timed
words. Times include verification, loading, decoding and output except in
the inference column. The baseline recognisers used eight CPU threads.
We pinned the variant process to four logical CPUs, requesting four retry
threads. The existing alignment binding requests eight. Concurrent work
on the Linux workstation varied, so these are costs, not speed rankings.
A second run reproduced all 32 candidate transcripts byte for byte.

## Reproduce locally

Run this historical protocol from [revision dbd16e0](https://github.com/linuxmatters/jive-studio/tree/dbd16e0) in a disposable checkout. The timing variant command and its extra inputs have been retired.

Run the [benchmark](prepared-benchmark.md#reproduce-locally) first.
Keep its build and library environment. Cache the
[verified aligner weights](word-alignment.md#reproduce-locally).
From the repository root, use fresh candidate directories. The command
refuses to overwrite existing hypotheses. To score existing outputs,
skip the inner loop. Keep transcripts, logs and pairings private.

```sh
set -eo pipefail
umask 077
export OMP_NUM_THREADS=4 OPENBLAS_NUM_THREADS=1
out=renders/prepared/variants
mkdir -p "$out"
go build -tags crispasr -o "$out/wordvariants" ./cmd/wordvariants
bench=renders/prepared/wordbench/wordbench
for split in dev test; do
    for method in retry acoustic agree bleed; do
        taskset -c 8-11 setpriv --no-new-privs \
            --seccomp-filter renders/transcription-IzGeUb8O/offline.bpf \
            "$out/wordvariants" "$split" "$method"
    done
    "$bench" score "$split" cohere cohere-retry cohere-agree cohere-acoustic cohere-bleed
    "$bench" pairs "$split" cohere cohere-retry cohere-agree cohere-acoustic cohere-bleed \
        >"$out/$split-pairs"
done
```
