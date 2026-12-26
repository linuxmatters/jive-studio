# Edit the conversation

Open **Edit** to listen, correct the transcript and remove unwanted audio. Studio never changes the original recordings. The project holds a copy of the audio and your editing decisions.

## Align the recordings

Skip this section for a solo recording, which has nothing to align.

Studio sets the sync cues for you when it hears a spoken count-in, "one, two, three, four", in the language of the project. One presenter must say all four numbers, and the others say "four" at the same time. Studio then finds that moment in every recording. If Studio finds no count-in, two presenters say it or a recording is very quiet, **Sync needed** lists the presenters without a cue. Set those cues by hand with the steps below.

Set a common sync cue before cutting, muting or placing programme markers. **Sync needed** lists the presenters whose recordings still need a cue.

1. Find the count-in, or another spoken cue that you can hear in every recording.
2. Right-click the corresponding word in each recording and choose **Set sync for** that presenter. Studio finds the moment that the voice gets loud near the start of the word. If the word has no clear start, Studio uses the transcript time and asks you to check the handle.
3. Listen to the aligned recordings. To refine a cue, drag its blue handle on that recording's waveform. Right-click the handle to choose **Clear sync for** that presenter.

The handles always line up once every recording has a cue. To check the alignment, compare where the voices get loud, not the handles.

Your first cut, mute, segment, Start or End locks sync, because moving it would put every edit on other words. The handles turn grey and the sync commands disappear. If you find a misalignment later, right-click a handle and choose **Unlock sync**. Choose **Lock sync** there when you finish, or let your next cut, mute, segment, Start or End lock it. Undo reverses a sync change.

