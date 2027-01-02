# Jive Studio architecture

Studio is one Go executable. It stores edit decisions, not edited audio: a project
ties each word to its recording, aligns the recordings and says what to play.
Playback, preview and export use the same decisions.

This document holds the rules that the code must keep, with a reason where the
code cannot show it. The [design](DESIGN.md) holds the purpose and the interface
rules.

## Where things are

| Responsibility | Source |
| --- | --- |
| Application entry point | `cmd/jive-studio` |
| Editor, screens, icons and interface fonts | `internal/desktop` |
| Project, preparation cache, sync, suggestions | `internal/review` |
| Podcast profiles | `internal/profile` |
| Arrangement, transitions, mix and export files | `internal/render` |
| Media reading, writing and resampling | `internal/media` |
| Compressed audio | `internal/encoder` |
| Video, thumbnail and hardware encoders | `internal/video` |
| Recogniser, worker process and models | `internal/transcription` |
| Written and spoken rules of each language | `internal/language` |
| Interface texts and translations | `internal/locale` |
| Fonts for letters that other fonts lack | `internal/fonts` |
| Development tools | `tools` |

A command under `cmd/` is one that we distribute. Studio must not import code from
`tools`. A clean checkout must build without a private episode or a model.

## Time

- Count edits in half-open ranges of 44,100 Hz playback frames, relative to sync.
  Convert a word time from milliseconds once, to an even frame.
- The source clock includes the removed parts. The mix clock includes intros,
  calls to action and outros. The transcript shows source time.
- Clips keep frames at their own rate.
- Unknown timing is not zero. Never invent a word end from the next start.

## Edits

- **Cut:** one range on every recording. When a cut leaves a pause of 40 ms or more
  on each side, [`OnePause`](../internal/review/pause.go) extends it over the
  shorter pause. It keeps 20 ms beside the word on that side, and stops at a timed word, at
  60 ms of voice or at another cut. A waveform selection and a mute stay exact.
- **Mute:** one range on one recording. It keeps the time.
- Save each edit separately, even when two overlap. Restoring one must not expose
  sound that another one covers.
- **Correction:** tied to the original word references, never to the text. Do not
  invent times for replacement words. If a later cut splits a corrected phrase,
  flag it for review.
- `Kept` holds restored cuts, and Magic Edit skips them. `Ignored` holds dismissed
  suggestions. Undo adds nothing to either.
- The renderer never moves an edge. An edit is final when it is saved.

## Transcript and waveforms

- The transcript is one text document, so that a selection can cross speakers.
  Names, timecodes and buttons are outside the text. Map a selection back to source
  times.
- End a row at a long pause, or at the first sentence end after 20 words. When the row
  contains a marked pause, a marked sound or the speech of another presenter, end it at
  the first sentence end after 7 words, so that an answer does not appear above the
  words that it answers. A row has at most 50 words, and ends at the first comma after
  35. Chinese and Japanese have twice these limits.
- After an edit, **Play** starts at the turn of the marker, not at the playhead.
- [Folds](../internal/desktop/folds.go) replace a hidden range with one space in
  the text widget. They change the view only: no undo step, no unsaved change and
  nothing in the project. Never fold speech that still plays. Apply the default
  when a project opens, and not again.
- The transcript shows what changed. The waveforms show only what plays.

## Sync and programme bounds

- A sync point is a position in the source audio of one recording. Subtract it from
  each source time to get the shared clock. Corrections and cuts never move it.
- [Automatic sync](../internal/review/sound.go) needs exactly one leader count-in,
  and a spoken "four" within one second of it on every recording. It uses the rise
  from below -60 dBFS to a peak of at least -23 dBFS near the word, because the
  recogniser's word starts are tens of milliseconds early. Without that evidence,
  leave the point unset. These limits are fixed on purpose: a change can move a
  whole recording.
- Never recalculate a saved point.
- The first cut, mute, segment, Start or End locks sync, because edits keep their
  distance from the sync point. Derive the lock from the edits, and do not save it.
