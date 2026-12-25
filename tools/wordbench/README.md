# Recognition benchmark

`wordbench` compares the words and word times of Studio's two models with human
labels from the HCRC Map Task Corpus. Run it before you change a model, the
recogniser or the timing. The [commands](../../wiki/Development.md#word-timing-benchmark)
are in the development guide.

## What it showed

In December 2026, with CrispASR 0.8.61 on a CPU:

| Model | Sample | Word error rate | Starts within 100 ms | Both edges within 100 ms |
| --- | --- | ---: | ---: | ---: |
| Transcribe 2 | Held out, 233 words | 54.9% | 216 | 205 |
| Transcribe 2 Nano | Held out, 233 words | 58.4% | 221 | 214 |
| Transcribe 2 | Replication, 459 words | 60.1% | 418 | 387 |
| Transcribe 2 Nano | Replication, 459 words | 65.4% | 408 | 373 |

- Neither model is a proven winner for timing, because the order reversed on
  replication.
- Most extra words come from the partner, whom the microphone also picked up. They
  raise the error rate.
- Retries on short parts, the median of three recognisers and wav2vec2 alignment
  did not improve the timing. A filter for duplicate speech also removed genuine
  overlapping words. Studio therefore keeps the words and times of the full pass.
- The samples are six conversations. They do not show how a model does on another
  show, or whether an edit sounds right.

These results are from before the
[second pass for replies](../../docs/ARCHITECTURE.md#second-pass-for-replies).
Leave out the words marked `Added` to repeat them.

## Corpus and licences

Anderson et al. (1991), *The HCRC Map Task Corpus*, Human Communication
Research Centre, Universities of Edinburgh and Glasgow. Copyright (c) 2007
Human Communication Research Centre.

- The [dialogue audio](https://groups.inf.ed.ac.uk/maptask/signals/dialogues/00LICENSE.html)
  uses [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
- The [v2.2 annotations](https://groups.inf.ed.ac.uk/maptask/maptasknxt.html)
  use [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/) under
  the 19 November 2026 reissue in `00README.txt` and `00LICENSE.txt`.

Credit the source and describe changes when you share extracts. Distribute
adapted annotations under the same licence. Keep corpus files, extracted audio,
adapted labels and results outside Git.

The word times are [hand segmentation](https://doi.org/10.21437/icslp.1998-107),
not forced alignment. Do not add Buckeye, whose terms prohibit redistribution, or
the PodcastFillers metadata, whose licence allows only academic use.

## Samples

The [preparation script](maptask/prepare.sh) pins the checksum of each input and
output. The [extractor](maptask/main.go) splits each dialogue into one 16 kHz mono
WAV per speaker.

| Split | Dialogues | Reference words |
| --- | --- | ---: |
| `dev` | q1ec1, q2ec1 | 203 |
| `test` | q3ec1, q4ec1 | 233 |
| `test` of the replication sample | q5ec1 to q8ec1 | 459 |

Choose a method with `dev`, then score it once with the other samples.

A sample has `worddata/manifest.json` beside its WAVs, and
`hypotheses/<model>/<id>.json` for each transcript. `infer` accepts `cohere` and
`nano`, and refuses to overwrite saved transcripts.

## Scoring

The [scorer](score.go) aligns each speaker's own channel in word order, with the
fewest edits and then the most exact matches. It never uses the timing under test,
so a repeated word can match the wrong occurrence. It ignores case and outer
punctuation, except hyphens, and does not expand numbers.

- **Word error rate** is substitutions, deletions and insertions divided by the
  reference words. It can exceed 100%.
- **A start** passes at 100 ms or less from the reference. **A range** passes when
  both edges of the same word do. A wrong word can still pass.
- Missing and untimed words fail both. Every reference word counts.
- **Partner matches** are extra words that match the partner's speech within
  100 ms. They explain insertions and do not lower the error rate.

The scorer also reports short speech (one or two words between gaps of 500 ms),
repeats, fillers and overlaps. A word can be in several of these groups. The 95%
Wilson intervals assume independent words, so they are too narrow for a claim about
other speakers or shows.

`pairs` prints one JSON line per reference word and model, with word indices from
zero. A hypothesis index of -1 is a missing word.
