# Getting started

Start with one recording per presenter. A solo recording works too. Studio prepares the transcript locally, then lets you edit the conversation without changing the recordings. If another producer has already prepared the episode, open their saved project instead.

## Install Studio

Choose your platform. Each page shows how to add the package repository once. Your package manager then keeps Studio up to date.

- [Debian and Ubuntu](https://apt.wimpys.world/#jive-studio)
- [Fedora and openSUSE](https://rpm.wimpys.world/#jive-studio)
- [Arch Linux](https://pkg.wimpys.world/#jive-studio)
- [Flatpak](https://flatpak.wimpys.world/#jive-studio)
- [Homebrew](https://brew.wimpys.world/#jive-studio) for macOS
- [Nix and NixOS](https://nix.wimpys.world/#jive-studio)

The Linux packages are for x86-64 and ARM64. They need glibc 2.39 or later, which Ubuntu 24.04, Debian 13, openSUSE Tumbleweed, Arch Linux and current Fedora have. The Mac app needs Apple silicon and macOS 15 or later.

Open Jive Studio from the Linux application launcher or run `jive-studio`. Studio includes the media libraries and runs a second copy of itself to transcribe recordings. You do not need to install media commands or have a graphics processor for video encoding. Download a transcription model in Studio to prepare new recordings.

Studio follows your system's light or dark setting, including changes while it is open. On Linux, it stays dark if the desktop does not report a preference.

To run Studio from source, install Nix and Just, then run from the root of a checkout:

```sh
just run
```

This command enters the development shell if needed. See [Development](https://github.com/linuxmatters/jive-studio/wiki/Development) for build and test instructions.

## Change the language of Studio

Studio starts in the language of your desktop if it has that language, and otherwise in English. It has Brazilian Portuguese, Dutch, English, French, German, Greek, Italian, Japanese, Korean, Polish, Simplified Chinese, Spanish and Vietnamese.

To choose another language, select the globe at the top of the opening screen. In an open project, choose the question mark at the top right and select the globe in Help. Each language has its own name in the list. **Same as the desktop** follows your desktop again. The change applies at once, and you keep unsaved edits. Studio remembers it on this computer only.

A language with the mark **Draft** is a machine translation that no speaker has reviewed. Every language except English has the mark. Text from your computer or from the media libraries, such as the reason why a file does not open, can stay in English.

The language of Studio does not change your projects or the files that you export. You choose the language that the presenters speak in New project.

## Prepare recordings

Put one recording per presenter in the same folder, on a file system that supports hard links for the first project save. Studio accepts mono or stereo FLAC and 16-, 24- or 32-bit PCM WAV, including 32-bit floating-point WAV. If you use Jive Vocals, import its processed recordings.

When you try an unfamiliar editing or export action, use a disposable copy of the project and a separate export folder.

## Choose a transcription model

Open **Transcription models** from the opening screen or Show. You can also download the recommended model in New project. Choose one of the following models and select **Download and use**:

- **Transcribe 2** by Cohere is the most accurate. The download is 2.31 GB. Choose it for noisy rooms and accented speech.
- **Transcribe 2 Nano** by Cohere is the smallest and fastest, and it is less accurate. The download is 504 MB. Choose it for a laptop with less memory.

The screen compares accuracy, speed and size. The accuracy and speed are the figures of Cohere for English, not a test of your computer. Both models understand the same languages. The screen marks the language of your new projects.

Studio shows the amount and the time left, and checks the model before use. Choose **Cancel** to stop a download, **Try again** after a failure or **Use** to select an installed model. A download continues when you leave the screen. **Remove…** deletes the model file after a question, not your recordings, transcripts or edits.

Studio stores downloads in the same place whether you run it from source or install a package. Only the Flatpak has its own place:

- Linux: `~/.config/jive-studio/models/`, or `$XDG_CONFIG_HOME/jive-studio/models/` if you set `XDG_CONFIG_HOME`.
- Flatpak: `~/.var/app/sh.linuxmatters.jive-studio/config/jive-studio/models/`.
- macOS: `~/Library/Application Support/jive-studio/models/`.

Selecting a different model does not change saved projects. To transcribe the same recordings with another model, start a new project from them. Studio can hold a transcript of these recordings from another model, or from a version of Studio that recognised speech less well. If it holds no unsaved edits of them, New project says **New transcript** and makes one with the selected model. Choose **Use the last one** to keep the old transcript. When Studio holds your unsaved edits of these recordings, New project says **Your earlier edits** and offers **Transcribe again**. After that choice it warns that a new transcript replaces the edits, and **Keep them** cancels the choice. A new transcript replaces unsaved edits only when it is complete.

## Import your first episode

1. Drop the individual recordings from the folder into Studio, or choose **New project** and then **Choose files…**. Studio shows each presenter with a waveform. It does not start yet.
2. Check the podcast profile. Choose **No profile** for an episode without one, or **New…** to make one.
3. Check the language that the presenters speak. A podcast profile can select the usual language of its show, and you can change it here. Studio offers Chinese, Dutch, English, French, German, Greek, Italian, Japanese, Korean, Polish, Portuguese, Spanish and Vietnamese. A project has one language.
4. If Studio needs a model, choose the button beside the message. It shows the download size, for example **Download 2.31 GB**. When a model is installed but not selected, it reads **Use this model**.
5. Choose **Create project**. If the button is not available, the reason is beside it.
6. Wait for Studio to prepare the transcript and waveforms. Each recording has a row, and its waveform fills with colour as Studio transcribes it. Studio also shows the time left and some of the words that it heard. At the end of each recording, Studio listens again for short replies such as "yeah" and "mm-hmm" that it missed, and adds them to the transcript. Choose **Cancel** to stop. If preparation fails, New project keeps your choices and shows the reason. Resolve the problem and choose **Create project** again.
7. In Edit, check the sync. Studio sets the sync points itself when exactly one presenter counts "one, two, three, four" and the others say "four" within a second of that presenter. If a recording has no sync point, or a point is wrong, align the same spoken cue on each recording by hand. A solo recording needs no alignment, so go to the next step. Otherwise, Studio needs a sync point on every recording before you can cut, mute or mark the programme. Follow [Align the recordings](https://github.com/linuxmatters/jive-studio/wiki/Edit-the-Conversation) for the controls.
8. Choose **Save** to create a `.jive` project beside the first recording. See [Save and hand over a project](https://github.com/linuxmatters/jive-studio/wiki/Project-Handover) for the files you need to keep.

Recognition runs locally. On x86-64 Linux, Studio uses a Radeon GPU with at least eight compute units when it finds one, and the CPU otherwise. On x86-64, recognition requires AVX2, FMA and F16C, not AVX-512. On ARM64 Linux it needs dot product and half-precision floating point instructions. You can still open a prepared project on a computer without those CPU instructions.

With a verified model, you can import recordings offline. Studio only downloads a model when you ask. If you need network isolation, disconnect before importing.

## Open an existing project

Choose **Open project** on the opening screen and select the `.jive` file. You can also drop the project into the window or press <kbd>Ctrl</kbd>+<kbd>O</kbd> to open the file chooser. On macOS, use <kbd>Command</kbd> instead of <kbd>Ctrl</kbd>.

You can also pass the filename on the command line. Pass recordings in the same way to start New project with them:

```sh
jive-studio /path/to/episode.jive
just run /path/to/episode.jive
```

The second command is for a checkout.

Reopen the saved project, not the individual recordings. The project holds the audio, so it does not need the original recordings, a transcription model or a network connection.

## Find your way around

The toolbar has four workspaces. Switch between them as you work:

- [Show](https://github.com/linuxmatters/jive-studio/wiki/Show-and-Podcast-Profiles): check the recordings, project and optional podcast profile.
- [Edit](https://github.com/linuxmatters/jive-studio/wiki/Edit-the-Conversation): correct the transcript, cut passages or mute a single voice. Magic Edit cuts fillers and repeats and shortens pauses.
- [Order](https://github.com/linuxmatters/jive-studio/wiki/Order-the-Programme): arrange music, calls to action and chapters.
- [Export](https://github.com/linuxmatters/jive-studio/wiki/Preview-and-Export): enter episode details, preview the mix and prepare publication files.

For a short summary of the current workspace and its main shortcuts, choose the question mark at the top right or press <kbd>F1</kbd>.

**Save** stays immediately after Export. The window title and Show identify your project by its filename.

The red power button at the far right quits Studio, as does <kbd>Ctrl</kbd>+<kbd>Q</kbd> (<kbd>Command</kbd>+<kbd>Q</kbd> on macOS). Studio asks first when episode details are unsaved or an export is running. An export continues after the window closes, until its files are finished.

Try [editing the conversation](https://github.com/linuxmatters/jive-studio/wiki/Edit-the-Conversation) by muting one voice, listening to the result and restoring the edit.