- Start allows up to 100 ms before the first word, and End up to 200 ms after the
  last. Both stop at another word or at sound. An unset bound is the edge of the
  recordings.
- A sync point corrects different start times, not clock drift.

## Running order and transitions

- Markers keep their source position. The [running order](../internal/desktop/running_order.go)
  sorts them and derives the display numbers. Never identify a clip by its number.
- A later segment inherits the default bumper, unless it has its own clip or the
  producer detached it. A call to action inherits nothing. The code and saved projects
  call it `Advert`.
- At a shared point, the order is: the end of earlier music, the call to action in
  full, the bumper, then the voice at the bumper's entry point.
- `Clip.Cue = -1` means the end of the clip. Export warns about it until the
  producer confirms the end.
- [Transitions](../internal/render/transition.go) treat the gap before a clip by two
  saved fields. `Join` alone removes only measured quiet and keeps 150 ms beside each
  sound. `Join` with `Close` drops everything after the last word except 150 ms, or
  more while that word still sounds. Without either, the gap stays. Report sound that
  a closed gap removes.
- Opening a project never changes the timing of its mix.
- An invalid marker stays in the project for repair and stops export.
- [One gain per clip](../internal/render/music.go) puts its loudest three seconds
  1 dB below the average speech, both as plain RMS. Never turn a clip up, and never
  change a call to action. Measure whole recordings, so that an edit cannot move the music.

## Suggestions

[`loudness`](../internal/review/sound.go) measures each recording, because fixed
limits lose suggestions in a quiet one. Speech is the median 10 ms block inside the
timed words. The limit for silence is 30 dB below speech. Room noise raises it, but
never above 15 dB below speech.

| Purpose | Limit |
| --- | --- |
| A word counts for a filler, repeat or restart | speech - 10 dB |
| A sound without words | speech - 10 dB, for 400 ms |
| A word counts for an overlap or beside a pause | speech - 15 dB |
| Silence in a pause and beside Start and End | the limit for silence |
| Warning about faint sound in a pause | speech - 50 dB |

- [Speaker markers](../internal/review/speaker.go) find fillers, repeats of one to
  three words within a second, restarts and sound without words. A restart is six or
  more words that return after a gap of a second or longer. The words come from the [language lists](../internal/language/README.md).
- [Shared markers](../internal/review/conversation.go) find overlaps and long
  pauses. An overlap needs measured sound and several words on both recordings.
- A pause can hold up to 300 ms of sound without a word, such as a breath, when that
  sound is too faint to count as a word. Measure the usual gaps without this rule, so
  that it does not change which pauses are long.
- **Shorten** keeps 400 ms, or the usual pause of that speaker when at least eight
  examples show a longer one.
  It is an ordinary cut, and is refused when a timed word overlaps it.
- [Magic Edit](../internal/desktop/autoedit.go) applies fillers, repeats and pauses
  as ordinary cuts with one undo step. It skips a cut that removes another
  presenter's words, touches an existing edit or contains a corrected, restored or
  ignored word. It leaves overlaps, restarts and sounds alone.
- Studio finds suggestions again each time a project opens. A changed limit changes the
  suggestions of saved projects, but never their edits.
- A longer list or a lower limit finds more, but also marks many places where
  nothing is wrong. Compare a change with a producer's own edit first.

## Project file and cache

A `.jive` file is a SQLite database with everything the episode needs: recordings,
clips, one copy of the profile, transcript, edits and episode details. SQLite can
save a small change safely in a large file, which a ZIP cannot. The
[store](../internal/review/store.go) defines the contents.

- `user_version` holds the format. Format 8 is the first SQLite format. A project
  whose profile has a spoken language uses format 9, so that an earlier Studio asks
  for an update. Refuse a newer format. Raise the number only for an incompatible
  change.
- Copy FLAC byte for byte. Convert WAV to FLAC during preparation, with 32-bit
  float as 24-bit. Store audio in blocks of about 1 MiB, because SQLite limits the
  size of one value.
