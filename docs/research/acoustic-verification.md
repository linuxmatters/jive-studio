# Can a wrong word still select the right audio?

20 December 2026. **Yes, for a manual selection the sound matters more
than the spelling.** Test whether the editor can find the right occurrence
and keep the neighbouring speech. Do not require a perfect transcript
before making that test. A correct start alone cannot tell us where to
stop, whether a word belongs in the programme or how the join will sound.

This is a review of published evidence, the installed runtime and
[saved episode 98 results](transcription-accuracy-trial.md#context-trial).
At the time of this review we had not run a separate aligner or listened
to edited joins. The subsequent [fixed-text alignment](word-alignment.md)
and [held-out variants](prepared-variants.md) found no basis for replacing
the original times automatically. See the [final benchmark](prepared-benchmark.md).

## Different jobs need different evidence

| Job | What counts as success | How the text can fail |
| --- | --- | --- |
| Jump to a contribution | Playback reaches the intended speaker and occurrence with enough context to recognise it. | A familiar sentence can make a wrong word easy to find. A search for the missing spelling still fails. |
| Select a word or phrase | The span contains the intended sound, not the next word or the other repetition. | An omitted word has no selectable text. A substitution can still point to the right audio. |
| Remove a sound | The target goes, intended speech stays on every track and the mix sounds natural. | A perfectly timed word can be the wrong thing to remove. A short acknowledgement is not necessarily a hesitation. |
| Publish or search | The words, names and order faithfully represent the finished programme. | Correct timing does not fix a wrong name, negation or caption. |

If Studio displays "cluff" for "cloud", the editor should be able to
audition and select the sound without correcting it first. A correction
should change the displayed text, not move a previous selection. If the
editor needs both words of a restart but only one has text, retain access
to the unlabelled sound. Do not stretch a nearby word to cover it.

### We already saw both kinds of error

On the same count-in, the 14-second position with Cohere 2B produced
"for" at 64.56 to 65.37 seconds. The original 2B pass produced "four"
at 64.66 to 64.74. The first failed literal search but gave a plausible
place to listen. The second passed search but spanned just 80 ms.
Neither result establishes the exact edges. On a different passage,
Nano recognised a whole phrase correctly and placed most of it over a
snigger and quiet. A single word error score misses that failure.

In [Baume et al.'s BBC field study](https://doi.org/10.1016/j.ijhcs.2018.03.006),
five producers generally found imperfect transcripts adequate for
navigation and rough editing. Remembering a recent recording helped.
Some wanted to correct the transcript for publication. They worked on
different interviews and the timing difference was not statistically
significant. This supports testing the workflow, not a promised time saving.
Include a producer who did not lead the segment as well as the speaker.

## What happens when the aligner gets the wrong words?

Forced alignment asks where supplied text best fits the sound. It does
not independently establish that someone said those words. A pronunciation
dictionary can map two spellings to identical sounds. A different vowel
or final consonant changes what the aligner is trying to find. A missing
hesitation can push the words on either side into the gap.

[Rehman et al., version 3, section 7.5 and Table 8](https://arxiv.org/pdf/2509.23147v3#page=21)
replaced 1,347 words in Buckeye conversational English with different
words from the same speaker, leaving the text unchanged. The authors
also repeated the joins without changing the words.

| Aligner | Original edges within 25 ms | Mismatched edges within 25 ms |
| --- | ---: | ---: |
| Montreal Forced Aligner, English US ARPA | 71.0% | 55.6% |
| Bournemouth Forced Aligner, mbfa-latin, default | 79.4% | 76.6% |
| Charsiu W2V2-FS | 57.5% | 47.4% |

This preprint measured **individual edges**, not both edges succeeding
together. Nearly all these words lay between pauses. Swapping audio is
not the same as a natural recognition error in connected speech. The
result shows that mismatches can hurt alignment and that different
methods respond differently. It does not set a 25 ms editing tolerance.

Omissions deserve a separate test. [Kouzelis et al., Table 1](https://www.isca-archive.org/interspeech_2023/kouzelis23_interspeech.pdf#page=4)
found that removing disfluencies from transcripts reduced the Montreal
aligner's word-onset F1 by 30.8% relative to verbatim text at 100 ms.
That study covered five recordings of children who stutter. Its score
includes missing targets. It does not quantify the effect on this podcast.
Keep the verbatim pass even if the finished captions omit hesitations.

## Find suspect passages before attempting repairs

**Start with two independent questions on each microphone.** Is there
sound where the recogniser placed no words? Does a reported word extend
through a long stretch with little sound? Score the two directions
separately. Neither observation authorises a deletion.

| Evidence | What to try | What it cannot establish |
| --- | --- | --- |
| Level relative to that track's background | Compare short blocks inside, before and after the span. Keep the [existing level screen](transcription-trial.md#what-still-needs-a-listener) as a control. | A low level can be a soft consonant. A loud event can be a cough. |
| Speech activity | Compare [WebRTC and Silero](transcription-accuracy.md#acoustic-options-accessible-from-go) against level alone. Verify which detector actually ran and account for padding and fallback. | A speech region does not identify individual words or speakers talking over one another. |
| Voicing and spectral change | Look for a voiced peak in a gap or a change in high-frequency energy at an edge. | A voiced peak misses unvoiced sounds. Spectral changes can occur inside words. |
| Independent alignment | Keep text fixed. Compare both edges with the full-track pass. Inspect repeated words and nearby omissions. | Two estimates can agree and both be wrong. |
| Different context or masked audio | Compare the same occurrence with surrounding context changed or the proposed sound muted. Preserve the original. | Language context alone can reproduce a word after muting. |

Evidence behind these checks:

- [PodcastFillers](https://arxiv.org/pdf/2203.15135), sections 2 and 5,
  found 3,755 agreement sounds, 8,288 breaths and 12,709 ordinary words
  among candidate regions. Candidates came from speech detection and
  transcript gaps. These counts describe that sample, not whole-show
  detection rates. Treat unlabelled audio as something to check, not filler.
- [Elvira-García et al., Tables 1 and 2](https://doi.org/10.3989/loquens.2022.e090)
  report 86.4% precision and 65.6% recall for one voiced-peak method
  on spontaneous Spanish. A point inside a vowel counted. [Lee and Choi,
  section 4](https://dael.euracoustics.org/confs/acoustics2008/data/articles/002368.pdf)
  show how spectral changes can locate consonant landmarks but also
  produce extra detections. Neither method supplies reliable cut points.
- [Kelley, Table 3](https://arxiv.org/pdf/2506.01256) found only 34.06%
  of reference phone boundaries inside the intervals produced by ten
  versions of an aligner on two test corpora. Use disagreement to order
  checks, not as a calibrated probability that an edit is safe.
- [ShareCut's mute test](transcription-accuracy.md#what-the-reference-projects-proved)
  flagged all 16 of its short or quiet examples. Conversely,
  [Sailor et al., Figure 3](https://arxiv.org/pdf/2610.33077) found
  that 76% to 83% of correctly recognised words in the least acoustically
  dependent fifth survived silencing. The latter study excluded fillers.
  A word surviving the test does not prove that the recogniser invented it.

## Practical alignment choices for Go

**Try an independent English wav2vec2 alignment through the installed
CrispASR first.** This compares two timing methods without changing
the text, adding a second runtime or uploading recordings. It needs a
separate model. It is the simplest integration to test, not a prediction
that it will win.

| Candidate | What it offers | Cost or limitation |
| --- | --- | --- |
| CrispASR 0.8.61 and [wav2vec2 English](https://huggingface.co/cstr/wav2vec2-large-xlsr-53-english-GGUF/tree/3de5f69700e163286eaae85952fba9bf4ab761f6) | Character alignment against supplied words. The Q4_K file is about 212 MiB. The publisher lists Apache-2.0. | Check unsupported characters, initials, numbers and missing or zero-length spans. Quantised timing quality is untested here. |
| [sherpa-onnx Go example](https://github.com/k2-fsa/sherpa-onnx/blob/v2.0.4/go-api-examples/forced-alignment-english/main.go) and [English MFA 3.1.0](https://k2-fsa.github.io/sherpa/onnx/forced-alignment/models.html) | A contrasting pronunciation-based method with word, phone and silence intervals. | Adds native libraries and a dictionary. Unknown terms can map to a generic sound. [Model attribution applies](https://github.com/k2-fsa/sherpa-onnx/blob/v2.0.4/scripts/mfa/en/README.md). |
| [Qwen3 ForcedAligner 0.6B](https://huggingface.co/Qwen/Qwen3-ForcedAligner-0.6B) | Another supplied-text method supported by CrispASR. | Separate, larger weights. Compare on the same short windows if the first method fails, not as a change of recogniser. |
| [Bournemouth Forced Aligner](https://github.com/tabahi/bournemouth-forced-aligner) | An interesting reference for mismatched text because it explicitly models sound boundaries. | The paper reports GPL-3.0 code and AGPL-3.0 models. No verified direct Go integration in this review. |

### What Studio already has

Both installed CPU and Vulkan libraries export [`crispasr_align_words_abi`](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/include/crispasr_session.h#L352-L366).
The [Go binding](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/bindings/go/crispasr_session.go#L1775-L1813)
illustrates the call. Supply mono 16 kHz floats and a centisecond offset.
Returned positions already include the offset. Convert to source time
once. Retain the original track clock, not a time after presenter sync.
Treat [failed alignment](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/crispasr_c_api.cpp#L9626-L9638)
and [unsupported words](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/align.cpp#L613-L622)
as missing evidence, not silence.

The [stand-alone dispatcher](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/crispasr_aligner.cpp#L882-L904)
does not accept any of the three cached recognition models as aligners.
Cohere already [aligns its own output](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/cohere_v2.cpp#L3162-L3171).
Its [session adapter](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/crispasr_c_api.cpp#L7876-L7910)
does not pass through the alignment error and leaves the word probability
at its [default of 1.0](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/crispasr_c_api.cpp#L1931-L1936).
That value is not evidence of certainty.

If exact alignment fails, [Hazen, sections 3.2 to 3.5](https://sls.csail.mit.edu/publications/2006/Hazen_Interspeech06_preprint.pdf)
shows how matching phrases can anchor a search that allows skipped text
and extra sounds between them. [CTC segmentation](https://github.com/lumaku/ctc-segmentation)
can accommodate extra audio between utterances. Repeated phrases remain
ambiguous. A [wildcard](https://docs.pytorch.org/audio/stable/tutorials/ctc_forced_alignment_api_tutorial.html)
can absorb omitted audio at a known position, not locate an unspoken
word. Treat these as algorithms to study, not dependencies.

## Original experimental proposal

1. **Check the occurrence before scoring spelling.** Start with the
   known count-in and misplaced phrase as diagnostic cases. Reserve
   fresh passages from other episodes for evaluation. Include matches,
   homophones, different-sounding substitutions, repeated words, missing
   speech, extra text, short replies and overlap. Sample unflagged audio
   too. Keep the same occurrence on the same track across comparisons.
2. **Get the minimum human reference.** Without showing predictions,
   play the surrounding phrase. Ask which occurrence matters and what
   must stay on either side. Mark a range of acceptable starts and ends
   for a small subset, not a transcript of a whole episode. Get a second
   judgement on ambiguous cases. The [Buckeye transcription study,
   section 3.1](https://buckeyecorpus.osu.edu/sites/default/files/2025-06/icslp02.pdf)
   found a mean placement difference of 26 ms between annotators.
   Do not turn that average into a pass threshold.
3. **Change one thing at a time.** Compare the untouched pass with
   independent alignment of the same words on the same samples. For
   a matched subset, change only the supplied text from the recognised
   form to the checked form. Include deliberate substitutions as a
   separate stress test. This isolates the cost of a wrong label from
   the benefit of a different aligner. Keep re-transcription separate.
4. **Measure the editor's first selection.** Count correct, wrong,
   missing and untimed occurrences against all intended targets. A
   selection containing both repeats does not isolate one. Measure
   early and late errors at both edges, how often both are acceptable,
   and damage to neighbours. Record the words separately. Count false
   alarms per hour, missed faults and time spent reviewing. Compare
   unsafe selections at the same [coverage](https://proceedings.neurips.cc/paper_files/paper/2017/file/4a8423d5e91fda00bb7e46540e2b0cf1-Paper.pdf),
   the proportion of targets for which the method offers a selection.
   A system that refuses difficult cases must not win by omission.
5. **Listen to the join.** Speech sounds overlap: [Salverda et al.](https://pmc.ncbi.nlm.nih.gov/articles/PMC3914676/)
   found cues to the next word in the preceding vowel. Compare raw
   word edges with edits that preserve surrounding sounds. [Logic Pro](https://support.apple.com/en-gb/guide/logicpro/lgcp86ee7672/mac)
   separates retained margins from zero crossings. [Audacity](https://manual.audacityteam.org/man/playback_preferences.html)
   previews across the cut. Randomise previews of the full mix without
   naming the method. Count remnants, clipped neighbours, lost replies,
   damaged stings, unnatural pauses and manual repairs. Use the existing
   [ten-edit trial](transcription.md#episode-98-trial) for this question.

The first decision is whether independent timing improves the editor's
selection enough to justify another model. If the wrong text prevents
people finding the sound, improve recognition as well. If they find it
but the join sounds wrong, work on the cut, not the spelling.
