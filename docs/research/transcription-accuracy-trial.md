# Episode 98: what the listener heard

19 December 2026, updated 20 December. Test **word placement** before
adding a filter for invented speech. All three models recognised a phrase
that the listener heard after a quiet snigger. Nano placed most of it
on the snigger and the gap. Filtering out those words would lose real speech.

## What the answers establish

Martin labelled 12 eight-second clips without seeing predictions. Four
came from each processed track. We chose suspected problems, agreements
and the count-in, not a random sample. The [saved full-track runs](transcription-trial.md)
preserve the context the models originally heard. No model ran again.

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
between them. The [next test](../proposals/transcription-accuracy.md)
must preserve the complete phrase once and check both ends of its span.

No model placed a word on the mouth noise or in the quiet clip.
Around the latter, Parakeet had two untimed words on CPU and three on
Vulkan between timed neighbours more than five minutes apart. We cannot
assign them to that clip. There was no independent example of a quiet
spoken reply. There are no checked word boundaries or edited joins.

## How to check the comparison

Keep all inputs and per-clip results private. The local pack contains
`results.html` with the original answers, audio, model rows and a longer
version of the clip. The separate `02-tail.wav` contains only seconds
8 to 14 of that version. The listener's follow-up is in `02-tail.json`.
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
