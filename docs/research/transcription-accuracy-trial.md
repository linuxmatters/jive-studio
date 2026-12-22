# Episode 98: what the listener heard

**Keep the full-track pass.** Changing the surrounding audio corrected
one misplaced phrase but lost short contributions. This initially
suggested testing a retry only where the first pass gave a reason to
doubt the timing. The later [variant trial](prepared-variants.md) found
no timing improvement over the unmodified 2B pass. Do not replace the
transcript automatically.

The listening pilot ran on 19 December 2026. The [context trial](#context-trial)
followed on 20 December. [Reproduce both comparisons](#run-the-go-comparison).

## What the answers establish

Martin labelled 12 eight-second clips without seeing predictions. Four
came from each processed track. We chose suspected problems, agreements
and the count-in, not a random sample. The [saved full-track runs](transcription-trial.md)
preserve the context the models originally heard. The pilot used those
saved results without new inference.

| Check | Nano | Parakeet | Cohere 2B |
| --- | ---: | ---: | ---: |
| Substitutions / deletions / insertions against 119 words | 2 / 4 / 1 | 3 / 2 / 1 | 4 / 2 / 1 |
| Hesitation sounds returned as fillers, out of 4 | 1 | 1 | 2 |
| Repeated word runs with the right word and count, out of 3 | 2 | 2 | 1 |
| Complete three-word restart, out of 1 | 0 | 1 | 0 |
| Technical names recognised, out of 5 | 5 | 5 | 5 |
| Presenters with the shared count-in word, out of 3 | 2 | 1 | 3 |
| Word starts in 3 clips with no reported speech | 4 | 0 | 0 |

The counts matched on CPU and Vulkan. The middle four rows describe
parts of the first row's sample. Do not add them to its errors.
The last two rows are separate checks. These are differences from one
listener, not an episode error rate or enough evidence to rank models.

- All three missed a pair of hesitation sounds as fillers. Nano omitted
  both. Parakeet returned one ordinary word and 2B returned it twice.
  On another passage 2B recovered a hesitation but changed the first
  word of a repeated pair into a filler. More fillers need not mean
  better coverage of the speech an editor wants to remove.
- All three differed from the listener on a plural, a short extra word
  and the length of a threefold repetition. Agreement alone would miss
  all three differences. The listener and the models can both be wrong.
- The count-in word missed by both Nano and Parakeet reached about
  -11 dBFS in its loudest 100 ms, louder than the other two. Low level
  does not explain this miss. On another track Nano reported 790 ms
  and 2B just 80 ms for the same word. The listener did not mark edges.

## Correct words, wrong audio

On 20 December Martin clarified that the sound was an almost silent,
under-the-breath snigger. The label `[laugh]` describes a sound, not a
spoken word. He then transcribed the next six seconds separately.
All three models returned his phrase once across the combined 14 seconds
after joining two separately written initials. This follow-up is separate
from the 119-word comparison.

| Model | First word starts (s) | Last word ends (s) | Word starts before the extension |
| --- | ---: | ---: | ---: |
| Nano | 3.36 | 12.58 | 4 |
| Parakeet | 10.75 | 20.35 | 0 |
| Cohere 2B | 10.94 | 12.58 | 0 |

Times are relative to the original clip and matched on CPU and Vulkan
for the measures shown. The listener heard the phrase entirely between
8 and 14 seconds. Nano started at least 4.64 seconds too early. Parakeet
extended the final word at least 6.35 seconds too far. Only 2B placed
the full phrase inside the checked interval. That does not establish
precise word boundaries.

The original track's 100 ms blocks from 4.0 to 10.9 seconds all had
root mean square levels below -75 dBFS. The next sound reached -14 dBFS.
Both sounds fall in the **same** recognition window. There was no split
between them. The [context trial](#context-trial) required keeping the
complete phrase once and checking both ends of its span.

No model placed a word on the mouth noise or in the quiet clip.
Around the latter, Parakeet had two untimed words on CPU and three on
Vulkan between timed neighbours more than five minutes apart. We cannot
assign them to that clip. There was no independent example of a quiet
spoken reply. There are no checked word boundaries or edited joins.

## How to check the listening pilot

Keep all inputs and per-clip results private. The local pack contains
`results.html` with the original answers, audio, model rows and a longer
version of the clip. The separate `02-tail.wav` contains only seconds
8 to 14 of that version. The listener's follow-up is in `02-tail.json`.
The original listening page is `renders/episode-98-reference/index.html`
and its manifest is `renders/episode-98-reference/manifest.json`.
For a fresh pack, the fixed annotation instructions were:

1. Write what you hear, including fillers, repeated words and mistakes.
   End an abandoned word with a hyphen rather than completing it.
2. Use `[quiet]` for no audible sound, `[unclear]` for uncertain speech
   and labels such as `[laugh]` or `[cough]` for other sounds. A blank
   is unfinished. Do not enter timestamps or suggest edits.
3. Choose **Save answers**. Keep the original answers unchanged and each
   pack, its answers and follow-up separate. Do not commit or upload them.

If answers are missing, prepare the scoring path and report unscored
clips separately. Never fill in a missing human answer.
The count-in was a familiar navigation check rather than independent
recognition evidence. The pilot was diagnostic, not a blind sample of
the episode.

From the repository root, this local
analysis rechecks the frozen inputs and builds the page without inference:

```sh
python3 renders/episode-98-reference/pilot.py
```

This is a disposable check of these saved runs, not a scorer for new
outputs. The script and pack are outside Git. The comparison used:

1. Match `testdata/episode-98-answers.json` to pack `episode-98-pilot-1`
   and its manifest by ID, not file order. All 12 answers were present.
   Check each WAV digest and compare its decoded samples with the same
   half-open range of the processed 44.1 kHz FLAC.
2. Read `renders/trial/{cpu,vulkan}/full/*.json` on each source clock.
   Inspect neighbouring words across both edges. For the six conversation
   clips, start with words whose midpoint lies in the excerpt. Exclude
   three clipped endings and their completions, two unclear stretches,
   a preceding word crossing the left edge and two possible word fragments
   with uncertain spelling. Do not treat sound labels as spoken words.
3. Ignore case and surrounding punctuation. Treat shortened spellings of
   "because" alike, join the split operating system name and count
   "er", "err" and "uh" as equivalent. Keep each repetition. Sum the
   minimum word edits per clip, not across clip boundaries. Count the
   doubled hesitation separately from repeated complete words.
4. For the three count-in clips, check only the shared cue between 64
   and 66 seconds on each source. For the three clips without speech,
   count starts inside the clip even if the end falls outside. Do not
   report those as insertion errors without checking the wider recording.

## Context trial

The completed experiment changed where each
eight-second clip fell within 28 seconds of audio. The first window had
six seconds before the clip and 14 after. The second had 14 before and
six after. Both contained the full follow-up. This changes the audio
on both sides, not just the amount of preceding speech. Compare the two
positions within a model. Neither is the original full-track pass.

The fixed protocol compared the saved CPU baseline and identical decoded
samples per model. Reproducing the original window first was the control:
differences in words or source times needed explaining before attributing
changes to context. Success on the snigger required the complete phrase
once across the clip and tail (joining split initials for word scoring),
with every edge inside seconds 8 to 14. Early starts, late ends, untimed
words, duplications and omissions were separate measures. The word
scorer was not to reuse exclusions that depended on particular model
predictions. The experiment excluded editor changes, production default
selection, automatic cuts and detector, vocabulary, precision or gap
repair tests.

### Did the phrase move to the right passage?

The listener heard the phrase between seconds 8 and 14. All six Cohere
results below contained the complete phrase once. None lost or duplicated
it, lacked times or ended late. The times describe model output, not
human measurements of word boundaries.

| Model | Clip position | First start to last end (s) | Starts before 8 s |
| --- | --- | ---: | ---: |
| Nano | Original | 3.36 to 12.58 | 4 |
| Nano | 6 s | 3.12 to 12.57 | 4 |
| Nano | 14 s | 10.95 to 12.57 | 0 |
| 2B | Original | 10.94 to 12.58 | 0 |
| 2B | 6 s | 10.94 to 12.58 | 0 |
| 2B | 14 s | 10.95 to 12.59 | 0 |

At 14 seconds, Nano placed every word within the checked interval.
At six seconds it started even earlier than before. The larger model
needed no repair here. The two initials count as one term for comparing
text, but each reported word start counts for checking timing.

### What else changed?

S, D and I are substitutions, deletions and insertions against the
same 119 reference words. The last column counts literal matches of the
shared cue between seconds 64 and 66 on each source, not all audible
responses. The cue is outside the 119 words.

| Model | Clip position | S / D / I | Fillers / 4 | Repeated runs / 3 | Count-in / 3 |
| --- | --- | ---: | ---: | ---: | ---: |
| Nano | Original | 2 / 4 / 1 | 1 | 2 | 2 |
| Nano | 6 s | 3 / 4 / 1 | 1 | 2 | 2 |
| Nano | 14 s | 2 / 5 / 1 | 1 | 2 | 1 |
| 2B | Original | 4 / 2 / 1 | 2 | 1 | 3 |
| 2B | 6 s | 3 / 4 / 1 | 2 | 1 | 1 |
| 2B | 14 s | 2 / 4 / 1 | 2 | 1 | 1 |

- Both models changed a correct word in an ordinary sentence at six
  seconds. Only 2B recovered it at 14 seconds. The difference was
  inside the clip, not a clipped ending.
- At 14 seconds Nano omitted a count-in reply it had recognised.
  At six seconds 2B omitted both short replies. At 14 seconds it
  omitted one and wrote a homophone for the other. The homophone still
  gives the editor a place to look, unlike an omission.
- Neither model recovered the single restart or the doubled hesitation.
  On the latter, 2B changed two substitutions to two deletions. Nano
  changed another filler substitution to a deletion at 14 seconds.
  Counting substitutions alone would make these look like improvements.
- All five technical names survived. Neither model started words on
  the quiet or mouth-noise controls. No words lacked times in the 50
  new windows. There were no verified quiet replies or clearly abandoned
  words to score. The three clipped endings and two uncertain fragments
  are not evidence of false starts.

The [Go scorer](https://github.com/linuxmatters/jive-studio/blob/fac820bd347c2d92baf571c16d66f8a03795b0f5/cmd/transcribe/score.go) reproduced all three
original CPU word counts and edit totals. It uses the listener's word
positions to exclude two ambiguous sounds. It ignores the unclear
opening and the stretch between the two known anchors in the other
unclear answer, retaining repetitions of the right anchor. It checks
trailing fragments by prefix, not by a list of model completions.
We checked the filler, repetition, restart, name and homophone counts
against the paired text in the private report.

### Controls and cost

The original recognition window ran from 856.350 to 886.300 seconds
on the source clock. Running it alone reproduced all five Nano words
and four 2B words, including punctuation and both times, exactly.
For each of the 25 input pairs we checked the bounds and SHA-256 of
the mono 16 kHz float samples against an independent decode of the
processed track. All matched. A second run reproduced all 50 transcripts,
including times.

We used the [original CPU settings](transcription-trial.md#reproduce-the-comparison)
on the AMD Ryzen AI Max+ 395. Go 1.27.5 loaded the AVX-512 CPU build
of CrispASR 0.8.61, eight threads, OpenBLAS limited to one thread,
English verbatim, no prompts. The [catalogue](../../internal/transcription/catalogue.go)
pins and verifies cstr Q8_0 Nano at `e6ea048e799a67d0d41085ccb48d72f34a6aaecb`
and 2B at `22225efed010d41d55c7b6e188111088fab07be4`.
Parakeet used only its saved CPU results. We did not rerun the GPU trial.

The repeat measured one process per model. Each position includes
12 windows, or 336 seconds of input. Total includes model verification,
loading, decoding, inference and saving results, not pack validation.
Peak resident memory is the process high-water mark, excluding FFmpeg.

| Model | Load (s) | Control (s) | 6 s position (s) | 14 s position (s) | Total (s) | Peak MiB |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Nano | 0.25 | 0.47 | 4.94 | 4.98 | 11.96 | 1,609 |
| 2B | 0.97 | 1.28 | 14.57 | 14.85 | 33.80 | 4,467 |

### Run the Go comparison

Run this historical protocol from [revision fac820b](https://github.com/linuxmatters/jive-studio/tree/fac820b) in a disposable checkout. The listening-pilot scorer and window comparison have been retired.

From the repository root in the development shell, use the private
pilot pack above and a saved `cpu/full` directory from the
[original trial](transcription-trial.md#reproduce-the-comparison).
The commands below use the cached CPU library, models and Linux x86-64
socket filter on the trial workstation. Set `trial` to the original
trial directory containing `offline.bpf`. The output includes private
words. Always use a fresh directory for inference.

```sh
set -eo pipefail
umask 077
trial=renders/transcription-IzGeUb8O
cpu="$PWD/bin/asr/avx512/libcrispasr-linux-x86_64-avx512"
export CGO_CFLAGS="-I$cpu/include" CGO_LDFLAGS="-L$cpu/lib"
export LD_LIBRARY_PATH="$cpu/lib:$(dirname "$(g++ -print-file-name=libstdc++.so.6)"):${LD_LIBRARY_PATH:-}"
export OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
go build -tags crispasr -o bin/transcribe ./cmd/transcribe
out=$(mktemp -d renders/context-XXXXXXXX)
echo "$out"
for model in nano cohere; do
    setpriv --no-new-privs --seccomp-filter "$trial/offline.bpf" \
        bin/transcribe windows "$model" "$out" >"$out/$model.log" 2>"$out/$model.stderr"
done
bin/transcribe score "$trial/cpu/full" "$out" >"$out/scores.txt"
```

Repeat only the last command to score saved results. The scorer still
checks the WAVs against the processed FLACs. It needs the linked library,
not model weights. Running with sockets denied from a directory without
models produced a byte-identical report. The scorer rejects different
control words or times, inconsistent input hashes and wrong window offsets.

### Recommendation at the time

Test **selective retries**, not a fixed window for every passage.
Before looking at new answers, fix a rule for flagging suspect spans,
such as words covering a long quiet interval. Take fresh passages from
other episodes, including unflagged controls, short replies, laughter,
repetitions and quiet speech. Have a listener mark the speech interval
without seeing predictions. Compare the untouched pass with a shifted
Nano retry and a 2B retry on the same samples. Count corrected spans,
missed faults, new errors and extra time. If a retry changes the words,
do not assume that the new version is right.

This pilot supplied one confirmed placement fault, not a success rate.
We did not test automatic selection, exact word edges or the sound of a cut.

Subsequent work compared [fixed-text word alignment](word-alignment.md)
on these recognition chunks and [selective retries, agreement and
refinement](prepared-variants.md) on separate dialogues. Those results
did not justify automatic timing repair.
