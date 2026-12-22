# Episode 98: reviewing the unedited conversation

20 December 2026. **Use the markers to find passages, not to make cuts.**
The original read-only desktop trial covered all 36:12.3 of the
recording. It found 80 places to check. The
[original listening pilot](transcription-accuracy-trial.md)
shows a weakness: none of its eight hesitations, repeated runs or restarts
got the right marker type. We do not know which the producer would remove.

## Try it

Run this historical protocol from [revision b89841a](https://github.com/linuxmatters/jive-studio/tree/b89841a) in a disposable checkout. This is the retired read-only marker trial, not the current editor.

**For a blind check, listen before opening the editor.** Open the private
`renders/marker-listening/index.html` locally. Listen to ten eight-second
clips. Mark the first occurrence of anything worth checking, or choose
**Nothing** or **Unsure**. Lock the answers before revealing the predictions.
Then play each proposed range on its own. Judge the first play before
replaying it. Save `episode-98-marker-answers.json` under `testdata/` before
closing the page. Nothing uploads or saves automatically.

From the project root in the development shell, open the original
read-only CPU review, not the current editor:

```sh
just review
```

The window opens paused on **Sync**, marker 7. Six earlier suggestions
belong to the preamble. Neither the preamble nor the room tone has been
trimmed. The amber span is the candidate. The preview includes context.

| Action | Linux | macOS mapping |
| --- | --- | --- |
| Previous or next marker | Alt+Up or Alt+Down | Command+Option+Up or Down |
| Preview, pause or resume the marker | Enter | Enter |
| Play or pause normally | Ctrl+Enter | Command+Enter |
| Previous or next turn | Alt+Left or Alt+Right | Command+Option+Left or Right |
| Beginning | Alt+Home | Command+Option+Home |

Click a timecode, word or waveform to seek without playing. Drag to
select. Use the buttons beside a turn to hear a marker or cycle through
several. **Transcript** shows about 12 seconds of audio, more for a long
pause. **Vertical** puts the tracks beside the words. The review cannot
change text or audio. For the current editing workflow, see the
[editing guide](../../wiki/Edit-the-Conversation.md).

### Passages worth hearing

Times refer to the shared clock. A turn's label can precede its marker.

| Marker | Time | What to check |
| ---: | --- | --- |
| 7 | 01:04.60 | Listen through the count-in. Do the three voices meet? |
| 8 | 01:11.22 | All three tracks go quiet for 11.89 seconds. This is room tone, not a request to shorten it. |
| 9 | 01:55.66 | Martin repeats seven opening words at 02:13.20. The short preview covers only the first attempt. Use normal play to hear both. |
| 10 and 11 | 02:03.80 and 02:05.60 | Compare two voices speaking together with a hesitation on one microphone in the same turn. |
| 33 | 14:30.99 | Does Mark's contribution overlap another voice? The pilot checked his microphone alone. |
| 60 | 26:38.16 | Mark repeats ten words at 26:42.52. Compare the second opening with the highlighted first one. |
| 75 | 32:19.94 | Check the only proposed repetition that neither other transcript supports under the comparison below. |

## What the markers measure

We used the three processed FLACs and the saved Cohere 2B CPU outputs.
Only that pass supplied the cue on all three tracks. This is not a model
recommendation. All 5,709 words match the cache. None lack times.
[Independent alignment](word-alignment.md) corrected two gross phrase
errors in the other models but gave 122 of 1,565 supplied words just
20 ms each. We kept the original word times.

### One clock

Find the leader's count of one through four. On each microphone require
one matching final word within a second of the cue. Look within 250 ms
of its start for a single rise after 50 ms below -60 dBFS. Require 200 ms
at or above -60 dBFS with a peak block at or above -23 dBFS. Levels are
root mean square values in 10 ms blocks at 44.1 kHz, relative to full
scale. The [detector](../../internal/review/sound.go) uses sound to
locate the rise, not the recogniser's estimate of the word end.

| Microphone | Words | Original word start | Detected rise | Delay added |
| --- | ---: | ---: | ---: | ---: |
| Martin | 1,953 | 64.55 s | 64.59 s | 10 ms |
| Mark | 1,058 | 64.66 s | 64.60 s | 0 ms |
| Alan | 2,698 | 64.48 s | 64.52 s | 80 ms |

The three rises now coincide at 64.60 s by construction. This does not
prove that the voices sounded simultaneous. Changing the quiet threshold
by 2 dB moved individual estimates by up to 20 ms. A 5 dB change lost
the leader's cue. In a separate check, removing Mark's cue from a copy
of the cached text produced three source diagnostics and no new review.
No clock drift correction or programme boundaries were inferred. New
sessions use the [refined cue](sync-refinement.md), not this detector.

### Counts and omissions

The [shared detectors](../../internal/review/conversation.go) start one
second after sync and stop at the shortest track. The [individual
detectors](../../internal/review/speaker.go) also cover the preamble.

| Candidate | Shown | Selection rule |
| --- | ---: | --- |
| Sync | 1 | One shared range from the aligned rise through the last audible block in the next second. |
| Pause | 22 | All microphones below -50 dBFS, with audible words within 400 ms on both sides. |
| Overlap | 6 | At least two timed words per microphone, with both voices at or above -35 dBFS for at least 300 ms across a span of at least 400 ms. |
| Hesitation | 17 | A filler with at least 400 ms and two thirds of its duration at or above -30 dBFS. |
| Repetition | 32 | The first of two consecutive matching runs of one to three words. A single word also needs a comma, a positive gap and a pair lasting at least 500 ms. |
| Possible restart | 2 | At least six matching words recur within 30 seconds after a gap of at least a second. Highlight the first occurrence only. |

Of 577 quiet gaps of at least 200 ms, 439 had speech on both sides.
Their lower and upper quartiles were 270 and 590 ms. The threshold
was the larger of one second and the upper quartile plus 1.5 times
the interquartile range. Only gaps longer than 1,070 ms qualified.
Sound without words breaks a pause but cannot establish an overlap.
Short replies can therefore go unmarked.

The individual detectors require each word to have at least 50 ms and
one third of its span at or above -30 dBFS. They marked 17 of 60 filler
tokens and 32 of 71 possible immediate repeated starts in the text.
The latter comparison counts consecutive matching sequences with gaps
of 0 to 450 ms, excluding filler and acknowledgement starts. Neither
denominator counts editorial distractions.

**Agreement with other models.** On the same microphone, look for a
start within 250 ms in Nano and Parakeet. Accept any of the four filler
spellings, the same repeated sequence twice, or the same restart sequence
again within 30 seconds. Both models supported 17/17 hesitations, 27/32
repetitions and 2/2 restarts. One model supported four other repetitions.
This checks text near a time, not the right occurrence or either edge.

**Misses in the pilot.** The count-in marker covers all three source
cues. The three non-speech controls had no word starts or individual
speech markers on the checked microphone. The listener did not label
the other microphones in those clips.

- **Hesitations, 0/4.** The transcript replaced two with ordinary words.
  The other two had 380 and 270 ms above the level threshold.
- **Repeated runs, 0/3.** One pair lasted 490 ms. Another started with
  a misrecognised filler. The threefold run lost one occurrence and the
  remaining pair had no gap.
- **Restart, 0/1.** The transcript omitted the middle word. The detector
  marked a repetition instead. The six-word rule excludes short restarts
  even with perfect text.

Do not tune the rules to recover those eight cases. The pilot did not
ask whether they were conspicuous. It supplied no exact edges. The
[follow-up phrase](word-alignment.md#same-words-same-audio) occurs once
at 10.94 to 12.58 seconds relative to clip 02. The overlap crossing it
needs a separate check of the mix.

## What still needs a listener

The trial targeted 95% correct events on the right microphone and
occurrence on first audition, and 90% complete
ranges without extra speech or adjustment. **Both remain unscored.**
A wide preview that happens to contain the event does not count as a
correct occurrence or range. These targets do not establish cut safety.

The private exercise mixes eight fresh candidates with two unmarked
controls. It excludes the pilot, follow-up and count-in. The blind pass
asks what stands out. The second pass separates occurrence from range
quality. Report unsure answers and replays separately. Even eight
successes would not establish either target across the episode.

False alarms per hour and the fraction of eligible events marked also
remain unscored. Have a producer mark all distracting events in continuous,
previously unseen passages before revealing predictions. Match by type,
microphone and occurrence. Divide false alarms by the reviewed hours and
matched events by all listener-labelled eligible events. Report both by
type. Report missed events, unplaced words and unmarked passages as well
as false alarms. The original 12 clips and follow-up are diagnostic
cases, not representative samples. Report model or detector agreement
separately from human judgements. Check missed short contributions before
trying automatic edits.

## Reproduce and verify

Run this historical protocol from [revision 363f5ee](https://github.com/linuxmatters/jive-studio/tree/363f5ee) in a disposable checkout. This later revision uses the Statigo bindings with the original trial commands.

- Keep the three `testdata/LMP-98-*-LUFS-16-processed.flac` files and
  [saved CPU passes](transcription-trial.md#reproduce-the-comparison)
  in place. `just prepare-review` reads `renders/trial/cpu/full/*.cohere.json`
  and decodes recordings with Statigo. It regenerates `renders/episode-98-review/episode.json`
  and `diagnostics.csv`. Two preparations produced identical files.
  `just review` needs only the prepared JSON and recordings in
  the desktop development environment. Neither command runs inference.
- The CSV uses source milliseconds before delays. It lists 25 suspect
  word spans and 242 runs of at least 200 ms at or above -45 dBFS
  outside timed words. These are not 242 missing utterances. The review
  does not turn them into warnings or label noises as speech.
- Private helpers in `renders/episode-98-review/` are `coverage.py` for
  the pilot and `support.py` for the model comparison. From the project
  root, `python3 renders/marker-listening/generate.py` rebuilds the offline
  page. The helpers, audio, answers, reports and screenshots stay out of Git.
- On Linux, a temporary check visited all 80 markers in the 475-row
  transcript. Each seek landed on the expected sample and row. All
  previews included context on both sides. Playing each once totals
  5:09 of audio before navigation, replays or decisions. This is not
  a measured editing time.
- The player decodes each source to mono at 22,050 Hz and pads the
  beginning with its delay. A unity-gain sum would clip 243 samples.
  One gain for the whole mix preserves the balance. Streaming into the
  tracks reduced allocations for one load from 1,384 to 292 MB.
- A hidden Ebitengine run returned 132,300 stereo frames from 60.60 s.
  All six seconds matched an independent sum of the decoded sources
  after gain and sample rounding. The player stopped at the preview end
  on the next position update. This checks routing, not listening quality.
- We checked both layouts, marker navigation, text and waveform selection,
  cut, paste, delete, undo and redo attempts, and the synthetic example.
  The review kept the original words and mix. The tagged count-in test
  passed for all three recognisers. We did not test macOS or Windows.
