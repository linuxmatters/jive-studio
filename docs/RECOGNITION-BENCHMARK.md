# Recognition benchmark

Compare recognition and word timing on separate microphones using human word
labels from the HCRC Map Task Corpus. Keep the original recognition words and
times: the word-edge timing ranking of the two catalogue models reversed on
replication. These results are from before the
[second pass for replies](DESIGN.md#recognise-short-replies-in-a-second-pass).
To repeat them, leave out the words that a transcript marks as `Added`.
Neither model consistently met the study targets of 95% of starts and 90% of
word ranges within 100 ms.

## Corpus and licences

Anderson et al. (1991), *The HCRC Map Task Corpus*, Human Communication
Research Centre, Universities of Edinburgh and Glasgow. Copyright (c) 2007
Human Communication Research Centre.

- The [dialogue audio](https://groups.inf.ed.ac.uk/maptask/signals/dialogues/00LICENSE.html)
  uses [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- The [v2.2 annotations](https://groups.inf.ed.ac.uk/maptask/maptasknxt.html)
  use [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) under
  the 19 November 2026 reissue in `00README.txt` and `00LICENSE.txt`.

Credit the source and describe changes when sharing extracts. Distribute
adapted annotations under the same licence. Keep all corpus files, extracted
audio, adapted labels and recognition results outside Git.

The [corpus](https://groups.inf.ed.ac.uk/maptask/maptask-description.html)
records students giving and following directions without a script. Each
participant wore a separate microphone. [Aylett and Bull (1998)](https://doi.org/10.21437/icslp.1998-107)
report hand segmentation of the words across the corpus. [Aylett (1999),
section 2.2](https://www.internationalphoneticassociation.org/icphs-proceedings/ICPhS1999/papers/p14_0289.pdf)
distinguishes these boundaries from automatic syllable estimates. We use the
human word times, not forced alignment. Agreement between annotators at
every word edge is unknown.

We excluded [Buckeye](https://buckeyecorpus.osu.edu/user/register) because
its terms prohibit redistribution, and [PodcastFillers](https://podcastfillers.github.io/license/)
metadata because its licence restricts use to academic research and teaching.

## Fixed samples

The samples start at the beginning of the first eye-contact dialogue in
each group. Both channels end in a gap between words, before any timed unit
that spans more than one word. The extractor does not invent boundaries for
such units. The participant IDs in `Data/corpus-resources/maptask-corpus.xml`
identify 16 distinct speakers across the eight dialogues.

| Split | Dialogue | Seconds per channel |
| --- | --- | ---: |
| Development | q1ec1 | 57.450 |
| Development | q2ec1 | 31.600 |
| Held out | q3ec1 | 57.000 |
| Held out | q4ec1 | 60.600 |
| Replication | q5ec1 | 10.305 |
| Replication | q6ec1 | 15.340 |
| Replication | q7ec1 | 89.984 |
| Replication | q8ec1 | 89.781 |

Development has 203 reference words, the initial held-out sample has 233,
and replication has 459. We fixed the methods using development before
scoring the initial held-out dialogues. We then reused the same binaries
without tuning for replication. The last two replication dialogues supply
392 of the 459 words.

The [preparation script](../tools/wordbench/maptask/prepare.sh) pins SHA-256
checksums for the annotation archive, audio inputs and both output manifests.
The [extractor](../tools/wordbench/maptask/main.go) splits the original 20 kHz
stereo files into separate 16 kHz mono WAVs, with the giver on channel 0 and
the follower on channel 1. It keeps the original recordings intact. It
preserves the study's 16-bit converter for comparability, rather than using
Studio's SoXR converter. It keeps contractions and fragments and rounds each
word edge to the nearest millisecond. The `fp` tags identify filled pauses.

The labels describe each speaker, not every audible word on their channel.
Both microphones picked up intelligible speech from the partner. We kept
that signal intact.

## Run the benchmark

Follow the [development commands](../wiki/Development.md#word-timing-benchmark)
to build the benchmark and prepare either sample in an external directory.
Install both models using **Download and use** in Studio. The model source,
licence, revision, size and digest are in the
[catalogue](../internal/transcription/catalogue.go).

`infer` supports `cohere` (Cohere Transcribe 2 2B) and `nano` (Cohere Transcribe
2 Nano). It requests eight recognition threads and reports the backend and
inference time. Use `dev` or `test` for the original sample and `test` for
replication. Use a fresh output directory for new inference: the command
refuses to overwrite saved hypotheses.

Each sample has `worddata/manifest.json` beside its WAVs and a directory
`hypotheses/<model>` with one [transcript](../internal/transcription/transcript.go)
per recording ID, named `<id>.json`. `score` compares saved transcripts
without running inference, with gains and losses relative to the first model.
`pairs` returns one JSON line per reference word and model, using zero-based
word indices. A hypothesis index of -1 means that the word is missing.

## Scoring

The [scorer](../tools/wordbench/score.go) aligns each speaker's own channel
in word order, minimising edits and then preferring more exact matches.
Ties favour the earliest pair, then a deletion before an insertion. The
alignment never uses the timing under test. An ambiguous repeat can therefore
match the wrong occurrence. Words retain fragments, contractions, fillers
and repetitions. Normalisation ignores case and outer punctuation except
hyphens. It does not expand numbers.

- Word error rate (WER) divides substitutions, deletions and insertions
  combined by the number of reference words. It can exceed 100%.
- A start passes when the absolute timing error is at most 100 ms (inclusive).
  A range passes when both edges of the **same word** meet this tolerance.
  Substitutions can pass the timing test, even though the word is wrong.
- The denominator includes **all reference words**. Missing and untimed words
  fail both timing measures. Timed coverage counts references paired to a
  word with both edges known. Unplaced counts untimed output, including
  insertions, among output words retained by normalisation.
- Partner matches count insertions that match a normalised partner reference
  word within 100 ms of its start, in order without reuse. This diagnostic
  depends on the predicted start and never reduces WER.

Scores also separate groups of words. A gap of at least 500 ms divides runs
of words on one channel. Short speech is a run of one or two words, not a
judgement of the speaker's intent. A repeat is the later copy of an immediate
repetition within a run. Fillers have the corpus `fp` tag. Overlap means that
a partner word intersects a reference word. These groups can overlap.
Ordinary words belong to none of them.

## Historical corpus results, December 2026

The historical comparison used the CPU-only AVX-512 build of CrispASR 0.8.61
on an AMD Ryzen AI Max+ 395, with eight recognition threads. Current builds
can use a different backend or runtime. Compare a fresh run against the
historical results rather than assuming identical outputs. Parakeet and
Whisper small.en were research candidates, not current `infer` options.

| Development (203 words) | S / D / I | WER | Timed | Starts | Both edges |
| --- | ---: | ---: | ---: | ---: | ---: |
| Cohere 2B | 14 / 1 / 168 | 90.1% | 202 | 185 | 179 |
| Nano | 19 / 7 / 165 | 94.1% | 196 | 175 | 166 |
| Parakeet | 14 / 3 / 166 | 90.1% | 200 | 90 | 57 |
| Whisper small.en | 20 / 16 / 153 | 93.1% | 186 | 51 | 25 |

| Held out (233 words) | S / D / I | WER | Timed | Starts | Both edges | Inference (s) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Cohere 2B | 9 / 4 / 115 | 54.9% | 229 | 216 | 205 | 15.03 |
| Nano | 10 / 3 / 123 | 58.4% | 230 | 221 | 214 | 4.02 |
| Parakeet | 13 / 4 / 159 | 75.5% | 229 | 122 | 68 | 16.75 |
| Whisper small.en | 26 / 11 / 116 | 65.7% | 190 | 33 | 13 | 10.33 |

| Replication (459 words) | S / D / I | WER | Timed | Starts | Both edges | Inference (s) |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Cohere 2B | 56 / 8 / 212 | 60.1% | 451 | 418 | 387 | 21.36 |
| Nano | 68 / 10 / 222 | 65.4% | 449 | 408 | 373 | 7.23 |

S / D / I are substitution, deletion and insertion counts. Inference times
exclude model loading, weight checks and decoding. Other work ran concurrently.
On the initial held-out sample, 2B and Nano passed both edges for 18 and 20 of
27 short-speech words, and 17 and 16 of 20 overlapping words, respectively.
Of the 115 held-out 2B insertions, 94 matched partner words. For Nano, 109
of 123 matched. An insertion does not establish that a recogniser invented
speech. The tested Q8_0 Whisper small.en build placed just 13 ranges within
tolerance. That result does not test other Whisper sizes, decoding settings
or aligners.

## Rejected timing changes

Three methods modified the original 2B timing without using reference labels.
None improved the number of passing ranges on the 233 held-out words.

| Historical method | Starts | Both edges |
| --- | ---: | ---: |
| Original 2B | 216 | 205 |
| Selective short-window retries | 215 | 205 |
| Median timing from three recognisers | 215 | 204 |
| Acoustic refinement with wav2vec2 | 215 | 198 |

A separate microphone bleed filter removed likely duplicates from a copy.
It reduced WER from 54.9% to 12.0% on the held-out sample, but omissions
rose from four to six. The 212 passing ranges resulted from changing which
occurrences the scorer paired, not from moving any edge. On replication,
WER fell from 60.1% to 22.4%, omissions rose from eight to 12, and 396
ranges passed. The filter removed a correctly timed overlapping word in
development. These results do not justify automatic removal in the editor.

## Limits of the evidence

The six held-out and replication dialogues are six conversations, not 692
independent observations. The scorer's 95% Wilson intervals assume word
independence and do not measure variation across speakers or shows. A passing
range says nothing about whether the speaker identity or occurrence is correct,
whether the sound is distracting, or whether an edit is safe. Even a correct
word span needs context at both edges. Synthetic speech is useful for checking
the editor but does not measure natural speech accuracy.

Keep the [catalogue recommendation](DESIGN.md#local-transcription-and-timing)
provisional. Future models need comparison on fresh labelled conversations,
and editorial safety needs a separate listening evaluation.
