# Editing one exchange in Guigui

Run `just prototype` from the development shell. The
[experiment](../../experiments/guigui/) generates three synthetic voices
locally with eSpeak NG. The one-minute conversation opens as a simulated
first cut. The example supplies word times and the initial edits.
Edits stay in memory. Reopen the window to reset the example.

## What to try

Times refer to the first cut. Restore each edit before trying the next.

1. Click in the middle of Bea's "mint tin" line. Click its timecode.
   The playhead returns to 00:06.3 and the caret moves before "The".
   Click Kit's timecode. The caret moves before "How" without playing.
2. Use Next and Previous to move between the coloured timecodes. Check
   the centre of the transcript and both ends. Hover over each waveform
   layout. The faint line should move independently of the solid playhead.
3. Play **Hesitation** on Bea's "Well, erm" line. Pause and resume it.
   The preview stops after "mints". Cut the hesitation, play the marker
   again to hear the join and restore the hesitation.
4. At 00:17.6, drag across the silence on any waveform. The selection
   covers all tracks. Click **Pause** to select the whole gap. Use the
   small play button beside **Shorten** to compare the join before and
   after shortening. **Restore** reverses that edit alone.
5. At 00:31.9, listen to Kit's "Oh, nice!" over Bea. Leave the suggestion
   alone to keep both voices.
6. At 00:43.8, select Tom's "Hang on, your dog?" in the text. Check which
   words Bea and Kit would lose. Try **Mute Tom**, then **Restore**.
   Compare with **Cut all voices**. Only the cut changes the duration.
7. Double-click "Pie" in the first line and type "Pi". Copy works, but
   paste and inserting new lines do not. Delete and Backspace change
   only the transcript. Try selecting across two speakers, then undo.
8. Switch between **Transcript** and **Vertical** with a selection.
   Clicking the text or waveform moves the playhead without playing.
   Play auditions the selection, or starts at the playhead if none exists.
   If a turn has several edits, click the number to cycle through them.

| Action | Linux | macOS |
| --- | --- | --- |
| Play or pause | Ctrl+Enter | Command+Enter |
| Episode start | Alt+Home | Command+Option+Home |
| Current or previous audible turn | Alt+Left | Command+Option+Left |
| Next audible turn | Alt+Right | Command+Option+Right |
| Cut audio unless guarded | Ctrl+Shift+X | Command+Shift+X |
| Undo | Ctrl+Z | Command+Z |
| Redo | Ctrl+Shift+Z | Command+Shift+Z |

## First review

Martin found that a click started playback when he wanted to place a caret.
Selection stopped at the end of a turn. Correcting a word required a separate
action and text field. Undo felt isolated beside the view selector.

The first prototype's Transcript and Timeline views differed only in when
the horizontal waveforms appeared. The second prototype combines them.
Both remaining layouts always show their waveforms. There is no visibility
setting.

## Second experiment

A single editable Guigui text widget handles selection, typing and wrapping.
Studio places timestamps, presenter names and editorial markers alongside
the text. The toolbar uses [Font Awesome Free glyphs](../../experiments/guigui/icons/README.md).
The source recordings remain intact. Each applied marker refers to a time
range on the original recording. Restoring one rebuilds the mix from the
others, without undoing intervening corrections.

The horizontal tracks use a fixed time scale. Vertical tracks stretch the
interval until the next turn to fit each row. They show who speaks together,
but equal distances do not imply equal durations.

### Limits

- Speaker breaks stay in place when deleting across turns. Replacement
  text inherits existing timings. The experiment does not infer new word
  boundaries or generate speech.
- The mix fits in memory and the experiment rebuilds it after an audio edit.
  This does not test full episodes or the sound of cuts on real microphones.
- Linux checks used a virtual display and audio sink. They covered typing,
  multi-line selection, scrolling, playback, cut, mute, restore, undo
  and redo. macOS and Windows remain untested. The Ebitengine test driver
  needs `ScrollBy` for Guigui's `ScrollDelta` input.

## Second review

Martin found the text editing natural and the toolbar clearer. He tried
to select a pause across all three tracks in the waveform. Playback began
instead. The example contains about 2.6 seconds of silence from 00:17.6
to 00:20.2 in the first cut, between Kit's question about changing
stations and Bea's reply. Use this gap to test [selection without
speech](../DESIGN.md#third-experiment-select-a-pause).

## Third experiment

Dragging keeps the exact audio range even when it starts inside a word.
If simultaneous words are not adjacent in the document, Studio highlights
them separately. This avoids selecting unrelated text between the words.
Select one speaker's text to mute that voice. A waveform drag selects time
across all tracks.

Amber underlines mark words that other voices overlap. Selecting one
voice shades the additional words a cut would remove. The audio cut
shortcut cannot remove those words. Use **Cut all voices** explicitly.
Studio recalculates the overlaps after each audio edit.

The pause experiment measures positive gaps between turns across all
three tracks. It leaves the upper quartile plus 1.5 times the interquartile
range. The first attempt flagged a normal half-second gap. Studio now
suggests shortening only if the gap exceeds twice the duration it would
leave and all three tracks contain zero samples throughout the gap.
It removes the middle, leaving about 0.37 seconds in this example.

This tests the interaction, not pause detection on real recordings.
Room tone is not digital silence. The prototype does not recognise music,
laughter, intentional pauses or gaps within turns. It does not check
whether a typed correction matches the recording.

## Third review

Martin found the overlapping speech clear. On the longer transcript,
Previous and Next made it hard to tell which turn was current. He
expected the timecodes to navigate, a faint playhead on hover rather
than a crosshair, and no need to accept unchanged audio. The
[fourth experiment](../DESIGN.md#fourth-experiment-finding-the-current-turn)
tests orientation without changing the overlap display.

## Fourth experiment

Guigui's text hotspots work on the non-editable timecodes. The active
timecode has a tinted background and a solid edge in the speaker's colour.
Clicking a muted turn targets that row, even if someone else is speaking.
Playback and transport navigation follow audible contributions instead.

Previous and Next centre the destination using the height of the wrapped
turn. The scroll stops at the document edges. Playback only scrolls when
needed to keep the current turn visible. Moving the pointer over a waveform
redraws the hover line without seeking or changing the selection.

## Fourth review

Martin could locate the current turn from the timecode and waveform,
but clicking another turn's timecode did not show the caret at its start.
The earlier navigation check verified the text offset, not continuous
caret visibility.

In Audacity, Martin winds back after an edit to hear the join. The fourth
prototype played the edited mix from one second before the marked range
to one second after it. For speech, the marker label triggered this
preview. Only the pause marker had a visible play button.

## Fifth experiment

The [fifth experiment](../DESIGN.md#fifth-experiment-follow-the-playhead-and-listen-back)
uses Guigui's text layout to draw a steady caret at the insertion point.
The widget alone did not always show the caret at the left edge or after
a preview stopped. Check visibility as well as position. After clicking
Kit's timecode, Shift+Right should select the "H" in "How".

Each marker now shows a play or pause icon. For context on each side,
look for a turn or punctuation boundary between half a second and three
seconds away. Otherwise use a word boundary between one and three seconds
away. Avoid boundaries where another voice is speaking. If neither search
finds a boundary, use one second, limited by the recording.

With "erm" cut, the preview runs from 9.440 to 12.039 seconds in the
edited mix. It starts at "Well" and ends before "For science". The
synthetic example checks the controls and timing, not whether these
boundaries sound natural in real speech.