- Read the audio through a custom FFmpeg input. FFmpeg never receives a path, so a
  file cannot make it open another one.
- Use a rollback journal, so that no companion file stays between saves.
- Hold a lock of Studio's own while a project is open, because SQLite unlocks between
  transactions. Refuse to open a project that another Studio holds.
- Use the `ncruces/go-sqlite3` driver. Its locks survive when Studio opens the same
  file twice, which POSIX locks do not.
- Refuse to save when something else renamed, replaced or changed the open project.
- The first save uses a hard link, so that it cannot overwrite a file. New profile
  bundles and Show Notes files do the same.

The [preparation cache](../internal/review/cache.go) holds the transcript and the
unsaved edits until the first save. After that, it keeps only the raw transcripts.

- Never delete cached edits by age. They can be the only copy.
- The key has the path and content of each recording, and the language unless it is
  English. It leaves out the model, or a change of model would seem to lose unsaved
  edits. A change to the form of the key does the same, so do not change it.
- Raise [`Rules`](../internal/transcription/transcript.go) when a change to Studio
  improves the words that the same model gives. New project then makes a new
  transcript by default, unless the entry has unsaved edits.
- Replace an entry only when the new transcript is complete. A cancelled or failed
  import publishes nothing.

## Podcast profiles

- A project has its own copy of its profile. A change to the installed profile, or
  its deletion, never changes a project.
- Keep one installed version of each profile. The time of its last change, in UTC,
  shows which copy is newer. `Ref` names a version by its content hash. Never show the
  hash.
- **Update profile** replaces branding, templates and profile clips in one save. It
  keeps a voice entry that the producer moved, if the audio is the same. Undo keeps
  the new clips, so that an episode never mixes versions.
- Number bumpers by a fixed key. A new name or a removed neighbour changes no key.
- The [bundle](../internal/profile/bundle.go) check rejects a path outside the
  bundle and a field that it does not know, so an earlier Studio cannot read a new
  field. Write a new field only when it is set, so that installed profiles keep their
  hash and date.
- The profile font applies to cover art, thumbnails and video only.

## Playback and mix

- Render from the recordings, never from the preview. Use one plan for cuts, mutes
  and ramps in both.
- Play at 44,100 Hz. Render at the highest rate of the recordings and clips.
  Resample whole tracks before cutting.
- Fade each side of a cut for 2.5 ms (110 frames at 44,100 Hz). It is the shortest
  fade that left no click. A mute fades only its own voice.
- Never change the level of the programme. Clip the few samples that pass full scale
  when several presenters are loud together. A gain for the highest peak would lower
  the whole episode.
- [SoXR](../internal/media/resample.go) is linked statically, without OpenMP, and
  runs on one thread.
- Average stereo voices, but keep both channels of the music.

## Export

- Mix one 24-bit master. FLAC and WAV use it, and every compressed file encodes from
  it, never from another compressed file.
- Write all files at the same time. To make the video wait takes longer. Commit them one
  at a time, because they share one record of verified exports.
- A running export uses a snapshot. Later changes to the episode do not affect it.
- [Export files](../internal/render/files.go) are staged, then committed with an
  atomic rename or exchange. Keep the previous file after a failure.
- Record a local receipt for each file. Replace or delete a file only when its
  receipt matches. Never follow a link.
- Embed chapters as Xiph tags in FLAC and Opus, ID3 in MP3, and QuickTime and Nero
  chapters in M4A and MP4. When the opening has no name, use Nero chapters alone,
  because a QuickTime chapter track moves the first chapter to zero.
- Write the publication date in the audio tags, not the recording date.
- Save a publication date with its time, zone and offset, so that another computer
  does not interpret it again.
- Fill the Show Notes draft from the template once. After that, refresh only the
  computed fields.
- Try hardware H.264 first: NVENC, QSV, VA-API and Vulkan on Linux, VideoToolbox on
  Apple silicon. Test each one with a real encode, and fall back to `libx264`. Do not
  treat another error as a hardware failure. Try VA-API again in its low-power mode,
  because many Intel GPUs have no other H.264 encoder.
