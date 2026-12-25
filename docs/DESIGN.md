# Jive Studio design

This document says what Studio is for and the rules that its interface follows.
The [manual](../wiki/Home.md) explains the controls, and the
[architecture](ARCHITECTURE.md) explains the code.

## Purpose

Studio helps one producer turn a separate recording of each presenter into a
finished podcast. The producer edits the conversation as text, with the audio
available for every decision.

- It suits a solo show and a group of up to six. It assumes no naming scheme,
  count-in, segments or music.
- It accepts finished tracks from any source and exports local files and
  publication text.
- It works offline on Linux and macOS, without a powerful GPU, a hosted service
  or other media tools.
- A producer can return after a break without rebuilding a workspace or
  remembering settings.

Studio does not record, process raw voices, publish, or merge the work of two
producers. Jive Vocals prepares recordings and stays a separate application.
Studio includes no show's branding, music or rules. Linux Matters uses an
exported profile, as any other show does.

The target for a 35-minute Linux Matters episode is a near-final cut in under ten
minutes of active work. Nobody has measured this yet.

## What a good edit sounds like

The presenters should sound like themselves, talking to one another. Remove
distractions without changing the meaning, the comic timing or the character of
the conversation. A shorter episode is not the goal.

| Situation | Intended result |
| --- | --- |
| The transcript misspells a name | Correct the text. The audio does not change. |
| A presenter abandons a sentence and starts again | Cut the false start from every recording, with all tracks in sync. |
| One presenter coughs while another speaks | Mute only that presenter, without removing time. |
| Two people speak at once | Show both. Let the producer mute one voice and keep the other. |
| A long pause interrupts the flow | Shorten it. Keep deliberate pauses and music. |
| A cut word had a pause on each side | Leave one natural pause, not two. |
| A presenter breathes | Keep the breath, unless it is intrusive. |

## Editing rules

- Never change the source recordings.
- Never edit without a request. A suggestion that the producer ignores keeps its
  sound, and a producer can finish an episode without any suggestion.
- Make every edit reversible on its own, also after the project is reopened.
  Restoring one edit leaves later edits alone.
- A cut removes time from every recording. If it would remove another
  presenter's words, name that presenter and ask first. Never turn a cut into a
  mute without telling the producer.
- A text correction never changes audio.
- Keep fillers, repeats and false starts in the transcript, because a sound that
  Studio identifies does not have to go.
- Timed words do not prove that nobody else speaks. Say so where it matters, and
  let the producer hear the original as well as the result.
- Give a quiet recording the same suggestions as a loud one.
- **Magic Edit** applies the filler, repeat and pause suggestions in one step and
  only on request. It replaces repetitive work, not listening.

## Interface rules

### Layout

- Keep the transcript central and the waveforms visible. Use one horizontal
  layout with a fixed time scale. Do not add a layout switch.
- Prefer one good default to another setting.
- Keep the four workspaces on the left, playback in the centre and **Quit** at the
  far right. A selection must never move the document or the main actions.
- Put an action beside the item that it changes. Put a blocker beside the action
  that it blocks, with a direct way to repair it.
- Give a task of its own, such as New project or Podcast profiles, the whole
  window instead of a small dialogue.
- Keep selection, scroll position, playhead, focus and unsaved text when the
  producer changes workspace. Seeking and paging must not start playback.
- Keep the spoken line between 40% and 60% of the visible transcript. Stop
  following when the producer scrolls, selects or corrects text.

### Colour and text

- Take every colour from the [palette](../internal/desktop/palette.go).
  Blue is selection and speech. Green is the main action, success and a corrected
  word. Yellow is review and a mute. Red is a cut or a risk. Pink is a clip.
- Never use a presenter's colour for a state, or a flag without the name of its
  language. Never use colour or movement as the
  only way to give information.
- Graphics need a contrast of 3:1 and small text needs 4.5:1, in both themes.
- Studio uses its own fonts and has no font setting, because a system font can
  break a layout. The producer can enlarge the transcript and publication text,
  but not the whole window, because a larger toolbar does not fit the smallest
  size.
- Use familiar icons for familiar actions. Use words for editorial consequences.
- Help is one card that fits the smallest window without scrolling. Cut words
  rather than letting it grow, and never open it automatically.

### Keyboard

- Follow the shortcuts of the desktop: Control on Linux and Command on macOS.
  <kbd>Space</kbd> plays and pauses. Do not add Vim bindings.
- Make every control work with the keyboard and show its focus.

### Errors

- Keep an error visible beside the action that failed, with a way to try again.
- Ask before a deletion or a replacement, and name the files.
- Protect every file that Studio did not make. A matching name is not proof.
- Preserve existing work when an import, a save or an export fails.

Check a change to a screen with the
[screen checks](../wiki/Development.md#check-a-screen).

## Languages

Three languages stay separate, because a German producer can edit an English
podcast for a client:

- **Interface:** belongs to the person at this computer. It never enters a project,
  a profile or an exported file.
- **Speech:** belongs to the project. A profile can hold the usual language of its
  show.
- **Published text:** belongs to the show, through the templates in its profile.

Studio offers 13 languages for both the interface and speech. The transcript,
captions and exports must work in each of them. The translations are machine
translations, and Studio marks each one as a draft until a speaker has reviewed it
in the application. Correct a word when a producer reports it. The manual and
these documents are in English only.

Arabic is not offered. The models understand it, but the
[text widget](ARCHITECTURE.md#fonts-and-scripts) cannot show it correctly.

## Open questions

- How should a producer align a clap, or a recording without timed words?
- Do producers want laughter named in the transcript?
- How much of an automatic cut can a producer trust without listening throughout?
- Do real recordings drift enough to need correction?
