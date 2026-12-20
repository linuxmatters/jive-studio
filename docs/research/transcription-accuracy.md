# Improving transcription for editing

19 December 2026. [Trial results](transcription-trial.md),
[listening pilot](transcription-accuracy-trial.md) and
[context trial](transcription-accuracy-trial.md#context-trial).

## Summary

Changing the audio context corrected one misplaced phrase but lost
short contributions elsewhere. This initially favoured testing selective
retries on fresh examples. The best evidence from the editors is for
**protecting a short contribution**,
not for a universally better decoder [1, 2]. Our runtime already retries
some passages [6, 7]. An automatic switch from Nano to 2B is a hypothesis,
not a published result. The subsequent [variant trial](prepared-variants.md)
found no timing improvement over 2B from selective retries, recogniser
agreement or acoustic refinement. See [the final comparison](prepared-benchmark.md).

## Findings

### The metric can reverse the result

On 57 Australian and New Zealand clips, Whisper large-v3 had a lower
normalised word error rate than CrisperWhisper2 (12.11% versus 12.44%).
With verbatim scoring, it lost (16.06% versus 13.11%). Filler recall
was 6.2% versus 87.6% [20]. This is why our reference must keep
hesitations even when the listener would remove them in the edit.

### What the reference projects proved

| Project | Evidence | Implication for Studio |
| --- | --- | --- |
| ShareCut | On an 82-word AMI headset excerpt, faster-whisper had 17.1% word error rate against 24.4% for whisper.cpp. On repeated guest speech, faster-whisper missed 12 of 24 words. Whisper.cpp got the text right, but alignment accepted only 14 of the 24 [1]. | These were single runs of two pipelines, not an isolated change. Score repeated words and timing separately. |
| ShareCut | Comparing the original with a muted version flagged all 16 short or quiet words in its test and none of ten negative controls. The check could pass even if the number spoken was transcribed incorrectly [2]. | Test for lost speech when evaluating cuts later. This does not improve spelling. |
| WaveWrangler | Prefers nearby pauses and supplies context across windows. It also prompts Whisper for hesitations [3]. | Compare overlapping context against the quiet-point split we already use. No isolated accuracy result found in the pinned tree. |
| TalkCraft | Prompts for hesitations in word mode, not ordinary transcription [4]. | A different prompt is not evidence of higher filler recall. |
| WavePod | Offers key terms to its hosted recogniser. The test checks the request, not the words returned [5]. | Test a vocabulary against absent terms as well as expected names. |

### What transfers to our models

**Retries.** CrispASR reports a 45-second omission in 230 seconds of
Parakeet input. The missing passage decoded on its own. The authors
also describe the decoder inventing fillers when given short pauses [6].
On our existing episode 98 trial the full-track Parakeet logs reported
20 added words on CPU and 18 on Vulkan, not 20 and 18 verified corrections.
To check, sum field four on lines matching `gap-fill recovered` in each
`full/parakeet.stderr` from [the trial](transcription-trial.md#reproduce-the-comparison).
Compare with `CRISPASR_GAP_FILL=0` before adding another repair pass [6].

CrispASR already retries runaway Cohere decoding. On variations of one
French recording, beam search recovered 39 of 43 loops and splitting
recovered the remaining four [7]. This was a specific decoder fault,
not 43 independent recordings or a test of quiet English replies.

**Segmentation.** On TED-LIUM, WhisperX reduced word error rate from
10.52% to 9.70% using speech detection and 30-second cut-and-merge at
batch size one. Its AMI recall measure rose from 53.4% to 60.3% under
a 200 ms tolerance [8]. Studio already splits near quiet points, not
at fixed times [9]. Neither the model nor the control matches Studio.
Compare context changes without discarding low-level sound.

**Vocabulary.** In NVIDIA's TurboBias experiment on technical talks,
boosting with its greedy transducer raised phrase recall from 27% to
57% but lowered precision from 96% to 92%. Word error fell from 12.8%
to 10.7%. On earnings calls it fell only from 15.1% to 15.0% [10].
CrispASR supports both families but uses different mechanisms. Cohere's
boost applies to greedy decoding, not beam search [11]. Do not infer
the same gains. Fix the vocabulary before reading reference answers.

**Precision.** Nano F16 reproduced 934 of 953 upstream word times exactly,
versus 928 for Q8_0. Both retain the timing heads at full precision [12].
That measures agreement with another implementation, not accuracy against
a listener. Investigate F16 if a difficult passage changes between builds.

**Alignment.** Cohere's boundary refinement already improved its published
Nano timing score from 65.2 to 82.1 against the coarser output [13].
On Buckeye, FA-Bench reported 20 ms boundary F1 scores of 0.68 for
Montreal Forced Aligner and 0.16 for WhisperX given reference words [14].
F1 balances precision and recall. These studies use different acceptance
rules. Compare aligners on identical words and count missing boundaries,
not just the errors of the words both systems located.

### What to borrow from Jive Vocals

Vocals searches for representative speech to tune filters. It uses a
track-relative loudness split, spectral checks and separate thresholds
for entering and staying in speech. A candidate needs 40 qualifying
intervals and can bridge gaps of several seconds [15]. Recovering
three missing speech profiles after adjusting a spectral limit is
evidence for that task, not for locating every short interjection [16].
Borrow the idea of measuring each track against its own background.
Do not copy the profile-selection rules or require a Vocals report.

### Acoustic options accessible from Go

| Candidate | What it measures | What to check |
| --- | --- | --- |
| Short-window energy in Go | Relative level on each microphone. Our initial level screen found 19 short, quiet candidates, still unlabelled [9]. | A sound is not necessarily speech. Keep this as the simplest control. |
| WebRTC via CrispASR | Decisions on 30 ms frames without another model file [17]. | Check quiet replies and consonants at the edges. |
| Silero via CrispASR | Speech regions through the existing native library [17]. | The slice interface returns seconds, the segment interface centiseconds. Check model loading and fallback before interpreting results. |
| Silero via pure Go | `zserge/govad` embeds weights and returns frame probabilities. Its input padding differs from upstream [18]. | Check output parity first. A faster implementation is not necessarily a better detector. |

FireRed's authors report speech-detection F1 of 97.57% for FireRed,
95.95% for Silero and 52.30% for WebRTC on 9,443 multilingual FLEURS
clips [19]. That ranks detectors under those test conditions, not
transcription accuracy or preservation of laughter in a podcast.
No evidence here establishes that replacing Vocals would improve Studio.

## Conditional tests proposed after the pilot

The context trial came first. The original proposal deferred vocabulary,
detector selection, precision and Parakeet gap repair. The pilot had no
missed technical names or independently verified quiet replies.
These alternatives and their rejection criteria were proposed before
the later timing trials:

| Observation | Controlled test | Evidence against adoption |
| --- | --- | --- |
| Missing speech or words in quiet audio | Compare Parakeet gap repair on and off. Retry Nano with surrounding audio. | More invented speech, lost replies or repetitions. |
| Window boundary errors | Change split points using speech evidence, retaining every sample. | Clipped or duplicated contributions or shifted source positions. |
| Wrong names | Fix vocabulary independently of the answers, including absent terms. | Inserting a preferred name nobody said. |
| Right words, wrong times | Mark several edges by ear and waveform. Hold words fixed and compare alignments. | Better average error obtained by dropping hard words or boundaries. |
| Different output across builds | Compare Q8_0 with F16 on the same model and passages. | Extra memory or time without fewer verified errors. |

The acoustic control was relative energy per track, with WebRTC and
Silero through the existing runtime as alternatives if speech and
non-speech needed to be distinguished. Detections were to remain
separate from recognised words, never suppressing a quiet reply merely
because the two disagree.

## Original questions

The [independent alignment study](word-alignment.md) and
[reserved-dialogue trials](prepared-benchmark.md) investigated the timing
and retry questions below. They do not establish safe cut boundaries.

- Which apparent omissions are speech rather than breath, laughter or noise?
- Does giving Nano different context recover those words, or does it take 2B?
- Are the words correct but the times wrong? If so, test alignment without
  changing recognition. Never count a clean transcript as a clean edit.

## Sources

[1] [ShareCut 0.1.6 comparison](https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/transcribe-backends.md#L66-L99). Paired pipeline results.

[2] [ShareCut acoustic check](https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/filler-cut-quality.md#L1400-L1405) and [implementation](https://github.com/calebn/sharecut-studio/blob/v0.1.6/src/podcast_mcp/edits/acoustic_word.py#L110-L137). Speech protection.

[3] [WaveWrangler chunking](https://github.com/Martinez-Media/WaveWrangler/blob/475f5570f3251b1345fb0c2b941e416ce07db3a5/Packages/WaveWranglerKit/Sources/WWSpeech/TranscriptionChunking.swift#L37-L88) and [prompt](https://github.com/Martinez-Media/WaveWrangler/blob/475f5570f3251b1345fb0c2b941e416ce07db3a5/Packages/WaveWranglerKit/Sources/WWWhisperNative/CPUBridge.c#L222-L237).

[4] [TalkCraft transcription](https://github.com/Gerber-Media/TalkCraft/blob/v0.9.470/crates/engine/src/transcribe.rs#L173-L181). Mode-dependent prompt.

[5] [WavePod recogniser](https://github.com/michaelkleinhenz/wavepod/blob/v0.17.0/src/core/elevenlabs.ts#L26-L63) and [request test](https://github.com/michaelkleinhenz/wavepod/blob/v0.17.0/test/transcript.test.ts#L155-L173).

[6] [Parakeet gap repair](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/parakeet_orchestrate.cpp#L217-L247). Omission and insertion examples.

[7] [Cohere loop recovery](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/docs/validation/issue674-loops-beyond-beam5.md). Retry and split tests.

[8] [WhisperX, Table 3](https://www.isca-archive.org/interspeech_2023/bain23_interspeech.pdf). Segmentation comparison.

[9] [Episode 98 trial](transcription-trial.md) and [Go split rule](../../internal/transcription/track.go). Studio baseline.

[10] [TurboBias, Table II](https://arxiv.org/pdf/2508.07014). Phrase boosting across domains.

[11] [CrispASR hotwords](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/docs/cli.md#L987-L1017). Decoder support.

[12] [Nano conversion measurements](https://huggingface.co/cstr/cohere-transcribe-2.0-nano-GGUF/blob/e6ea048e799a67d0d41085ccb48d72f34a6aaecb/README.md). Word timing parity.

[13] [Cohere Transcribe 2 technical report](https://arxiv.org/html/2612.19230). Buckeye comparison and boundary head.

[14] [FA-Bench, section 2.3 and Table 1](https://arxiv.org/pdf/2609.32396). Boundary scoring.

[15] [Jive Vocals speech selection](https://github.com/linuxmatters/jive-vocals/blob/2a624c3384b52a6177d5f03688b299a27d01b3e1/internal/processor/analyser_vad.go#L305-L527). Candidate rules.

[16] [Jive Vocals spectral change](https://github.com/linuxmatters/jive-vocals/commit/a3dede6442d041bb08fac15f75e0ef869da2ea1a). Profile recovery.

[17] [CrispASR detection interfaces](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/crispasr_c_api.cpp#L825-L951), [WebRTC](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/webrtc_vad.cpp#L1-L40) and [fallback behaviour](https://github.com/CrispStrobe/CrispASR/blob/v0.8.61/src/crispasr_vad.cpp#L183-L295).

[18] [govad](https://github.com/zserge/govad/blob/74750eabf3a4a997046cb499defdd4dd6d1284bf/vad.go#L172-L182) and [Silero context](https://github.com/snakers4/silero-vad/blob/v5.1.2/src/silero_vad/utils_vad.py#L55-L82).

[19] [FireRed detector comparison](https://github.com/FireRedTeam/FireRedVAD/blob/c30ec49e8cc69642b0ee65362eba11b9d11c6e54/README.md#L22-L35). Frame classification.

[20] [Coats, Keeping the Ums, Table 1](https://aclanthology.org/2026.wac-1.18.pdf). Verbatim and normalised scoring.