- The static libva knows only the driver folder of the computer that built it. Set
  `LIBVA_DRIVERS_PATH` to the [folders of the distributions](../cmd/jive-studio/drivers.go)
  before the first export. The Linux packages name the loader and, where the distribution
  allows it, the drivers, because no tool finds a library that Studio loads at run time.
- Without a current MP4, the [preview](../internal/desktop/export_reel.go) plays
  [each join](../internal/render/joins.go) with the code of the exported video. Order
  and Export take the same window around a clip from there: the whole clip, with a
  third of its length on each side, from 4 to 8 seconds.

### Statigo media integration

Use the `github.com/linuxmatters/ffmpeg-statigo` Go bindings for all FFmpeg work.
Never run, build, download or bundle `ffmpeg`, `ffprobe`, `lame` or another media
command, also not in tests, checks or packaging. When a binding or codec is missing,
report the gap.

- The shell, tests, Nix package and native builds use the same default library
  profile, without the `embedded` tag. Check the version of the linked library, not
  only of the Go module.
- Code from Jive Encoder and Jive Visualiser is adapted here, with attribution. Do
  not require their checkouts or run their commands.
- Accept only local FLAC and WAV recordings.
- Copy borrowed native samples before the next decode call, or finish with them.
- Drain the decoder, filter graph and encoder before you close a file, including the
  last partial frame. Report flush and close errors.
- Stop the workers before you free native objects.
- Never let a codec open or remove the producer's file. Give it a staged file or an
  open file that Studio has verified.
- On a seek, reset the decoder and decode from an earlier point. The audio clock
  chooses the picture.
- Write MP4 captions as `tx3g` samples directly, because the library has no
  `mov_text` encoder.
- When you update the bindings, check the `AVChapter` memory layout in
  [timeline.go](../internal/media/timeline.go).
- In a test, compare decoded content and timing, not compressed bytes.

## Speech recognition

Studio runs a [second copy of itself](../internal/transcription/runtime.go) with
`--studio-worker` for recognition. A crash in the recogniser cannot then lose an
edit, and **Cancel** can stop it. The worker needs no display.

- The worker accepts only `check`, `gpu` and `prepare`. Start it from
  `os.Executable`, never from a path in a project or an environment variable.
- Use up to eight threads, but never more than the number of processors. More
  threads than processors slow the recogniser down badly.
- The editor passes the absolute Studio folder, which holds the models and the cache,
  in `JIVE_STUDIO_ROOT`. On macOS, the working directory changes before `main`, so a
  relative path fails.
- Check the CPU features before you call the recogniser. x86-64 needs AVX2, FMA and
  F16C. ARM64 Linux needs dot product and half precision.
- Recognition never uses the network and never fetches a missing model. Nothing
  enforces this at run time.
- On x86-64 Linux, recognition uses Vulkan on the largest Radeon GPU with at least
  eight compute units. When it fails, try the CPU again, except after a cancellation or
  without a model. Accept another make only after a check of its words on real hardware,
  because a wrong transcript does not fail.
- Select the Radeon driver by its file name, not its folder, which differs between
  distributions.

The [catalogue](../internal/transcription/catalogue.go) holds the source, revision,
licence, size and checksum of each model. Check the size and checksum before a model
can be selected. Removing a model never removes a transcript or a project. The
[benchmark](../tools/wordbench/README.md) compares the models.

- State the language of an import once. The models can detect it, but a wrong guess
  wastes the import.
- A word that contains 500 ms of silence shrinks to its loudest sound. Otherwise, a
  cut could remove other people's speech. Saved projects do not change.
- The recogniser ends the text of every part with a full stop, even inside a sentence.
  Keep only the words up to [the last sentence end](../internal/transcription/parts.go)
  that has a later word, or else up to the longest gap between two words. Look for
  both after the first 12 seconds, because the recogniser reads the rest again.
