# Editing one exchange in Guigui

See [Edit the conversation](../../wiki/Edit-the-Conversation.md) for the
current editor and [development and testing](../../wiki/Development.md)
for setup. This study records the reviewed interactions, earlier
proposals and engineering comparisons, not a producer manual.

## Reference for editor changes

[Revision df818f1](https://github.com/linuxmatters/jive-studio/tree/df818f149b6934f548adad699fca5cb3d94b7d89)
is the first committed prototype, after five rounds of experiments.
It records the interactions we reviewed, not a specification for every
later feature. The notes below explain which earlier ideas it replaced.
The [brief](../BRIEF.md#desktop-experience) records the intended experience.

Use the earlier revision as a source reference. Its launch recipe
predates [decision 004](../decisions/004-use-statigo-for-all-media.md).
The demo and read-only trial were retired when the editor moved to
`internal/desktop`. Use [the development launcher](../../wiki/Development.md#run-the-desktop)
for a prepared project. To run the retired demo, use the revision in
[synthetic conversation](#synthetic-conversation).

### Comparing an interaction

Check the same task in the reference and a prepared project. For a change
to Studio, repeat it before and after on the same material. Match the
window size, playhead, selection, sync and applied edits. Check horizontal
waveforms at 1150 × 760 and 940 × 560. Use a copy of the project because
Studio saves changes. Record what the producer could find, predict and
undo. A screenshot cannot show whether a click changed the selection.

## Workspace review after 0ded105

22 December 2026. Martin endorsed the assessment and proposals below.
They refine the [four workspaces](../BRIEF.md#desktop-experience), not
the transcript editor. The screenshots show Linux at `0ded105` after
WW-1089. The proposed layouts are illustrations, not working controls,
listening results or acceptance of an implementation.

### What moved or proved hard to find

We opened a disposable copy of episode 98 with `just run` at 940 × 560,
1150 × 760 and 1640 × 940. The [toolbar](https://github.com/linuxmatters/jive-studio/blob/0ded105f2dcb2416e91315580d18a8c14d825608/experiments/guigui/workspaces.go)
had Save in all four workspaces. In Edit it followed Cut. Elsewhere it
sat at the far right. The project label was not the publication title.
Hovering over blank toolbar space repeated the label because its tooltip
occupied the entire remaining rectangle. Removing the label frees about
70 pixels in the smallest Edit view. Keep the project identifiable in
the window title and Show.

Show repeated the podcast name and mixed profile configuration with
episode fields and publication outputs. Creating a disposable profile
revealed Edit and Export but no Delete. Artwork accepted colour codes
without a picker. Music had two fixed bumper slots and a seconds field.
The [profile design](../DESIGN.md#proposed-show-profile) separates
reusable defaults, local settings and saved episode decisions.

In Order the two waveforms shared just 183 pixels of height at 940 × 560.
Instructions, duplicate labels and controls above and below the tracks
competed for the remaining space. At wide sizes the controls moved
further apart. In Export, channel selection dominated the heading.
The destination and export action were separated from file selection.
The wide cover view left much of the space unused despite omitting
chapter times and format differences.

### Layout and visual conventions

Keep workspace selectors on the left, then the document icon and Save.
Keep their position fixed while changing workspaces and selections.
Give the centre to playback and navigation in Edit and Order, and to
view selection in Export. Do not collect every action in the toolbar.
Keep decisions beside the item they change.

- Use blue for selection and teal for the main action. Use amber for
  review, with a stronger treatment and direct repair for blockers.
  Never rely on colour alone to describe a warning, state or action.
- Keep clips pink and speech blue on the same horizontal scale.
  Align field labels, values, rows and control edges. Use consistent
  spacing within groups and a larger gap or divider between tasks.
- Pair familiar actions with recognisable glyphs. Use words to explain
  editorial consequences. Prefer an empty-state hint to permanent
  instructions. Keep keyboard focus visible and shortcut hints local.
- At narrow widths, preserve labels, waveform space and reachable
  actions. At wide widths, give the content more space without pushing
  related controls to opposite edges. Keep the editor's selection,
  correction, suggestions and playback marks distinct.

### Comparison material

The private local gallery is `renders/review-0ded105/review.html` on the
review machine. Open it directly. Click the image or press Space to switch
between desktop and proposal. Use Left and Right to change view and
select the window size or actual pixels. It covers Order, Cover & tags,
Show, Episode, profile Clips, Show Notes, Video Description and audio
preview. All 48 view, size and state combinations loaded. The layout
studies use illustrative waveforms, example paths and text excerpts.
They are not evidence about the audio or substitutes for the templates.

The gallery, layout source and supporting screenshots stay in ignored
local storage. They do not travel with Git. If unavailable, use the
descriptions above and capture a fresh baseline from `0ded105`. Copy
`testdata/LMP-98-2.jive` and the three processed FLACs together, preserving
filenames and timestamps. Use isolated settings and separate temporary
output folders. Never save over the source material or supplied exports.

### Order of changes and checks

Change one interaction at a time. Repeat the same task before and after
at all three sizes. Inspect the actual desktop, not just these studies.
Record engineering results separately from Martin's review. Continue
independent work while a dependent interaction awaits review.

1. Stabilise Save and the toolbar first. Try a long project name, hover
   over blank space, select an overlap, mute, undo, redo, save and reopen.
   Check focus, shortcuts, counts, playhead, scroll position and folds.
2. Separate Show and Export before moving output controls. Check a
   fresh import, an unbranded project and an old profile. Switch views
   with unsaved text and during export. Verify repair destinations.
3. Simplify Order before reusing the cue interaction in profiles.
   Follow the [transition checks](episode-mix.md#explaining-a-transition-in-order).
4. Check profile colour entry and picking, adding and changing bumpers,
   cue precision, deletion, import and offline reopening. Confirm that
   old projects still resolve their exact clip revisions.
5. Group Export controls and inspect metadata before connecting the
   text views to actual files. Try missing assets, several simultaneous
   blockers, stale notices, warning-only export and a changed destination.
6. Check the [publication outputs](delivery.md#inspecting-outputs-after-0ded105)
   against the templates, clipboard, saved files and measured media.
7. Verify full playback separately from layout. Use timed captures,
   seeking and decoded comparisons. Check the packaged desktop as
   well as `just run`. Report Linux, Apple silicon and producer review
   separately.

### Linux workspace checks after 0ded105

22 December 2026. The application sources on local main at `cd1ce8b`
matched `0ded105`. We took a fresh X11 baseline before changing them.
We compared all eight views in the gallery with the native desktop
at 940 × 560, 1150 × 760 and 1640 × 940. The comparisons used separate
copies of the same project and recordings, preserving relative paths and
timestamps. We also ran the opening screen and prepared project with
`just run`. Screenshots, recordings and rendered files remain private.

- **Toolbar and Edit.** Save had identical pixels across nine states
  at each size. The window title retained the full long filename.
  Show shortened it to fit. Blank toolbar space had no tooltip.
  Pointer Save after muting an overlap and Ctrl+S after correcting text
  produced identical project bytes across builds and sizes. Reopening,
  Undo, Redo, focus, folds, counts and segment jumps retained their
  behaviour. Jumping stopped playback.
- **Tracking.** After ten seconds the spoken line was 50.3%, 42.4%
  and 32.0% down the three viewports, matching the baseline. Manual
  scrolling held for four seconds. Resume followed the spoken line
  again. Text and waveform selections survived playback.
- **Show and Episode.** Switching to Show and back restored an unsaved
  episode title and its caret at each size. Both calendars fitted the
  small window. A fresh two-recording import used the local Nano model
  and the embedded recording date. Two sync repairs enabled export.
  A clean configuration reopened the unbranded handover without the
  model or transcription helper. Neither recording changed.
- **Order.** At minimum size the two waveforms now share 238 pixels
  instead of 183. The gap control stays above the common ruler.
  The incoming cue and overlap stay below the lanes. See the
  [timing and audio checks](episode-mix.md#linux-transition-checks-after-0ded105).
- **Profiles.** Both colour pickers updated the hexadecimal fields and
  the preview against the chosen background. Clip playback produced
  non-silent audio. Dragging, precise frame entry, pause and restart
  worked. Removing the middle bumper retained `bumper-3`. Bundles with
  zero, one and four bumpers round-tripped. An older bundle retained its
  revision. Import preserved a cue at frame 90,179. Cancelling deletion
  retained the choice. After confirmation, reopening the saved episode
  still resolved the deleted profile's revision and clips.
- **Export.** Compact navigation dropped the icons, not the labels.
  The text views used the available width without the file sidebar.
  A long destination scrolled within its field. The file list and repair
  notices scrolled without moving the export action. See the
  [package, publication and playback checks](delivery.md#linux-output-checks-after-0ded105).

The native widgets retain Guigui's focus outlines, button colours and
list selection. The clip editor shows a frame field as well as the
waveform. These are engineering results on Linux x86-64. Apple silicon
and Martin's acceptance of the interactions and sound remain unverified.

## Earlier production reviews

### Production edit after f208b6a

22 December 2026. Martin edited and exported a complete Linux Matters
episode. He found transcript editing and correction effective. He lost
the view ahead as playback reached the bottom of the page and could not
see which words he had corrected. The [production review](https://linear.app/wimpress/document/production-review-after-f208b6a-editing-and-delivering-an-episode-ad85fe60ae78)
and [WW-1089](https://linear.app/wimpress/issue/WW-1089) recorded these
requests before implementation. The Linux results follow the list.

- During playback, follow the spoken line rather than centring an entire
  long turn. At `f208b6a` `revealCaret` only ensured visibility. Try keeping
  the line between 40% and 60% of the viewport. Move by line, not word.
  Check wrapped speech, closed cuts, manual scrolling, selections, pause
  and resume with timed captures. Do not move the view while correcting.
- Compare wording with the original transcript. Try a fine underline or
  tint that distinguishes corrections from selection, current speech,
  suggestions and cuts. Check insertions, restoration, undo, redo, folds
  and reopen. Never put the visual mark in captions or copied text.
- Add previous and next segment with position and total near marker
  navigation. Include the opening segment, ignore adverts and follow
  programme order. Centre the destination and move the waveform without
  starting playback. Check both ends after cuts and reordered markers.
- Keep Show as the workspace name. Pair **Podcast profiles** with a
  microphone and **Transcription models** with a waveform on opening and
  in Show. Check that the longer labels fit and closing restores focus.
- Move Save from the far right to beside Mute and Cut audio in Edit.
  Try a document with a downward arrow, not a floppy disk. Retain a
  recognisable name, shortcut hint, keyboard saving and access elsewhere.
  Check title space with both navigators at small, normal and wide sizes.

### Linux production checks after f208b6a

22 December 2026. Compare the same disposable prepared project before
and after at 940 × 560, 1150 × 760 and 1640 × 940. The baseline was
`f208b6a` plus documentation only. We checked actual windows under Xvfb,
including the packaged desktop. No private screenshots belong in this study.

- **Playback:** ten seconds after the same seek, the spoken line was
  92.9% down the small viewport before the change and 50.3% after it.
  At normal width it stayed at 42.4% without an extra scroll. The
  start of the document limits centring. The view moved on a wrap,
  not on each word. Scrolling ahead held the chosen position for four
  seconds of playback. Pause and resume brought the speech back into
  view. A 52-second cut stayed folded. Text and waveform selections
  retained their ranges through playback.
- **Corrections:** a violet tint marked a replacement and the inserted
  word inside a phrase. It left the adjacent words plain. Undo removed
  the mark and redo restored it. Expanding and closing the preamble
  preserved the mapping. Restoring the first phrase and reopening left
  the later replacement marked. The [caption check](delivery.md#linux-production-checks-after-f208b6a)
  found and fixed a change in grouping when the replacement grew longer.
- **Navigation:** after a 1.30 s cut and reopening, both directions
  visited four segments in programme order despite creation order.
  The unassigned segment counted and the shared advert did not.
  The end controls stopped at the first and last segments. Jumping
  stopped playback, moved the waveform and kept the preamble folded.
- **Toolbar:** selecting an overlap kept the controls stable. Both
  navigators, Mute, Cut and Save fitted at minimum width. The project
  name has a tooltip when shortened. Pointer Save and Ctrl+S persisted
  separate corrections. Both setup dialogues returned focus to their
  calling buttons from the opening screen and Show.
- **Order:** timed captures followed the playhead from outgoing speech
  through a shared advert and sting into the next voice. Dragging moved
  the incoming waveform before release. Release saved the displayed
  frame. Automatic and confirmed ends drew identical waveforms. The
  closing words preceded the outro. See the [decoded checks](episode-mix.md#linux-checks-for-ww-1091-ww-1095-and-ww-1096).

These are engineering checks. The interactions and listening quality
await Martin's review. We did not test the desktop on Apple silicon.

### Opening a saved project

22 December 2026. The drop target told Martin to open a project but
offered no button. Studio now shows **Open project** in a dialogue over
the inactive editor. On Linux x86-64, selecting the same disposable
project in the file chooser produced a pixel-for-pixel match with the
previous command-line launch at 1150 × 760 and 940 × 560. Cancelling
restored the opening dialogue at both sizes. We also checked Ctrl+O,
error recovery, drag and drop, Models and Show profiles. At 1640 × 940
the dialogue stayed centred. Martin has not reviewed this change.

### Horizontal editor checks

21 December 2026. We captured and inspected both layouts before
[removing Vertical](../decisions/003-use-horizontal-waveforms.md).
We compared the horizontal editor before, during and after removal at
both sizes above. Each run started from the same disposable episode 98
edit on Linux x86-64. References to switching layouts below describe
earlier revisions.

- Across a 32.6 s gap, the original horizontal drag stopped at 5.99 to
  6.01 s. Vertical selected 30.11 to 32.87 s. Holding the pointer at the
  edge in the new editor selected 48.79 s forwards and 49.41 to 49.81 s
  backwards. The first endpoint stayed fixed. Neither endpoint moved
  on release.
- Selecting the same 0.57 s overlap, muting one voice, previewing and
  restoring worked throughout. The saved mutes matched byte for byte.
  Dragging the second sync handle changed only that cue.
- Page Down and Page Up crossed wrapped lines and a closed 5.41 s cut
  without expanding it. The caret returned within one pixel of its
  starting height. Paging stopped playback and cleared the selection.
  At both sizes the first second from the PulseAudio monitor matched
  the destination word's playback stream byte for byte. Repeated paging
  at the ends did not change the saved project.

These are engineering checks, not a listening review. Defer release of
WW-1055, WW-1056 and [WW-1057](episode-mix.md#shortening-the-gaps)
pending Martin's review of each interaction. His choice of horizontal
waveforms stands.

### Comparison on 20 December 2026, revision 0dd6755

| Task | Reviewed reference | Difference to check in the prepared editor at 0dd6755 |
| --- | --- | --- |
| Find a manual edit | Mute and Cut stay in the toolbar, disabled when unavailable. | Marker navigation occupies that space until a suitable selection exists. |
| Check a suggestion | A label and Play sit beside Cut, Mute or Shorten. The action becomes Restore. No Keep button is needed. | The active candidate and sync determine which actions appear. The action replaces the label. A pause has no Shorten action. |
| Follow a passage | The waveforms show the short edited conversation with elapsed and total time. | The horizontal view follows a moving window. The source and mix clocks differ. |
| Edit an interruption | Amber indicates simultaneous speech. Selection shows the other words at risk. | Underlines also identify other candidates. Word times alone do not prove overlap. |
| Correct a word | The demo accepts corrections across words, including changes to word breaks. Delete edits text. | Typing corrects one timed word. Delete on a selection now cuts shared time. |
| Return from music | The demo has no music workflow. | Music replaces the transcript. During a transition a label replaces the clickable timecode and the caret disappears. |

At that stage the producer specifically requested shared Delete for interruptions,
independent microphone sync and programme boundaries in silence after
the synthetic trial. Preserve these and the ability to save, reopen and
export. The later review below changes where points are set.
Do not assume that every later difference was agreed, or that
restoring the old executable would solve the editing problems.

## Producer feedback on b334f24

Martin found the correction field useful. The surrounding menu combines
two different jobs. Correct selected wording or set sync on the clicked
word. Reserve Start, End, New segment and Ad break for turn timecodes.
Remove the setup and quick export entries from the project menu.
This changes the earlier request for point commands on waveforms.
Test the first unsynchronised import, not just an aligned project.
In the [transcription trial](transcription-trial.md#what-matters-to-the-editor)
the recogniser sometimes missed the common cue.

We inspected the desktop captures at 1150 × 760 and 940 × 560.
The first import fills the window with two text blocks. On the larger
window the download count sits below both models, far from Cancel.
On the smaller window the last few lines mix the active choice, project
history and shared language codes. The app behind Models disappears.

Use a raised dialogue with a visible boundary and space around it.
Compare the two models in aligned rows, with installation state,
size and the main action visible together. Show a download glyph and
a bin icon for removal. Give each row its own details and progress.
Compare the grouping and recommendation with [Handy](https://handy.computer/),
not its dictation grades. See the [model comparison](transcription-trial.md#what-the-model-picker-should-explain).

The export capture shows a disabled form, the filename and a small
percentage at the far right of the MP4 row. The left side is largely
empty. There is no comparable audio progress. Martin wants the
[live export animations](delivery.md#live-export-progress). Compare
successive frames during a real export with Jive Visualiser's demo.
At both window sizes, check that the gauges stay aligned, the codec
and CPU or GPU label remain legible and the spectrum moves with the
current render. A looping preview does not show progress. None of the
revised interactions has had a producer review.

### Engineering checks after b334f24

On Linux x86-64 we compared disposable copies of the same prepared
project at 1150 × 760 and 940 × 560. The project menu now contains
Save project, Running order, Export episode and Models. Opening export
with Ctrl+E wrote nothing. Dismissing it restored keyboard editing on
the selection. The [running export](delivery.md#live-export-progress)
continued after closing the panel.

- Right-clicking selected text offered **Correct text** and sync for the
  clicked microphone. Outside the selection only sync appeared. In a
  selection across speakers, only the clicked microphone's cue changed.
  Direct typing, correction shortcuts, batch undo and redo, waveform
  selection and folding worked after dismissal.
- A left click on a turn timecode sought to the turn. Only its context
  menu offered **Set Start**, **Set End**, **New segment** and **Ad break**.
  The Sync divider no longer activates the neighbouring timecode.
  Dragging an existing sync handle refined the cue. Its context menu
  cleared it. The Segment 1 and End labels cleared existing bounds.
  Saved points reopened at the same source frames.
- Fresh imports with controlled recogniser output covered a missed
  count-in and a microphone with no timed words. Both identified the
  microphone and saved its cue as null. See the [remaining limitation](transcription-trial.md#what-matters-to-the-editor).
- With Models open, typing, navigation and waveform clicks left the
  project unchanged. Escape returned focus to the transcript. We checked
  the expanded model details and action rows at both sizes.

### Workspace selector placement

At `e5fe701`, the project menu and playback controls sit on the left.
The marker controls sit at the opposite end. The first layout study
put **Show**, **Edit**, **Order** and **Export** on the right and
grouped markers with playback. After seeing it, Martin asked to put the
four destinations on the **left** instead. This moves playback and
marker navigation towards the centre without separating them again.
The [revised layout](../DESIGN.md#proposed-workspace-navigation)
is now in the desktop. Martin has not reviewed the interaction.

**WW-1076, Linux x86-64:** we compared copies of the same prepared edit
before and after at 1150 × 760, 940 × 560 and 1640 × 940. The four
destinations stayed on the left. The compact toolbar shortened the
marker counter to leave room for both edit actions. A 5.05 s overlap
retained its selection, warning, scroll position, playhead and visible
waveforms. We stepped between markers, muted one speaker, undid and
redid the mute, then saved. Opening the workspaces alone changed
neither the project nor its outputs.

Models returned focus to the active field. During an MP4 export,
we saved a different title in Show. The running job retained its
original title. See the [export checks](delivery.md#desktop-review-results)
for the file browser, publication text and timed measurements.

Compare the same prepared project at 1150 × 760 and 940 × 560. Check a
wide window too. Select overlapping voices, step to the next marker
and back, and check that the longer edit labels fit without moving
the selector. At the narrow width, try a count such as `9/118`.
Check keyboard focus after closing Models and after returning to Edit.
Switch to Order, open Export without writing files, then return to
Show while an export runs. Check that the draft and the running job
survive. Compare the selection, scroll position, playhead and visible
waveforms on return. Test the real toolbar, not only the layout study.

## Desktop design review

On 20 December 2026, Martin approved a revised prepared editor design.
Implementation and producer acceptance are tracked in Linear (WW-1046).
The design approval is not acceptance of the implemented interactions.
The [later review](#producer-feedback-on-b334f24) replaces the following
menu and point instructions.

- Keep the project title, undo and redo, transport, Mute and Cut, marker
  navigation and layout selector in the editing toolbar. Show the elapsed
  and total mix time in the status area when inside the programme.
- Put Save project, Sync, start and end, Episode music and Export mix in
  the project menu. Use Done or <kbd>Escape</kbd> to return from the secondary panels.
- Keep labels and contextual preview controls beside the corresponding
  edits. Show Shorten when a pause has an eligible reduction, and Restore
  after an edit. Clicking the pause duration selects the gap.
- Offer Sync, Start, End and, with a sting assigned, Add break from the
  context menu on a word or waveform. Sync, Start and End labels provide
  a route to setup.

The current desktop uses the following manual editing shortcuts instead of
the first committed prototype's audio cut shortcut:

| Action | Linux | macOS |
| --- | --- | --- |
| Cut audio unless guarded | <kbd>Ctrl</kbd>+<kbd>K</kbd> or <kbd>Delete</kbd> | <kbd>Command</kbd>+<kbd>K</kbd> or <kbd>Delete</kbd> |
| Mute one microphone | <kbd>Ctrl</kbd>+<kbd>L</kbd> | <kbd>Command</kbd>+<kbd>L</kbd> |
| Open project menu | <kbd>F10</kbd> | <kbd>F10</kbd> |
| Save project | <kbd>Ctrl</kbd>+<kbd>S</kbd> | <kbd>Command</kbd>+<kbd>S</kbd> |
| Open Export episode | <kbd>Ctrl</kbd>+<kbd>E</kbd> | <kbd>Command</kbd>+<kbd>E</kbd> |

Compare the revised interactions with the prepared editor before this
change, using the [same task and starting state](#comparing-an-interaction).
Martin confirmed that the in-place editing fix worked during his episode
98 edit. That is not blanket acceptance of every interaction in WW-1046.

### Episode 98 editing reference

Use `d58b420` as the comparison for [Running order and transcript folds](../DESIGN.md#running-order-and-transcript-folds).
In the prepared editor, a manual cut used to centre the new marker,
moving the selected line by 150 pixels in the normal Transcript window.
After the fix, the presenter column stayed in the same position through
Cut, Mute, Undo, Redo and Restore in both layouts at 1150 × 760 and
940 × 560. Deliberate navigation still centres the destination.

Check that Review plays the edited turn once. A marker action during
playback replays the turn and continues. An edit while paused stays
paused. Compare these behaviours before and after folding. A screenshot
can establish position, but not what played or when playback stopped.

### Running order and fold checks

**WW-1088, Linux x86-64:** at `e5fe701`, [new folds](https://github.com/linuxmatters/jive-studio/blob/e5fe701d91bd49a6089fd74cf7234402826931e1/experiments/guigui/folds.go)
started expanded. At 1150 × 760 and 940 × 560 the revised editor
collapsed the 1 min 53 s preamble, 7.50 s shared cut and 34 min 1 s
excluded ending on open and reopen. Sync was inside the preamble.
Explicit navigation to Sync revealed the count-in. Expanding all
three passages, switching workspaces and returning produced the same
transcript image as before switching. Restore revealed the retained
words. Folding did not add an undo step or change project bytes or
decoded FLAC samples. Martin has not reviewed the new default.

On 21 December 2026, the Linux desktop checks used disposable copies of
the prepared episode 98 project. The comparison used the editor at
`d58b420`, intermediate builds and the complete editor. Each used the
same material in Transcript and Vertical at 1150 × 760 and 940 × 560.

- Folding the 1m 53s preamble kept the project byte for byte unchanged.
  Navigating back to Sync revealed the count-in. The excluded ending
  also expanded at the original disclosure position.
- A 5.05 s cut across overlapping voices folded to one line. The images
  before folding and after expanding matched in all four configurations.
  Review, Restore, Undo, Redo and Mute kept the edit in place. The first
  build lacked a triangle in the bundled font. The final control draws it.
- The editor's audio stream matched the reference byte for byte.
  At 22,050 Hz, Review stopped after 98,783 frames for the cut and
  111,353 for the mute. Acting on the marker during playback replayed
  the turn and continued to End.
- Opening and dismissing the timecode menu kept the selection and
  playhead. Placing the later markers first, then adding earlier ones,
  renumbered the two kinds independently. A shared divider showed both
  labels. All four configurations saved identical projects.

See the [playback and export comparison](episode-mix.md#running-order-and-adverts).
These are engineering checks. Martin reported that what he tested worked
well. He did not specify which interactions he tried, so this is not
acceptance of the full workflow.

### Correcting a transcript

On 21 December 2026, I selected a complete timed word with Shift and the
arrow keys in a disposable prepared project. I typed a shorter word
directly over it and saved. Only `Corrections` changed in the project.
This was the real Linux desktop editor at `8226cfa`, not the demo.

Do not press Delete first. Even part of a selected word can target the
whole word for an audio cut. [The input handler](https://github.com/linuxmatters/jive-studio/blob/96b0baa8e03c4d7651162c6d6aa4fe78fb4f7b2c/experiments/guigui/transcript.go)
intercepts Delete on a selection and blocks paste.
At that revision there was no correction command in the point menu.

In the new [Correct text field](https://github.com/linuxmatters/jive-studio/blob/b334f249bd14815e7d7877cf5dcaf0e32d46386c/experiments/guigui/correction.go),
Delete, Backspace, Ctrl+K and Ctrl+L did not edit audio. At both sizes
we folded the preamble, checked the context of two four-word matches and
replaced both with one word each. Escape cancelled a draft. Undo and
Redo each covered the batch. After reopening, only `Version` and
`Corrections` differed. FLAC and WAV matched the uncorrected exports
byte for byte. Cutting through the phrase raised a warning. Undo cleared it.

Matches stay within one transcript turn. The editor can split a long
contribution after 28 words, so a name across that break needs two
corrections. Martin has not reviewed this interaction.

## Synthetic conversation

At [revision 363f5ee](https://github.com/linuxmatters/jive-studio/tree/363f5ee),
run the retired `just prototype` recipe from the development shell with the eSpeak NG 1.52
library and headers available to `pkg-config` as `espeak-ng`. The
[experiment](https://github.com/linuxmatters/jive-studio/tree/df818f149b6934f548adad699fca5cb3d94b7d89/experiments/guigui/) generates three synthetic voices
locally with eSpeak NG. The one-minute conversation opens as a simulated
first cut. The example supplies word times and the initial edits.
Edits stay in memory. Reopen the window to reset the example.

## What to try

These instructions refer to revision df818f1. Times refer to the first cut.
Restore each edit before trying the next.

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
the text. The toolbar uses [Font Awesome Free glyphs](https://github.com/linuxmatters/jive-studio/blob/df818f149b6934f548adad699fca5cb3d94b7d89/experiments/guigui/icons/README.md).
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
speech](#third-experiment).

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

The pause divider shows duration without adding editable text.
Selecting it selects the gap across all tracks. Shorten removes time
from the middle, leaving the speech edges intact.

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
[fourth experiment](#fourth-experiment)
tests orientation without changing the overlap display.

## Fourth experiment

Guigui's text hotspots work on the non-editable timecodes. The active
timecode has a tinted background and a solid edge in the speaker's colour.
Clicking a muted turn targets that row, even if someone else is speaking.
Playback and transport navigation follow audible contributions instead.

A timecode click originally left the caret alone within the current turn.
The fifth experiment superseded that exception. A direct click keeps the
row under the pointer. Previous and Next centre the destination using the height of the wrapped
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

The fifth experiment uses Guigui's text layout to draw a steady caret at the insertion point.
The widget alone did not always show the caret at the left edge or after
a preview stopped. Check visibility as well as position. After clicking
Kit's timecode, Shift+Right should select the "H" in "How".

The caret follows playback unless the producer has selected text or time.
A marker preview uses the edited clock so a cut does not consume the
context. Pause and resume stay inside that interval. Play after the end
repeats the passage.

Each marker now shows a play or pause icon. For context on each side,
look for a turn or punctuation boundary between half a second and three
seconds away. Otherwise use a word boundary between one and three seconds
away. Avoid boundaries where another voice is speaking. If neither search
finds a boundary, use one second, limited by the recording.

With "erm" cut, the preview runs from 9.440 to 12.039 seconds in the
edited mix. It starts at "Well" and ends before "For science". The
synthetic example checks the controls and timing, not whether these
boundaries sound natural in real speech.
