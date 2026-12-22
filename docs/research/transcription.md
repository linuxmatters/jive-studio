# Local transcription for editing a conversation

Research note, 19 December 2026. These are the original trial recommendations, not a dependency decision.

## Summary

**Test Cohere Transcribe 2 Nano in verbatim mode first.** Compare it with
NVIDIA Parakeet TDT 0.6B v3 on the same processed episode 98 tracks.
Both scored well on disfluent English speech, but Nano located word
boundaries much more accurately in Cohere's comparison [2] [3]. Test
a separate sound detector for laughter, coughs and claps. Derive pauses
from the aligned conversation, not from missing words [4] [20] [21].
See the [episode 98 measurements](transcription-trial.md) for the later
local comparison. The model scores below come from published studies.

The first [Go comparison](transcription-trial.md) tested all three models,
including the larger Cohere model. The [listening pilot](transcription-accuracy-trial.md)
and later [timing benchmark](prepared-benchmark.md) checked different
aspects of accuracy. The original [trial protocol](#episode-98-trial)
below also covers listening and editing tests.

## Findings

### What the editor needs to see

The [brief](../BRIEF.md#what-a-good-edit-sounds-like) calls for one editable
transcript, including the parts that a polished transcript drops. Consider
this invented exchange. Times are illustrative, not from a recording.

```text
00:12.0  Bea   I was, erm, I was going to say Linux.
00:13.2  Kit   [cough]
00:14.1  Tom   [laughs] You did.
00:15.4        [pause 2.1 s]
```

The second "I was" matters even if it reads poorly. Kit's cough can be
muted without shortening Bea's sentence. Tom can laugh and speak at once.
Only the last row offers a possible cut across all tracks. Do not turn
every sound into a suggestion or every hesitation into a mistake.

Keep three kinds of information behind the same transcript:

| What appears | Where it comes from | What the editor can do |
| --- | --- | --- |
| Words, fillers, fragments and repetitions | Timed recognition on one presenter track | Correct the spelling or preview an audio edit. |
| Laughter, a cough or a clap | A sound on one track, possibly during a word | Listen, refine the range or set a sync point. |
| A long pause | A gap in the whole conversation after alignment | Listen to both sides and shorten or restore it. |

### Why a good transcript can make a poor editor

Word error rate counts inserted, deleted and substituted words against a
reference. The result depends on what the reference and scoring rules keep.
In a study of 57 Australian and New Zealand clips, Whisper narrowly beat
CrisperWhisper 2 on normalised word error rate (12.11% versus 12.44%).
Whisper recovered **8 of 129 fillers**. CrisperWhisper 2 recovered 87.6%.
That is evidence about the measure, not a result for British podcasts [5].

Nyra scores fillers, vocal sounds, unfinished words and repetitions separately.
F1 combines precision (how many detections were right) and recall (how many
real examples the system found). It is not the percentage retained. These
are English F1 scores out of 100 on the same 4,957 clips [4].

| Model in Nyra's test [4] | Fillers | Repetitions | Vocal sounds |
| --- | ---: | ---: | ---: |
| Cohere Transcribe 2 Nano, pre-release | 95.2 | 87.0 | 0.0 |
| Cohere Transcribe 2, pre-release | 96.3 | 86.9 | 0.0 |
| CrisperWhisper 2.0 | 94.3 | 87.8 | 83.5 |
| Whisper large-v3 | 9.4 | 6.4 | 0.0 |

**Caveat:** Nyra makes CrisperWhisper. The Cohere rows are not the released
weights. The vocal category combines sounds and does not measure isolated
handclaps. A zero means no credit for those labels, not that the recording
lost the sound. Nyra's fragment scoring can credit the position without
the right fragment, so check what the editor actually sees [4] [6].

CrisperWhisper 2.0 is the closest fit here for a single transcript containing
words and vocal sounds. Its software is MIT-licensed, but the large model's
terms restrict **both the weights and outputs**, including timestamps, to
non-commercial use without a separate licence. Do not make it the default
for a general-purpose podcast editor [6].

### Which speech model to try

Cohere released Transcribe 2 and Nano on 7 December 2026. Both use the
Apache 2.0 licence. These are not the earlier March model. Nano has
450 million parameters versus 2 billion for the larger model [1].

The following comparison uses **Cohere's own report**, not the Nyra table
above. The first score measures disfluencies on English speech. Cohere
adjusted the treatment of hyphenated repetitions. The second measures
words on the Buckeye corpus with **both** ends within 50 ms of the reference.
Do not combine the two scores or compare them to the percentage of edits
that sound natural [3].

| Model [3] | Disfluency F1 | Word timing F1 | Recommendation |
| --- | ---: | ---: | --- |
| Transcribe 2 Nano | 84.42 | 82.1 | First trial on CPU. |
| Transcribe 2 | 84.65 | 82.7 | Try if Nano misses too many words or names. |
| Parakeet TDT 0.6B v3 | 85.47 | 15.1 | Strong comparison for speech. Listen closely to edits at word edges. |

On the same timing test, switching Nano from its 10 ms boundary output to
the coarser 80 ms output dropped its score to 65.2. Qwen3-ASR with
Qwen3-ForcedAligner scored 69.0. The runtime's choice of timing method
can change the ranking without changing a single word [2] [3].

On the English disfluency test, the larger Cohere model reduced verbatim
word error from 4.21% to 3.64%. Its gains on timing and disfluencies do not justify
starting with the larger download [1] [3]. Parakeet v3 uses CC BY 4.0 and
NVIDIA's NeMo implementation reports word times. Use v3 for this comparison
rather than attributing those results to v2 [12].

### How to run the trial from Go

Separate the model (what the system learnt) from the runtime (how the
desktop runs it). Verify the model first, then check the exact runtime,
weight conversion and hardware the application would ship.

1. **Reference:** Run the released `CohereLabs/cohere-transcribe-2.0-nano`
   locally on the short reference passage. The documented Transformers
   path takes 16 kHz mono, keeps fillers and repetitions in verbatim mode
   and splits audio longer than 35 seconds at quiet points. Request the
   10 ms word boundary output, not the 80 ms output. Neither interval is an
   accuracy guarantee. Use this run to check conversions, not as the human
   reference or a proposed Python dependency for Studio [2].
2. **Desktop candidate:** Try the CrispASR command-line tool from Go with
   its Nano Q8_0 file and full JSON word output. This tests the actual
   result before binding the editor to native libraries. The MIT-licensed
   runtime lists a Go binding, Linux CPU, CUDA and Vulkan builds, Apple
   Silicon Metal, Intel Mac CPU and Windows builds. Keep the CPU build as
   the baseline. Its Linux Vulkan build does not fall back to CPU [7] [8].
3. **Check the interface:** Confirm the same words and times survive the
   Go binding before choosing it. The binding guide documents Go segment
   times in centiseconds, unlike Python seconds. Verify word units,
   missing times and offsets after a long gap with a known recording.
   Do not turn missing times into zero or allow a guessed cut [9].
4. **Alternative port:** If the first port loses boundaries, try the MIT
   `transcribe.cpp` command or C interface. Its Nano conversion is distinct.
   It documents untimed chunks on alignment failure and boundary changes
   of over a second with some quantised weights. Check timing again after
   changing precision even if the text looks identical [10] [11] [26].

CrispASR reports a 504 MB Q8_0 file and 928 of 953 word times identical
to the upstream reference, compared with 767 for Q4_K. That measures
agreement with the model, **not** with a human. On a 25-second German
clip, it reports 4.9 times real time on four shared x86 CPU threads and
17.1 times on a busy M1 using Metal for Q8_0. These best-of-three figures
are not a speed prediction for a whole episode [8].

For Parakeet, check the native word output against NeMo [12]. If using
sherpa-onnx, its Go offline result exposes tokens, timestamps and durations
rather than ready-made word spans. A token can be part of a word. Its
predicted duration advances the decoder and can be zero. Never extend
a word to the next token across a long pause [13] [14].

### Where Whisper still helps

Keep `whisper.cpp` as a familiar control if the shortlist disappoints.
It has local CPU, Metal, CUDA and Vulkan support, but labels word timing
experimental. When voice detection skips silence, its raw token times
and the times mapped back to the original recording can differ [15] [16].
`faster-whisper` offers a Python performance comparison, not a different
training objective. Do not infer filler retention from its speed [27] [28].

A prompt is worth testing but not relying on. On ten meeting clips,
Rooster increased filler recall for `whisper.cpp` large-v3-turbo from
5.4% to 88.6% with a verbatim prompt. In a separate 24-minute synthetic
test the prompted run missed about 66 words, including a 15-second stretch.
Check for missing speech as well as invented words in silence [17].

**Forced alignment** locates words from a supplied transcript. It does
not discover an "erm" absent from that transcript. Nano can align supplied
words itself. WhisperX uses a language-specific model and documents
limitations with overlaps and some numbers or symbols [2] [18]. If a cut
sounds wrong, retry it with the correct words and then with hand-marked
times. This separates recognition errors from timing and mixing errors.

Measure early and late errors separately. In FA-Bench's TIMIT test,
Whisper placed both ends about 150 ms early on average, yet its mean
duration error was within 16 ms. A check of word lengths alone would
have missed the problem. Do not apply a blanket time correction based
on another corpus [19].

### Laughter, coughs and claps

**Try YAMNet as a locator, not a cutter.** Google's quantised model is
about 4.1 MB and uses the Apache 2.0 licence. It scores 521 categories,
including laughter, chuckles, coughs, throat clearing, breathing, clapping
and applause. Clapping and applause are separate labels. That does not
establish that it recognises one isolated sync clap [20] [21].

Test the full track, not just regions marked as speech. Use 975 ms of
16 kHz mono audio per prediction and move forward 480 ms. The 960 ms
feature window needs that extra audio. Keep scores for the target classes
even when speech scores highest. Scores are not calibrated across classes
[20] [22]. For a Go desktop trial, call LiteRT through its C interface.
The extra native library on Linux and macOS is a packaging cost to weigh
against the listening time saved [29].

Group consecutive hits on the same track for review. Play the surrounding
audio from the marker. A window containing a cough is not a safe mute
range. For a clap, let the editor mark the precise transient in the waveform
even if detection fails. Preserve laughter over speech and leave normal
breaths alone. A "hesitation" can be a spoken filler, a repeated start or
a deliberate gap. Do not infer intent from a label.

SenseVoiceSmall is a useful alternative if running two models costs too
much. It can tag English speech with laughter, coughing and applause.
Its model card does not establish precise start and end times for those
sounds or recall on single claps [23]. Test that before substituting it
for separate word and event measurements.

### Long pauses

Do not ask a speech recogniser how long the conversation was silent.
The [synthetic prototype](https://github.com/linuxmatters/jive-studio/blob/8e64718524b8cebf212d13fede6b9e473b3562db/experiments/guigui/conversation.go)
checks for exact zero samples across all three tracks. The measurements
below show how much that differs from a quiet microphone. See the [local check](#local-check).

1. Estimate speech intervals on each track. Silero VAD is an MIT-licensed
   voice activity detector with an ONNX model that can return sample
   positions at 16 kHz [24]. Start without dropping audio before recognition.
2. Map speech, sounds and music onto the shared clock. Combine occupied
   intervals across presenters. Check gaps against signal levels and
   listen for quiet replies that the recogniser missed. A gap between
   recognised words is not enough. Keep uncertain audio.
3. Within the retained conversation, compare gaps with this episode's
   normal handovers. Exclude the count-in, preamble and postamble from
   the estimate. Show the length of an unusually long gap and preview
   **Shorten** in context. Do not apply a fixed duration to every show.

### Local check

I measured only the three `testdata/LMP-98-*-LUFS-16-processed.flac`
files. Each is mono, 16-bit, 44.1 kHz. Together they contain 6,512.55
seconds of track audio, about 108.5 minutes for a roughly 36-minute show.
These are per-track measurements before alignment, **not** amounts of
silence to remove. No audio or transcripts were sent to a service.

| Track | Duration (s) | Longest run of zero samples (s) | Longest run below -60 dBFS (s) |
| --- | ---: | ---: | ---: |
| Mark | 2,170.79 | 21.59 | 103.65 |
| Martin | 2,172.37 | 6.49 | 42.64 |
| Popey | 2,169.39 | 5.27 | 62.37 |

**Method, 19 December 2026:** Read sample counts and format with
`ffprobe`. Count consecutive zero samples in decoded signed 16-bit audio.
Cross-check with FFmpeg using float samples and a threshold below one
16-bit step. Repeat at -60 dB relative to full scale. The two filters
below report runs of at least a second [25]. The second threshold is a
diagnostic, not a proposed default.

```text
aformat=sample_fmts=flt,silencedetect=noise=0.000001:d=1
aformat=sample_fmts=flt,silencedetect=noise=-60dB:d=1
```

This is a useful test for invented words on idle microphones. It cannot
tell us whether another presenter was talking or whether a pause was
intentional. Check the synchronised tracks before drawing either conclusion.

## Episode 98 trial

The original protocol proposed using the editor for a listening test.
The model comparison and subsequent pilot are complete, but did not
judge ten edited joins. The protocol excluded raw companion files,
Vocals reports, hosted inference, speaker identification and automatic
synchronisation.

1. **Make a private reference before seeing predictions.** Mark "four"
   on each waveform and set programme Start and End. Keep the count-in
   for a separate navigation test. Choose five to ten minutes including
   all three speakers. Mark ten real edit decisions and passages to leave
   alone. Include difficult names, a quick interjection, speech over
   speech, repeated fragments and a quiet interval. If no cough or clap
   occurs, record "not observed", not a perfect score. Use a separate
   labelled example for any missing event.
2. **Run the same passage per presenter.** Keep the original file and
   sample positions for playback. Resample a copy for analysis. Map a
   result back once using its chunk start and the original sample rate,
   then apply that track's sync offset. Do not add the chunk offset twice
   if the runtime already returns file times. Preserve the omitted time
   if a later trial skips silence. Test a word immediately after a gap.
3. **Compare Nano with Parakeet v3.** Check the reference implementation
   and the proposed native build separately. Use the same input, language
   and scoring rules. Record the weight revision, precision, runtime
   commit, timing method, prompts, chunking, hardware and thread count.
   Keep the results local. Test startup and transcription offline after
   installing the models. Cache the results so review does not require
   another inference run.
4. **Listen before choosing.** Compare the ten edited joins without
   showing the listener the engine names. Replay the same changes with
   hand-checked times if they sound wrong. Prefer the run with fewer
   damaged words and manual repairs, then lower active editing time.
   A recogniser should not win by leaving out hard passages.
5. **Check the full episode and then a different episode.** Include chunk
   boundaries, each speaker's longest quiet stretch and the last exchange.
   Verify the results on a modest CPU and an accelerated machine. Include
   model loading, decoding and analysis of all three tracks in preparation
   time. Do not count unattended work against the
   [active editing target](../BRIEF.md#manual-editing-and-an-automatic-first-cut).

### What to record for each run

| Question | Measure |
| --- | --- |
| Was the conversation intact? | Verbatim word error rate, missing passages, wrong names and invented words per quiet track-hour. |
| Did the editor see the things worth editing? | Correct, missed and spurious examples per class and speaker. Report precision and recall for fillers, repetitions, partial words, laughs, coughs and claps separately. Accept equivalent "uh" and "er" spellings for detection, not missing events. |
| Were timings useful? | Signed start and end errors, median and 95th percentile absolute errors for matched words. Also count missing, extra and untimed words. Count words with both ends within 50 ms and 100 ms. These are reporting bands, not safe-cut rules [19]. |
| Did the edit sound right? | Clipped syllables, lost replies, wrong-track changes, false pause suggestions and joins needing repair out of ten. Check preview against the exported FLAC. |
| Was review faster? | Active minutes, false markers per hour of programme, preparation time, peak memory and model size. Report both track minutes and programme minutes per minute of processing. |

## Open questions

These were questions from the original study. See the later
[timing benchmark](prepared-benchmark.md), [independent alignment](word-alignment.md)
and [event comparison](prepared-events.md) for the evidence since collected.

- Does the released Nano model keep British "erm" and "er" and brief
  replies when the speaker has been quiet for a minute?
- Does the native build preserve word times through chunk joins and
  produce the same edit on Linux CPU and Apple Silicon?
- Does a sound detector save more listening time than it adds in false
  markers, particularly during laughter or speech over a cough?

## Sources

1. [Cohere release notes, 7 December 2026](https://docs.cohere.com/v2/changelog/transcribe-2) - Model sizes, languages and licence.
2. [Cohere Transcribe 2 Nano model card](https://huggingface.co/CohereLabs/cohere-transcribe-2.0-nano) - Verbatim mode, inference, alignment and chunking.
3. [Cohere Transcribe 2 technical report](https://arxiv.org/html/2612.19230) - Tables 6 and 11 compare timing and disfluencies.
4. [Nyra Verbatim Speech Benchmark](https://github.com/nyrahealth/nyra_verbatim_speech_benchmark) - English results and scoring conventions.
5. [Coats, Keeping the Ums](https://aclanthology.org/2026.wac-1.18.pdf) - Table 1 compares filler recall with normalised word error.
6. [Nyra, CrisperWhisper 2.0 large licence](https://huggingface.co/nyralabs/CrisperWhisper2.0_large/blob/main/LICENSE.md) - Separate terms for software, weights and output.
7. [CrispASR](https://github.com/crispstrobe/crispasr) - Native backends, platform builds and runtime licence.
8. [CrispASR Nano conversion](https://huggingface.co/cstr/cohere-transcribe-2.0-nano-GGUF) - Model files, timing comparisons and hardware measurements.
9. [CrispASR binding documentation](https://github.com/CrispStrobe/CrispASR/blob/v0.8.57/docs/bindings.md) - Time units and differences between wrappers.
10. [transcribe.cpp, Cohere v2](https://github.com/handy-computer/transcribe.cpp/blob/main/docs/models/cohere-v2.md) - Chunk offsets, failed alignment and quantisation.
11. [transcribe.cpp, Nano](https://github.com/handy-computer/transcribe.cpp/blob/main/docs/models/cohere-transcribe-2.0-nano.md) - Model revision, size and short-clip timings.
12. [NVIDIA Parakeet TDT 0.6B v3](https://huggingface.co/nvidia/parakeet-tdt-0.6b-v3) - Licence, languages and NeMo timestamps.
13. [sherpa-onnx Go result, v2.0.4](https://github.com/k2-fsa/sherpa-onnx-go-linux/blob/v2.0.4/sherpa_onnx.go#L968-L1007) - Offline token fields.
14. [sherpa-onnx NeMo decoder, v2.0.4](https://github.com/k2-fsa/sherpa-onnx/blob/v2.0.4/sherpa-onnx/csrc/offline-transducer-greedy-search-nemo-decoder.cc#L156-L196) - Duration is a frame advance.
15. [whisper.cpp](https://github.com/ggml-org/whisper.cpp) - Platforms, accelerators and experimental word timing.
16. [whisper.cpp C interface](https://github.com/ggml-org/whisper.cpp/blob/master/include/whisper.h) - Original versus processed token times.
17. [Rooster, We measured how many ums speech-to-text keeps](https://rooster.cam/blog/speech-to-text-filler-words) - Small controlled prompt experiment.
18. [WhisperX](https://github.com/m-bain/whisperX) - Forced alignment, dictionary limits and overlap.
19. [FA-Bench](https://arxiv.org/pdf/2609.32396.pdf) - Boundary bias and the effect of excluding errors.
20. [Google YAMNet classifier](https://www.kaggle.com/models/google/yamnet/TfLite/classification-tflite) - Quantised model, licence, input and scores.
21. [YAMNet class map](https://github.com/tensorflow/models/blob/master/research/audioset/yamnet/yamnet_class_map.csv) - Exact event categories.
22. [YAMNet model description](https://github.com/tensorflow/models/tree/master/research/audioset/yamnet) - Window and hop lengths.
23. [SenseVoiceSmall](https://huggingface.co/FunAudioLLM/SenseVoiceSmall) - Speech and sound tags in one model.
24. [Silero VAD](https://github.com/snakers4/silero-vad/blob/master/README.md) - Licence, speech intervals and sample rates.
25. [FFmpeg silencedetect](https://ffmpeg.org/ffmpeg-all.html#silencedetect) - Threshold and duration semantics.
26. [transcribe.cpp](https://github.com/handy-computer/transcribe.cpp) - Native interface and platform support.
27. [faster-whisper](https://github.com/SYSTRAN/faster-whisper#benchmark) - Python runtime, word times and CPU or GPU benchmarks.
28. [OpenAI Whisper](https://github.com/openai/whisper/blob/main/README.md) - Model variants and licence.
29. [LiteRT C libraries](https://developers.google.com/edge/litert/build/reduce_binary_size) - Linux and macOS builds.