- Cut soon after the last word that stays, not in the middle of the gap. Near silence,
  the recogniser can time a word seconds late, so a long gap can hold speech.
- Start the next part at the first sound or dropped word after the cut. A dropped word
  can be quieter than the limit for silence.
- Prefer a gap between words to a pause in the sound. A cut at a pause loses quiet
  speech, or makes the recogniser repeat a phrase on near silence.
- Skip a part that is much quieter than the speech of its track, because the recogniser
  takes as long for silence as for speech. The margin comes from a trial. Measure which
  words it loses before you make it smaller.
- Keep the words and times of the full pass. Do not merge results from several
  models or remove speech that seems to be a duplicate.
- `crispasr-loops.patch` stops the decoder when it repeats one word on near silence.
  Remove it when a pinned release has the fix.

### Second pass for replies

After the full pass, [`unheard`](../internal/transcription/replies.go) finds sound
without a word, and the recogniser reads each stretch alone. Studio adds the result
only when every word is on the reply list of the language. For other sounds, the
recogniser invents texts such as "Thank you" with full confidence.

An added word has the mark `Added` and behaves like any other word. The search for
fillers and repeats ignores it. Only a new transcription gets these words.

## Languages

### Interface texts

- Write each text in the code as an `i18n.Message` with a fixed ID. `locale.Say`
  returns a text, and `locale.Error` returns an error that finds its text when it is
  shown. The [development guide](../wiki/Development.md#change-a-text-of-the-interface)
  has the steps.
- Program logic never reads a text on the screen. A project stores fixed English
  values, so do not translate or rename them.
- Write whole sentences with places for values, because the word order differs.
- A name that the producer can change is the producer's text. Do not translate it
  again.
- Translate an error that tells the producer what to do. Errors from the system,
  FFmpeg and a damaged file stay in English.
- `letterKey` finds a shortcut by the letter that a key types, not by its position.
  Guigui's own text fields still use the position.
- A button is as wide as its text needs. Where the width is fixed, such as the export
  tabs, a translation must be short.

### Fonts and scripts

- Studio uses Work Sans for the interface and Fira Code for publication text. Inter
  supplies Greek, and Noto Sans CJK supplies Chinese, Japanese and Korean.
- Give every font the same ascent and descent in the
  [font setup](../internal/desktop/typography.go). Otherwise, one symbol font moves
  the text in every button.
- Unpack the CJK font only when the project or the interface needs it. It takes 0.2
  seconds.
- The interface language selects the form of a Chinese, Japanese or Korean
  character. Text from the project needs `inProjectForms`, which keeps the forms of
  the project.
- Chinese and Japanese have no spaces, and the recogniser times them by character.
  Use the [language package](../internal/language/language.go) for spacing, sentence
  ends and widths.
- Arabic needs a right-to-left paragraph direction in Guigui's text widget and a
  video renderer that shapes text. Without them, words and full stops are in the
  wrong place.

## Desktop and packages

- Keep Ebitengine and Guigui unmodified. Report a general fault upstream. Prefer an
  existing widget to a custom drawing.
- Guigui does not move focus with <kbd>Tab</kbd>. A screen that fills the window uses
  the [controls and focus ring](../internal/desktop/screen.go) of Studio.
- Run no other program, except Ebitengine's `glxinfo` probe on Linux.
- [File dialogues](../third_party/dialog) use GTK 3 on one locked thread, and AppKit
  on the main queue.
- Read the light or dark setting from the [desktop portal](../internal/appearance/appearance.go)
  on Linux. Without a portal, stay dark.
- Link the recogniser, media libraries and SoXR statically. Do not unpack shared
  libraries at start, because the loader needs them before Go runs.
- [Native builds](../packaging/crispasr.sh) and [Nix](../nix/crispasr.nix) use the
  same pinned recogniser sources. macOS packages need macOS 15 and use Metal.
- Packages contain licences and notices, but no models.

See [Releases](../wiki/Releases.md) for the packages and their checks.
