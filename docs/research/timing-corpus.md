# Human word times for separate microphones

20 December 2026. Use the [Map Task sample](prepared-benchmark.md) to
compare word timing against human labels. The final comparison has 233
timed words but only two conversations. It cannot establish podcast
accuracy, editorial relevance or whether an audition sounds right.

## What the labels mean

The [HCRC Map Task Corpus](https://groups.inf.ed.ac.uk/maptask/maptask-description.html)
records Glasgow students giving and following directions without a script.
Each participant wore a separate microphone. The team checked the
transcripts against the original recordings.
[Aylett and Bull (1998)](https://doi.org/10.21437/icslp.1998-107) report
hand segmentation of the words across the corpus.
[Aylett (1999), section 2.2](https://www.internationalphoneticassociation.org/icphs-proceedings/ICPhS1999/papers/p14_0289.pdf)
distinguishes these boundaries from automatic syllable estimates. We used
the word times, not a forced alignment. This does not establish agreement
between multiple annotators on every edge.

We took the beginning of the first eye-contact dialogue from each of
four groups. We stopped both tracks in a gap between words near a minute,
or earlier to avoid a single interval covering several words. We did not
split such intervals into guessed timings. The speaker IDs in
`Data/corpus-resources/maptask-corpus.xml` confirm eight distinct speakers.

| Split | Dialogue | Giver / follower | Seconds per channel | Giver / follower words |
| --- | --- | --- | ---: | ---: |
| Development | q1ec1 | q1eta1 / q1etb1 | 57.45 | 107 / 14 |
| Development | q2ec1 | q2eta1 / q2etb1 | 31.60 | 72 / 10 |
| Held out | q3ec1 | q3eta1 / q3etb1 | 57.00 | 67 / 45 |
| Held out | q4ec1 | q4eta1 / q4etb1 | 60.60 | 86 / 35 |

We kept every `tu` in those intervals, including contractions and five
fragments. We rounded both edges to the nearest millisecond. All 436
spans are positive, ordered and within the recordings. We counted five
[filled pauses](https://groups.inf.ed.ac.uk/maptask/interface/expl.html)
from the `fp` tags. In development, 12 words overlap a partner's word
by at least 1 ms. The held-out set has 20 such words.

The labels describe the speaker, not every sound on their channel.
We checked that the giver had more power on channel 0 across their word
intervals and the follower on channel 1, for every pair. From 20 to
1,980 ms in the two development dialogues, the follower is marked silent.
The giver's channel was 20.5 and 23.3 dB louder respectively. The other
microphone still picked up intelligible speech. We kept that signal intact.

## Reproduce locally

The preparation command below uses [revision 363f5ee](https://github.com/linuxmatters/jive-studio/tree/363f5ee).
For current labelled input preparation with an external output directory,
see [word timing benchmark](../../wiki/Development.md#word-timing-benchmark).
From the historical checkout on Linux, with the development shell, curl
and GNU coreutils:

```sh
bash experiments/transcription/maptask/prepare.sh
```

The [script](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/experiments/transcription/maptask/prepare.sh) checks
SHA-256 for the annotation archive, four stereo recordings and resulting
[word manifest](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/experiments/transcription/maptask/main.go). It
regenerates eight mono WAVs and `manifest.json` in
`renders/prepared/worddata/`. It leaves the original 20 kHz files intact.
On Linux x86-64 the Statigo extraction matched the original FFmpeg 9.0.2
WAVs and labels byte for byte for both samples, including the replication
set. The study uses the original 16-bit converter to preserve the reference
samples. Studio still uses SoXR for transcription. Keep the extracted
material out of Git.

## Sources and terms

Anderson et al. (1991), *The HCRC Map Task Corpus*, Human Communication
Research Centre, Universities of Edinburgh and Glasgow. Copyright (c)
2007 Human Communication Research Centre. The [dialogue audio](https://groups.inf.ed.ac.uk/maptask/signals/dialogues/00LICENSE.html)
uses [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).
The [v2.2 annotations](https://groups.inf.ed.ac.uk/maptask/maptasknxt.html)
use [CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)
under the 19 November 2026 reissue in `00README.txt` and `00LICENSE.txt`.
Credit the source and describe the changes if sharing extracts. Keep
adapted annotations under the same licence.

We excluded [Buckeye](https://buckeyecorpus.osu.edu/user/register).
Ohio State requires registration and prohibits redistribution. A public
third-party copy did not establish permission to use it.
