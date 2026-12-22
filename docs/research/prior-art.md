# Prior art: editing a multi-presenter podcast

19 December 2026. Product and source review, not a listening test.

## Summary

**Use existing editors as references for Jive Studio.** The original
review recommended trying [ShareCut Studio 0.1.6][install] as a replacement.
The [decision to build an independent Go application](../decisions/001-build-jive-studio.md)
supersedes that recommendation.

ShareCut already has [local per-track transcription, a combined script
and automatic edits][scpipe], [individual mutes][words], [review][restore]
and [FLAC export][export]. Its [installer manifest][manifest] lists Linux,
both Mac architectures and Windows.

I found no demonstration of the [whole Linux Matters workflow](../BRIEF.md#reference-workflow-linux-matters)
taking under ten minutes of active work. The [checks for Jive Studio](#checks-for-jive-studio)
ask whether a rotating editor can align three recordings quickly,
trust a first cut, restore one decision after later edits and keep the
stings in place.

## Findings

### What would count as a replacement?

Start with three processed FLACs, one per presenter, recorded separately
with different start times. Three files in a batch, three speaker labels
on a mixed file and three synchronised microphones are different things.
Only the last preserves the option to silence a cough under another voice
without damaging that voice. See the [editing brief](../BRIEF.md#what-a-good-edit-sounds-like).

The comparison asks whether an editor can finish the audio offline on
Linux and macOS. A lossless master is sufficient for a trial because the
[existing tools](../BRIEF.md#editing-review-and-delivery) handle distribution.
Recording, multiplayer editing, a Go implementation and matching our
interface are not conditions for an existing product to be useful.

### Closest local editors

"Unverified" means the reviewed evidence did not establish that step.
A feature in a guide or test is not proof of a working end-to-end edit.

| Product | What it does with the recordings | What to verify or why it falls short |
| --- | --- | --- |
| [ShareCut Studio 0.1.6][sc] | [Per-track recognition, merged script and selective automatic edits][scpipe]. [Reusable segments][segments] and [FLAC output][export]. | Test the normal desktop route from "four" to a placed sting. The [anchor example][ingest] uses a manifest. [Adjacent cuts][rest] can restrict Restore. |
| [WaveWrangler][wr] | [Manual reference markers][wralign], local Whisper, linked cuts, single-speaker mute, intro and outro placement, WAV master. | Closest match to our editing rules. Apple silicon, macOS 26 or later, source build. [Auto Cut][wrtext] acts on one review row, not a whole draft. |
| [TalkCraft 0.9.470][talk] | Linux, Mac and Windows. Edit by Text cuts all tracks. Finish Episode combines selected fillers, pause edits, speaker levels and music ducking, with before/after and persistent undo. | [Transcribes a mono mix and assigns cues by level][talktext]. Test a quiet interjection under louder speech. [Clip mute][talkmute] does not establish a word-level mute. |
| [WavePod 0.17.0][wave] | Cross-platform. [Per-file transcripts, shared cuts, retake suggestions and overlap-aware cleanup][wguide]. | Its built-in transcription sends each presenter track to ElevenLabs. Useful editing logic, not an offline replacement. |
| [Hindenburg PRO][hind] | Mac and Windows. Offline multitrack transcription, text rough cuts, music and lossless output. | No Linux desktop listed. [Linking tracks and muting regions][hkeys] are separate commands. Verify the scope of a cut from the manuscript. |
| [OBSCURA Sound][obscura] | Runs locally in a browser. Imports FLAC, cuts all tracks from Words, silences individual ranges and exports WAV or FLAC. | Requires a timed transcript, with SCRIBE separate. Verify how three independent transcripts become one and whether the saved edit reopens intact. |

Also worth knowing: [Kuulas][kuulas] runs its editor on Linux but documents
local transcription on Apple silicon. [Rooster][rooster] is Mac-only.
Its [first import becomes the main recording][main]. Its [word-level
volume edit][volume] preserves time, but adding files does not establish
that it transcribes them as parallel microphones. [PodEditor][pod] shows
linked tracks and reusable stings, but transcript export does not establish
editing audio through words.

### What ShareCut already does

I inspected the [0.1.6 source][sc], including the following examples. I
did not run its tests or installers. The [download page][install] says
editing and transcription stay local. Sharing, review storage and connected
assistants are separate network paths. Leave those disconnected during
the trial and verify offline operation after model installation.

| Question | Evidence in 0.1.6 | Consequence for Studio |
| --- | --- | --- |
| Can it start with our files? | The [folder importer][flac] accepts FLAC. The [pipeline][scpipe] transcribes dialogue tracks separately, merges them and reuses matching transcripts. | Keep the original track identity. A later transcript correction must not change it. |
| Can it use "four"? | The [manifest][ingest] supports manual placement and matching phrases with `align_to: start`. The [implementation][align] finds the first qualifying match. A [test][atest] aligns 4 s to 1 s with a -3 s offset. | The arithmetic already exists. Try selecting the intended occurrence on each track without a manifest. A clap or an omitted "four" still needs waveform placement. |
| Can it make a first cut? | With tightening enabled, [the pipeline][scpipe] applies eligible filler and pause edits and holds others. The [review guide][review] distinguishes repeated starts, uncertain sounds and risky joins. | Measure how many judgements the editor still has to make. A queue of suggestions is not a finished draft. |
| Does it protect other speakers? | [Approval tests][guard] distinguish a blocked shared cut from a mute in place. [Acoustic analysis][scan] checks other tracks rather than relying solely on recognised words. | Recheck the final proposed interval against the other microphones, including any changes to its edges. |
| Can it restore an earlier edit? | [Script tests][words] cover muted words and restoration. [Adjacent cuts][rest] and [overlapping mutes][mutest] demonstrate why restoring the first change can conflict with the second. | Test independent Restore separately from Undo. Preserve the reason and source interval for each edit even when playback combines them. |
| Does music move with speech? | The [segment library][segments] distinguishes inserting time from overlaying music. Its [ripple rules][ripple] include dialogue by default, not every music track. | Placing a sting is not the same as keeping its fade under the next sentence. Cut earlier speech and listen again. |

One useful warning comes from ShareCut's [own listening and regression
study][holdout]. Reducing one track by 12 dB removed 61 of 207 proposed
edits on one two-track recording before balancing. That test reused a
transcript. It did not show that all 61 changes were audible mistakes.
It does show why a quieter microphone is not proof that the speaker is
absent. Include a quiet but genuine reply in the test.

### Three interfaces worth seeing

These are the projects' own screenshots, linked at the revisions reviewed.
They show interaction choices, not measured performance.

<details>
<summary>ShareCut: the waveform leads and the transcript sits alongside it</summary>

![ShareCut desktop demo with two waveforms and a struck-through word in the script](https://raw.githubusercontent.com/calebn/sharecut-studio/v0.1.6/ux/assets/screens/desktop-shell.png)

The [interactive demo][scdemo] separates Edit and Review. Keep the useful
distinction between original and edited playback, but try both from the
same transcript marker rather than moving the editor to a second workspace.

</details>

<details>
<summary>WavePod: the transcript selection and the cleanup list</summary>

![WavePod maps a text selection onto both waveforms](https://raw.githubusercontent.com/michaelkleinhenz/wavepod/v0.17.0/site/img/transcript.png)

![WavePod lists each proposed cut with a play button and the change in duration](https://raw.githubusercontent.com/michaelkleinhenz/wavepod/v0.17.0/site/img/cleanup.png)

[WavePod][wguide] shows the value of a play button beside each change and
a pause labelled with its original and retained duration. Put that information
next to the paragraph in Studio. Do not copy the threshold controls.

</details>

<details>
<summary>WaveWrangler: one cut spans the speech but not the music</summary>

![WaveWrangler review showing one shared interval across two voices beneath an independent music track](https://raw.githubusercontent.com/Martinez-Media/WaveWrangler/475f5570f3251b1345fb0c2b941e416ce07db3a5/docs/assets/screenshots/transcript-review.png)

The [review guide][wrtext] distinguishes hearing the edited join from
hearing removed audio without restoring it. Its [boundary rules][wrbounds]
let music continue outside the spoken range. Keep this behaviour without
requiring the editor to set a second pair of markers.

</details>

### Commercial editors and automation services

- **Descript.** [Separate FLAC files][dformat] can form a [sequence][desc]
  with one script and linked cuts. [Filler handling][dfill] distinguishes
  correcting text, replacing audio with a gap and removing time. [Ignore][dignore]
  strikes words through while removing their audio. Borrow the visible
  history, not four choices on every word. Its [system requirements][dcloud]
  describe cloud storage and Mac or Windows desktop apps.
- **Riverside.** [An import checkbox][rfiles] decides whether uploads are
  simultaneous participants or consecutive clips. [Supported audio types][rfmt]
  omit FLAC. [Muting a segment][rmute] removes the corresponding transcript
  and captions. [Final mix normalisation][rnorm] still applies after disabling
  track normalisation. In Studio the editor should see and restore muted
  speech, while published captions should follow the audible mix.
- **Auphonic and Cleanvoice.** [Auphonic][auph] silences a filler on one
  microphone when another presenter speaks. Otherwise it can remove time.
  It also offers cough detection and edit lists. [Cleanvoice][clean] accepts
  uploaded multitrack recordings and exports rough cuts for finishing
  elsewhere. These are relevant comparisons for the first draft, not
  evidence that the whole edit can stay on the desktop.

### What producers actually reported

These are examples from particular workflows and releases, not estimates
of current defect rates.

| Account | What happened | Check for Studio |
| --- | --- | --- |
| [Karen Given, 2024][given] and [Jason Snell, 2020][snell] | Searching and assembling narrative interviews saved work. Both finished in another editor. Snell explicitly distinguished his conversational shows. | Time the complete mix, not the first text pass. Linux Matters rarely rearranges material. |
| [Descript feedback, 2023][desbug] | Removing a filler on one podcast track also removed speech from another. | A linked cut can keep perfect sync and still destroy a reply. |
| [Editors discussing laughter, 2021][laugh] | One editor lowered overlapping laughter rather than removing it. | Compare the original with a quieter laugh, not just silence. |
| [Resolve 19 report, 2024][raj] | The editor marked audible speech as silence and sometimes cut beyond the selection. | Check low-level sound on every track and audition the result. |
| [Premiere Pro 25.1 report, 2025][adobe] | After copying part of a five-track interview, text no longer followed the intended audio. | Reopen after several edits and verify that clicking a word still finds its original sound. |

### Editing methods to test

**1. Refine a cut against sound, then check everyone again.** The
[MIT-licensed `erm` implementation][erm] measures energy in 10 ms windows,
searches 60 ms either side of each boundary for a quiet point, then looks
within 5 ms for a zero crossing. It limits movement using neighbouring
word times when available. [Rubin and colleagues][rubin] used a 5 ms
crossfade at speech joins. Their figures 1 and 2 also show breaths and
pauses as distinct objects.

Use those values for comparison, not as product settings. Choose one pair
of shared boundaries, not different cuts per track. Protect neighbouring
consonants and other voices. If the adjusted interval now touches another
speaker, do not apply a shared cut automatically. Play the actual result,
including fades. A crossfade cannot replace missing speech.

**2. Protect the middle of a conversation, not the quietest microphone.**
[Audacity][acity] looks for silence common to all selected tracks and
can preserve a proportion of the excess duration. [Auto-editor][aedit]
combines activity across streams. [WavePod][wclean] estimates a noise
threshold from 10 ms levels and removes the middle of a pause, preserving
both ends. Compare that with the [prototype's handover heuristic](https://github.com/linuxmatters/jive-studio/blob/8e64718524b8cebf212d13fede6b9e473b3562db/experiments/guigui/conversation.go).
Detection and how much to retain are separate questions. Keep breaths,
timing before a punchline and music. Leave ambiguous gaps alone.

**3. Do not mistake missing text for missing sound.** ShareCut's
[acoustic scan][scan] searches gaps between words. Its [listening notes][sclaugh]
report five actual laughs among nine examples flagged by one detector.
Its [action logic][actions] can lower a laugh locally during competing
speech and leave it alone otherwise. Compare this with the
[proposed sound detector](transcription.md#laughter-coughs-and-claps).
Use a missed-word example as a control. A label is not permission to cut.

**4. Keep edit decisions separate even if they touch.** [Ducking's skip
regions][skip] keep the original recording. [Auto-editor's timeline][alist]
records source offsets separately from output positions. For Studio, try
retaining separate source intervals for independent edits. If one mute
covers seconds 10 to 12 and a later mute covers 11 to 13, restoring the
first should reveal 10 to 11 only. The [ShareCut conflict tests][mutest]
make this a useful check. Do not let proximity decide which edit the user
meant to restore.

**5. Attach the sting to speech.** [Ducking's pins][pin] and
[WaveWrangler's movable music clips][wrmusic] supply two precedents.
For a pre-ducked sting, mark the voice entry once on the asset. If that
cue is 2.4 seconds in and the next word begins at 10:00, place the sting
at 09:57.6. Cut three seconds earlier in the show and the sting should
start at 09:54.6. If the word itself is cut, flag the transition for
listening rather than silently attaching it to unrelated speech.

### What became of the original leads?

- [Ducking][duck] was built for one show, not offered for public use in
  the article. Its [multiplayer design][multiplayer] is interesting, but
  the [original assessment](../ORIGINAL-ASSESSMENT.md#1-what-we-can-learn-from-ducking)
  already covers the useful parts. We do not need simultaneous editors.
- [CrisperWeaver][weaver] goes beyond subtitle export. It links waveform
  navigation to transcript segments and can trim or split from them. Its
  side-by-side model comparison is useful in a lab, not a reason to put a
  model selector in the editor. I found no equivalent three-track workflow.
- [Edit Twin][twin] compares retained ranges from two Final Cut timelines
  to infer pause preferences. Its silence detection skips synced clips.
  It runs transcription locally but sends transcript and timeline context
  to Claude. The [companion benchmark][bench] scored Parakeet at 16 of
  20 fillers, yet only 48% of word ends fell within 100 ms of its fitted
  labels. Five clips, one speaker and no listening check of the timing
  labels make this a useful evaluation method, not a model verdict.
- [Rooster's prompt experiment][roosterstudy] found much better filler
  recall but missing speech on another recording. Keep both missed
  hesitations and missing sentences in the [engine trial](transcription.md#episode-98-trial).

## Checks for Jive Studio

For repeatable checks, use a short synthetic three-track session with different start
times, a shared "four", a clap, two adjacent mistakes, a quiet interjection,
a cough under speech, laughter and a pre-ducked sting. Install models first.
Disconnect the network for the test. Do not send the private episode to
a service. These are proposed checks, not results.

| Step | A useful result |
| --- | --- |
| Import and align | Place one point per track on "four" or the clap. Exclude the count-in without deleting it. The intro still leads into the first word. |
| Make a first cut | Hear a playable draft before reviewing each suggestion. A text correction changes no audio. Speech missing from the transcript stays audible. |
| Check an overlap | Silence the cough on one microphone. Keep the quiet reply and natural laugh. Check a false start when nobody else is speaking. |
| Move time before a sting | Shorten a genuine shared pause and cut earlier speech. The next voice still enters on the sting's fade. The outro survives End. |
| Reopen and restore | Restore the first of two adjacent cuts without undoing the second. Repeat with overlapping mutes. Check the sync points and cue again. |
| Finish | Compare the preview and lossless master at each join. Check there is no unwanted extra processing of the Vocals tracks. |

Use the [processed episode 98 trial](transcription.md#episode-98-trial)
to compare the effort with Audacity. Record setup time once, unattended
preparation separately, and active editing, listening and repair time
together. Try a second editor without the first editor's saved preferences.
The [active-time target](../BRIEF.md#manual-editing-and-an-automatic-first-cut)
applies to a typical whole episode, not the sample.

## Open questions

- Can Jive Studio complete the whole workflow offline,
  including review, reopening and export, on a modest machine?
- Can a presenter use word alignment and restore adjoining changes without
  editing a manifest or navigating a history panel?
- Does a cue survive a change in the preceding segment without manual
  repositioning, and how often does the editor have to repair a join?

## Sources

The links above point directly to evidence. The following pins identify the
source snapshots inspected. I read code, tests and documentation and
compared the linked screenshots. I did not run an editor, transcribe an
episode or benchmark audio quality.

| Source snapshot | Where to look | Licence |
| --- | --- | --- |
| [ShareCut Studio 0.1.6][sc] | [Word actions][words], [approval guards][guard], [restoration][rest] | AGPL-3.0-or-later |
| [WavePod 0.17.0][wave] | [Cleanup][wclean] and [tests][wtest] | [MIT][wplic] |
| [WaveWrangler 475f557][wr] | [Alignment][wralign], [review][wrtext] and [music][wrmusic] | MIT |
| [TalkCraft 0.9.470][talk] | [Transcription][talktext]. The [engine sync command][talksync] exists but the [podcast menu hides it][talkmenu]. | MIT or Apache-2.0 |

These are design references, not imported code. [Auto-editor's source][aunlicense]
uses the Unlicense. Check the applicable licence, including separate model
terms, before reusing any implementation or weights.

[install]: https://sharecut.studio/download/
[scpipe]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/pipeline.md#L1-L25
[words]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/gui/web/e2e/edit-action-bar.spec.ts#L259-L455
[manifest]: https://sharecut.studio/download/latest.json
[sc]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/README.md
[segments]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/segments.md#L84-L94
[export]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/src/podcast_mcp/services/pipeline/export_variant.py#L358
[ingest]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/multitrack-ingest.md#L255-L278
[rest]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/tests/test_ripple_restore.py#L146-L182
[wr]: https://github.com/Martinez-Media/WaveWrangler/blob/475f5570f3251b1345fb0c2b941e416ce07db3a5/README.md
[wralign]: https://github.com/Martinez-Media/WaveWrangler/blob/475f5570f3251b1345fb0c2b941e416ce07db3a5/docs/product/alignment.md#manual-placement-and-anchors
[wrtext]: https://github.com/Martinez-Media/WaveWrangler/blob/475f5570f3251b1345fb0c2b941e416ce07db3a5/docs/product/transcription-and-editing.md
[talk]: https://github.com/Gerber-Media/TalkCraft/blob/v0.9.470/README.md
[talktext]: https://github.com/Gerber-Media/TalkCraft/blob/v0.9.470/crates/engine/src/transcribe.rs#L231-L331
[talkmute]: https://github.com/Gerber-Media/TalkCraft/blob/v0.9.470/crates/engine/src/cmd/edit.rs#L831-L840
[wave]: https://github.com/michaelkleinhenz/wavepod/blob/v0.17.0/README.md
[wguide]: https://github.com/michaelkleinhenz/wavepod/blob/v0.17.0/docs/guide/transcript.md
[hind]: https://hindenburg.com/products/radio-podcast/features/
[hkeys]: https://hindenburg.com/academy/shortcuts/shortcuts-hindenburg-2-pro/
[obscura]: https://obscuraos.com/sound
[kuulas]: https://github.com/ollisulopuisto/kuulas
[rooster]: https://rooster.cam/solutions/podcasters
[main]: https://rooster.cam/help/import-media
[volume]: https://rooster.cam/help/volume-and-fades
[pod]: https://podeditor.app/
[flac]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/src/podcast_mcp/ingest/import_folder.py#L12
[align]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/src/podcast_mcp/engines/transcript_align.py#L104-L165
[atest]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/tests/test_transcript_align.py#L97-L108
[restore]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/daw-editing.md#L137-L171
[review]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/daw-editing.md#L173-L181
[guard]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/tests/test_approve_guard_blocked_ripple.py#L57-L139
[scan]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/src/podcast_mcp/edits/tighten/acoustic_scan.py#L90-L176
[mutest]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/tests/test_applied_edit_restore.py#L319-L355
[ripple]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/contracts/ripple-scope.json#L1-L30
[holdout]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/holdout-evaluation.md#L15-L54
[scdemo]: https://ux.sharecut.studio/#/demo
[wrbounds]: https://github.com/Martinez-Media/WaveWrangler/blob/475f5570f3251b1345fb0c2b941e416ce07db3a5/docs/product/export.md#review-the-production-boundaries
[dformat]: https://help.descript.com/add-and-manage-media/supported-file-types
[desc]: https://help.descript.com/script-editing/sequence-editor
[dfill]: https://help.descript.com/script-editing/filler-words
[dignore]: https://help.descript.com/script-editing/delete-vs-ignore
[dcloud]: https://help.descript.com/getting-started/descript-system-requirements
[rfiles]: https://support.riverside.com/hc/en-us/articles/28079367322141-Upload-multiple-files-to-timeline
[rfmt]: https://support.riverside.com/hc/en-us/articles/12728645414941-Supported-external-media-file-types-and-requirements
[rmute]: https://support.riverside.com/hc/en-us/articles/15416363070365-Mute-an-individual-track-or-track-segment
[rnorm]: https://support.riverside.com/hc/en-us/articles/24197869191965-Audio-quality-during-export
[auph]: https://auphonic.com/help/algorithms/multitrack.html#cut-fillers
[clean]: https://cleanvoice.ai/#multitrack-editing
[given]: https://karengiven.com/descript
[snell]: https://sixcolors.com/post/2020/09/descript-making-podcast-editing-more-like-text-editing/
[desbug]: https://feedback.descript.com/feature-requests/p/multi-track-aware-filler-word-removal
[laugh]: https://news.ycombinator.com/item?id=29291572
[raj]: https://forum.blackmagicdesign.com/viewtopic.php?f=21&t=213192
[adobe]: https://community.adobe.com/bug-reports-733/text-based-editing-has-serious-flaws-905835
[erm]: https://github.com/dougcalobrisi/erm/blob/931e4b3c7be1491c041c71161a1190809e8ccc30/src/erm/refine.py#L13-L100
[rubin]: https://vis-ucb-maneesh.stanford.edu/papers/audiostories/audiostories.pdf
[acity]: https://manual.audacityteam.org/man/truncate_silence.html
[aedit]: https://github.com/WyattBlue/auto-editor/blob/0844058681b6459e37e1960682f7d141f248de9e/src/edit.nim#L356-L372
[wclean]: https://github.com/michaelkleinhenz/wavepod/blob/v0.17.0/src/core/cleanup.ts#L26-L143
[sclaugh]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/docs/filler-cut-quality.md#L882-L955
[actions]: https://github.com/calebn/sharecut-studio/blob/v0.1.6/src/podcast_mcp/edits/suggested_actions.py#L1-L7
[skip]: https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html#fig-5
[alist]: https://github.com/WyattBlue/auto-editor/blob/0844058681b6459e37e1960682f7d141f248de9e/src/exports/json.nim#L18-L116
[pin]: https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html#fig-7
[wrmusic]: https://github.com/Martinez-Media/WaveWrangler/blob/475f5570f3251b1345fb0c2b941e416ce07db3a5/docs/product/audio-clips.md
[duck]: https://www.adamsolove.com/ui/ducking/2026/06/03/better-podcast-ui.html
[multiplayer]: https://www.adamsolove.com/ui/ducking/2026/06/10/podcast-multiplayer.html
[weaver]: https://github.com/CrispStrobe/CrisperWeaver
[twin]: https://github.com/alyssasworld/edit-twin-mcp
[bench]: https://github.com/alyssasworld/edit-twin-asr-benchmark
[roosterstudy]: https://rooster.cam/blog/speech-to-text-filler-words
[wtest]: https://github.com/michaelkleinhenz/wavepod/blob/v0.17.0/test/cleanup.test.ts#L21-L85
[wplic]: https://github.com/michaelkleinhenz/wavepod/blob/v0.17.0/LICENSE
[talksync]: https://github.com/Gerber-Media/TalkCraft/blob/v0.9.470/crates/engine/src/cmd/clip.rs#L121-L130
[talkmenu]: https://github.com/Gerber-Media/TalkCraft/blob/v0.9.470/crates/ui-egui/src/podcast.rs#L54-L75
[aunlicense]: https://github.com/WyattBlue/auto-editor/blob/0844058681b6459e37e1960682f7d141f248de9e/LICENSE