Click a presenter name beside the waveforms to locate their cue. Jumping to the Sync marker also reveals a folded count-in. A recording with no timed words cannot receive its first cue. If Studio reports this, check the source recording and its preparation. See [Getting started](https://github.com/linuxmatters/jive-studio/wiki/Getting-Started).

## Listen and navigate

The transcript timecodes identify positions in the source recordings. Click a timecode to seek. During playback, the elapsed display shows programme time and total duration within the programme, and source time outside it. Hover over the display for exact times.

- Use the marker arrows, beside the yellow flag, to jump between suggestions and edits. Choose **Play**, the icon at the right of a suggestion, to listen before deciding whether to act. Its tooltip names the suggestion.
- Use the segment arrows, beside the green bookmark, to jump to programme segments. They include Segment 1 and segments without clips, skip call to action markers and pause at the destination. The segment counter shows your position and the total number of segments.
- During playback, the spoken line stays near the middle of the transcript where space permits. Scroll to read elsewhere. Following resumes when the spoken line returns to the centre or you resume playback.

Use these shortcuts on Linux or macOS. A shortcut with a letter follows the letter on your keyboard, so <kbd>Ctrl</kbd>+<kbd>Z</kbd> is Undo on a German keyboard too. The arrow buttons in the toolbar also navigate between audible turns and markers.

| Action | Linux | macOS |
| --- | --- | --- |
| Play or pause | <kbd>Space</kbd> | <kbd>Space</kbd> |
| Beginning | <kbd>Alt</kbd>+<kbd>Home</kbd> | <kbd>Command</kbd>+<kbd>Option</kbd>+<kbd>Home</kbd> |
| Previous audible turn | <kbd>Alt</kbd>+<kbd>Left</kbd> | <kbd>Command</kbd>+<kbd>Option</kbd>+<kbd>Left</kbd> |
| Next audible turn | <kbd>Alt</kbd>+<kbd>Right</kbd> | <kbd>Command</kbd>+<kbd>Option</kbd>+<kbd>Right</kbd> |
| Previous marker | <kbd>Alt</kbd>+<kbd>Up</kbd> | <kbd>Command</kbd>+<kbd>Option</kbd>+<kbd>Up</kbd> |
| Next marker | <kbd>Alt</kbd>+<kbd>Down</kbd> | <kbd>Command</kbd>+<kbd>Option</kbd>+<kbd>Down</kbd> |
| Preview current marker | <kbd>Enter</kbd> | <kbd>Enter</kbd> |
| Preview second attempt of a restart marker | <kbd>Shift</kbd>+<kbd>Enter</kbd> | <kbd>Shift</kbd>+<kbd>Enter</kbd> |
| Previous transcript page | <kbd>Page Up</kbd> | <kbd>Page Up</kbd> |
| Next transcript page | <kbd>Page Down</kbd> | <kbd>Page Down</kbd> |
| Open Help | <kbd>F1</kbd> | <kbd>F1</kbd> |
| Open Export | <kbd>Ctrl</kbd>+<kbd>E</kbd> | <kbd>Command</kbd>+<kbd>E</kbd> |
| Larger text | <kbd>Ctrl</kbd>+<kbd>+</kbd> | <kbd>Command</kbd>+<kbd>+</kbd> |
| Smaller text | <kbd>Ctrl</kbd>+<kbd>-</kbd> | <kbd>Command</kbd>+<kbd>-</kbd> |
| Normal text | <kbd>Ctrl</kbd>+<kbd>0</kbd> | <kbd>Command</kbd>+<kbd>0</kbd> |

The text has three larger sizes above normal. The size applies to the transcript, the menus in Edit and Order, the episode summary, Show Notes, the video title and description, and the templates in a podcast profile. Studio remembers the size on this computer for every project.

If you have selected something, <kbd>Space</kbd> plays the selection. While you type over a word or use a text field, it is an ordinary space.

Page navigation moves one visible transcript page with the caret and playhead together.

## Correct the transcript

Correcting a transcription mistake changes the wording, not the audio. Studio retains the original words and their timings. A correction to a phrase does not calculate new timings for each replacement word.

- To correct a single timed word, edit its text directly.
- To correct a phrase or a repeated name, select the words within one turn, right-click and choose **Correct text**. If a name crosses two turns, correct each part separately.

Enter the replacement and review the matching passages in the episode. Choose **Replace** (or press <kbd>Enter</kbd>) for the selected match, or **Replace all** for every match. Press <kbd>Esc</kbd> or choose **Cancel** to leave the wording unchanged. Undo a batch in one step. Correction is available only when you right-click selected words.

A red background with a strikethrough marks cut words. A yellow background with italics marks muted words. A green background marks corrections. Hover over a correction to see the original wording. Restoring the original wording removes the green highlight. You can copy transcript text, but cannot paste new speech into it. Copied text and exported captions contain no highlighting.

> [!NOTE]
> Use the Correct text dialogue when shortening a phrase. Cutting selected words in the main transcript removes audio, subject to the overlap check. Deleting characters within the correction field changes text only.

## Cut or mute audio

Select words in the transcript, including across turns, or drag across the horizontal waveforms to select a time interval on all tracks. Drag beyond either edge of the waveform view to extend the selection without moving its start. The waveform lets you select a sound without timed words, such as a cough.

| Edit | Effect | When to use it |
| --- | --- | --- |
| **Cut audio** | Removes the selected time from every recording | A false start or interruption that nobody needs to hear |
| **Mute** | Silences one presenter in the selected time and keeps the timing | A cough while another presenter speaks |

You can also right-click the selected words and choose **Cut "words"** or **Mute** with the presenter's name, such as **Mute Mark**. Right-click a word outside the selection to cut or mute only that word. The pointer becomes a hand over selected, cut, muted, corrected and suggested words. If the cut would remove another presenter, the item reads **Cut all voices, including speech from** that presenter, and it confirms the cut.

When you cut words that have a pause on each side, Studio also removes the shorter pause, so one natural pause stays instead of two. It never removes another word or voice to do this. A cut that you select on the waveform removes exactly what you selected.

For a mute, select words from one presenter or start a waveform selection on that presenter's recording.

If a transcript cut would remove other timed speech outside your text selection, Studio names the affected voices. Listen before choosing **Cut all voices**. A quiet reply that is missing from the transcript can escape this warning.

**A waveform selection already includes every recording.** Check all the tracks before cutting. Studio does not ask for the same overlap confirmation or turn a cut into a mute.

| Action | Linux | macOS |
| --- | --- | --- |
| Cut selection | <kbd>Ctrl</kbd>+<kbd>K</kbd> or <kbd>Delete</kbd> | <kbd>Command</kbd>+<kbd>K</kbd> or <kbd>Delete</kbd> |
| Mute the selected presenter | <kbd>Ctrl</kbd>+<kbd>L</kbd> | <kbd>Command</kbd>+<kbd>L</kbd> |
| Undo | <kbd>Ctrl</kbd>+<kbd>Z</kbd> | <kbd>Command</kbd>+<kbd>Z</kbd> |
| Redo | <kbd>Ctrl</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> or <kbd>Ctrl</kbd>+<kbd>Y</kbd> | <kbd>Command</kbd>+<kbd>Shift</kbd>+<kbd>Z</kbd> or <kbd>Command</kbd>+<kbd>Y</kbd> |

The cut shortcut stops at an overlap warning. Use the **Cut all voices** button or the matching right-click item to confirm.

A suggestion is not a requirement to edit. Leave deliberate pauses, laughter and ordinary breaths where they help the conversation. Each suggestion has a play icon to hear it in context. Its other button depends on what Studio found:

| Suggestion | What Studio finds | Button |
| --- | --- | --- |
| Hesitation | A filler such as "um" | **Cut** |
| Repetition | The same words said twice | **Cut** removes the first |
| Restart | A sentence that the presenter starts again | **Cut first** or **Cut second** |
| Overlap | Two presenters speaking at once | **Mute** with the presenter's name |
| Pause | A long gap between words | **Shorten** |
| Sound | 400 ms or more of sound with no word | None. Only **Preview** |

To dismiss a suggestion, right-click its words, its pause line or its buttons and choose, for example, **Ignore this repetition**. Its marker disappears, the marker arrows skip it and Magic Edit leaves it alone, even after you reopen the project. Ignoring a restart dismisses both attempts. To bring a suggestion back, undo, or right-click the same words or pause line and choose **Show this repetition again**.

Choose **Restore** beside an applied edit to reverse that edit. Its tooltip gives the words or the time that it brings back. During playback, applying or restoring a marker edit replays the affected turn and then continues through the episode. When paused, the edit leaves playback paused. You can also right-click a cut or muted word and choose **Restore** to reverse the edit that covers it. When a turn has several markers, click a marked word while paused to point the buttons at its edit. Choose **Play** beside the edit to hear the edited turn once. For a removed turn or shortened pause, Play covers the speech on either side.

### Edit the suggestions automatically

Choose **Magic Edit**, the wand after **Cut audio**, to edit the suggestions in one step. It works once every recording has sync. Magic Edit:

- cuts each Hesitation, and the first of the two phrases in each Repetition
- shortens each Pause that offers **Shorten**

Then listen through and choose **Restore** beside any edit that spoils the cadence. Undo reverses the whole step.

Magic Edit leaves overlaps, restarts and sounds for you to decide. It also skips a suggestion when:

- the cut would remove another presenter's words
- the suggestion is outside Start and End, so set Start and End first
- it overlaps a cut that you made, or a mute of the same presenter
- you restored it, corrected its words or ignored it

You can choose Magic Edit again later. It can apply a suggestion that you never acted on. To keep one, right-click it and choose its **Ignore this** item, such as **Ignore this repetition**.

### Check a sound without words

A line such as **Mark   Sound   1.31 s** shows where a presenter made a sound that has no words in the transcript. It can be a laugh, a cough or speech that the transcript misses. Choose **Preview** to hear it in context.

Studio suggests no edit for a sound, and Magic Edit leaves it alone. To silence a cough, click the line to select the sound in that presenter's recording, then choose **Mute**. To dismiss the marker, right-click its button and choose **Ignore this sound**.

### Shorten a pause

Choose **Play** beside a Pause suggestion to hear the gap in context. Once the recordings are aligned, Pause suggestions offer **Shorten**. This removes the middle of the gap across all recordings and leaves at least 400 ms between the words.

Studio keeps a gap close to the usual pause for that speaker, or for a change of speaker. It withholds the action when the gap conflicts with a timed word, programme boundaries, music or an existing edit. The Shorten tooltip says when the gap contains faint sound, such as a breath or a quiet word. Play the gap before you shorten it.

Studio shortens a pause only when you choose Shorten or Magic Edit. Check that a quiet reply or other sound worth keeping has not been lost. Listen to the original and the result, since missing transcript words can hide speech from the checks.

## Mark the programme

Once all recordings have sync cues, right-click a turn timecode to place a marker:

- **Set Start** marks the opening of the programme and Segment 1. It can exclude the count-in without changing sync.
- **New segment** marks the start of the next segment, with or without a music clip.
- **Call to action** inserts a place for a recording that asks the listener to do something, without starting a new segment. Use it for an advert, how to contact the show or how to enter a competition. Its label is **CTA** and a number.
- **Set End** marks the end of the programme.

When Start or End is unset, the respective recording edge bounds the programme. Right-click the Segment 1 or End divider label to choose **Clear Start** or **Clear End**. Segments and calls to action have separate numbering in programme order. You can add markers out of sequence.

## Expand a folded passage

On opening a project, Studio collapses eligible preambles, cuts across all recordings and excluded endings. Click the triangle beside a folded passage to reveal the text. Click again to collapse it. The fold explains why the passage is absent and its duration.

Expanding the text does not bring back suggestions for excluded speech. Studio skips suggestions that cross Start, End or a shared cut. Both attempts of a restart must remain audible. You can still jump to Sync to check the alignment.

If a shared cut covers smaller edits, use **Play** or **Restore** on the outer cut. While the cut is folded, both buttons are on the fold line. Restoring it reveals the smaller edits without undoing them. Moving or clearing Start or End also brings back markers for speech you include again.

Folding changes the view only. Switching workspaces preserves your choices. Reopening the project collapses eligible passages again.

## Save your work

Choose **Save** or press <kbd>Ctrl</kbd>+<kbd>S</kbd> (<kbd>Command</kbd>+<kbd>S</kbd> on macOS). Before the first save, Studio stores edits in a local preparation cache. The first save creates a `.jive` file beside the first recording, named after the episode prefix or folder name. Further editing decisions save automatically. Reopen the project rather than importing the recordings again.

See [Project handover](https://github.com/linuxmatters/jive-studio/wiki/Project-Handover) to move the saved edit between computers. When the conversation is ready, use [Order](https://github.com/linuxmatters/jive-studio/wiki/Order-the-Programme) to assign clips and name chapters.
