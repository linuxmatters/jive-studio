# Order the programme

Use **Order** to attach intros, bumpers, calls to action and outros to the programme markers. You can name chapters without assigning any music.

Start by marking the programme in [Edit](https://github.com/linuxmatters/jive-studio/wiki/Edit-the-Conversation#mark-the-programme). Set sync on all recordings first. Choose an optional [podcast profile](https://github.com/linuxmatters/jive-studio/wiki/Show-and-Podcast-Profiles) in Show to make reusable clips available in Order.

## Assign clips

The **Programme** list shows these rows in listening order:

- **Segment 1** holds the intro and the first chapter title.
- Each later marker follows, such as **Segment 2** or **CTA 1**. CTA is short for call to action.
- **End** holds the outro.

The shared bumper has no row. Open it from the clip lane menu, as described below. Select a row and open the clip lane menu above its waveform.

- Choose an available profile clip for the intro (Segment 1), a segment bumper or the outro (End). Each call to action needs its own audio file, for example an advert.
- Choose **Choose audio file…** or **Replace with audio file…** to assign a FLAC or WAV file. You can also drop a sound file onto the panel. The project keeps its own copy.
- Choose **Reuse music from project…** to copy the intro, shared bumper and outro assignments from a previous `.jive` project. This does not copy calls to action, segment markers or individual segment overrides.
- Choose **Detach clip** to keep the marker but remove its assigned audio.

To return a segment to its shared bumper, choose **Use default** when available. Choose **Edit shared bumper** to change the clip for all segments that inherit it. On the shared bumper row, **Detach from all shared segments** removes the clip for every segment that inherits it. Replacing the clip on one segment creates an override. Detaching the clip opts the segment out of shared music until you choose Use default again. Studio does not alternate bumpers automatically.

Studio sets the level of each intro, bumper and outro automatically, so that music sits about 1 dB below the speech, measured over the loudest three seconds of the clip. It turns loud clips down and never turns quiet clips up. Preview and export use the same level. Calls to action play at their original level.

## Understand a transition

The **In mix** column shows the chapter or call to action time in the programme, not its time in the recording. Earlier cuts, added music and calls to action affect this time. Choose **Show in Edit** to find the corresponding point in the transcript.

The transition panel shows two separate timing decisions: when the clip starts after the outgoing speech, and when the incoming speech starts within the clip.

### Set the gap before a bumper

For new segments with a bumper, or when you assign a segment its first bumper, Studio closes the gap. The clip starts 150 ms after the last word, or later while that word is still sounding. The transcript keeps every word. When a call to action shares the marker position, it plays in full before the bumper. Studio protects earlier music tails.

If the closed gap contained loud sound, such as a laugh or a reply that is missing from the transcript, **Before the bumper** reports "Removed sound from" the presenter, with the time. The closed gap has removed that sound. To hear it, choose **Gap with sounds** in the gap menu and play the transition. The menu offers these treatments:

| Gap | Result |
| --- | --- |
| **Closed gap** | Keeps 150 ms after the last word, or longer while that word is still sounding, and removes the rest of the gap |
| **Gap with sounds** | Removes only the quiet parts and keeps every sound, including breaths and clicks |
| **Original gap** | Removes nothing |

Existing segments keep their saved gap. Choose **Closed gap** to close it. Replacing a bumper keeps your gap choice.

### Set the voice entry point

The clip and speech waveforms share a time scale, with zero at clip start. Drag the **Voice entry point** in the clip waveform to overlap incoming speech with the tail of an intro or bumper. The entry offset and remaining overlap appear below the waveforms. The full clip still plays.

For example, a fictional programme has a six-second bumper at a segment boundary. The next presenter starts four seconds into the bumper. The last two seconds of the music overlap the opening words. If the bumper begins at 12:00 in the mix, the chapter starts at 12:00 and the voice enters at 12:04. A call to action at the same marker position plays in full before the bumper, moving the bumper and chapter later by its duration. Moving the voice entry point does not change the outgoing gap.

| Voice entry state | Action | Result |
| --- | --- | --- |
| Overlap | **Start voice at clip end** | Move the incoming speech to the end of the clip |
| Automatic clip end | **Confirm clip end** | Keep the timing and remove the Export warning |
| Confirmed clip end | Drag the voice entry point earlier | Overlap speech with the music |

New clips without an explicit entry use the clip end automatically. The resulting warning does not block preview or export. Call to action and outro clips have no entry point. A call to action plays in full before the next bumper or speech. An outro plays in full after the closing speech, which appears alongside the clip in the panel.

### Listen to the join

Choose **Play transition** to hear the outgoing speech, the full call to action if present, the full bumper and the incoming words. Studio plays 4 to 8 seconds of the programme on each side, and longer clips get more. Use **Pause** and **Resume** during playback, or the restart control to listen from the beginning of the transition. Check for retained sounds before the bumper and whether music obscures the next words.

Outside the Chapter title field, press <kbd>Space</kbd> or <kbd>Enter</kbd> to play or pause the transition. Undo and redo use the [same shortcuts as Edit](https://github.com/linuxmatters/jive-studio/wiki/Edit-the-Conversation#cut-or-mute-audio) there too. Press <kbd>Esc</kbd> to return to Edit when no menu is open.

## Move or remove a marker

Select a segment or call to action row and choose **Show in Edit** to locate its marker. To move it:

1. Click the new destination in Edit, within Start and End.
2. Return to Order and open **Marker** for that segment or call to action.
3. Choose **Move to** followed by the new source time.

Moving a marker retains its clip assignment and timing choices. The list updates its programme order. Choose **Remove marker** to remove the marker and its clip without cutting speech. To keep the marker and remove only the clip, use Detach clip instead.

## Name chapters

Select Segment 1 and each later segment in turn, then enter a **Chapter title**. For the widest player support, name the first chapter as well as the later ones. Calls to action do not start chapters. Studio calculates chapter times from the finished programme, including the effects of music, calls to action and removed time. See [Formats and chapters](https://github.com/linuxmatters/jive-studio/wiki/Formats-and-Chapters) for where each format stores chapter information.

Choose **Save** or press <kbd>Ctrl</kbd>+<kbd>S</kbd> (<kbd>Command</kbd>+<kbd>S</kbd> on macOS) to save the project. When the transitions sound right and the chapters are named, [preview and export the programme](https://github.com/linuxmatters/jive-studio/wiki/Preview-and-Export).
