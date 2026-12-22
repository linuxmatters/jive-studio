# Getting started

Start with recordings from two or more presenters. Studio prepares the transcript locally, then lets you edit the conversation without changing the recordings. If another producer has already prepared the episode, open their saved project instead.

## Install Studio

Sign in with a GitHub account that has access to the private repository and open [the latest release](https://github.com/linuxmatters/jive-studio/releases/latest). Download the package for your computer, not the source archive. The packages include the media tools and transcription helper. Download a model separately in Studio.

- **Ubuntu 24.04 or Debian 13 and later, x86-64:** download the `.deb`. In the download folder, run `sudo apt install ./jive-studio-0.1.0-linux-amd64.deb`, using the filename you downloaded. Open Jive Studio from the application launcher.
- **Other Linux desktops, x86-64:** use glibc 2.39 or later with ALSA, OpenGL, X11 or XWayland and Zenity. Extract the `.tar.gz` and run `./jive-studio/jive-studio`. Keep the whole folder together.
- **Mac with Apple silicon:** unzip the download and drag **Jive Studio** to Applications. The app has an ad-hoc signature, not Apple notarisation. If macOS blocks the first launch, check the zip against the release checksum. After you try to open the app, go to **System Settings > Privacy & Security** and choose **Open Anyway** for Jive Studio.

The Linux downloads use the CPU for transcription and video encoding. On Linux, local transcription needs a processor with AVX2, FMA and F16C. You can open a prepared project without those CPU features or a model.

### Install from source

With Nix installed and flakes enabled, run this command from the repository root:

```sh
nix profile add .
```

Open Jive Studio from the Linux application launcher. The package includes the local media and transcription runtime.

To try Studio without installing the package, install Nix and Just, then run from the repository root:

```sh
just run
```

This command enters the development shell if needed. The previous `just studio` command also works. See [Development](Development.md) for build and test instructions.

## Prepare recordings

Put one recording per presenter in the same folder, on a file system that supports hard links for the first project save. Studio accepts mono or stereo FLAC and 16-, 24- or 32-bit PCM WAV, including 32-bit floating-point WAV. If you use Jive Vocals, import its processed recordings.

When you try an unfamiliar editing or export action, use a disposable copy of the project and a separate export folder.

## Choose a transcription model

Open **Transcription models…** from the opening dialogue or Show. Choose one of the following models and select **Download and use**:

- Cohere Transcribe 2 2B (recommended, 2.31 GB).
- Cohere Transcribe 2 Nano (smaller and faster, 504 MB).

The dialogue groups installed and available models. Expand **Details** to compare supported languages, conversion source, licence and measured English recognition accuracy, timing and speed. Studio currently recognises English, regardless of the model's other supported languages.

Studio shows download progress and verifies the model before use. Choose **Cancel** to stop a download, **Retry** after a failure or **Use** to select an installed model. **Remove** deletes the model weights after confirmation, not your recordings, transcripts or edits.

Selecting a different model affects new preparation, not saved projects or previously prepared transcripts.

## Import your first episode

1. Drop the individual recordings from the folder into Studio. If a model is needed, Studio opens Transcription models and resumes preparation after verification.
2. Wait for Studio to prepare the transcript and waveforms. If preparation fails, read the message and choose **Try again** after resolving the problem.
3. In Edit, align the same spoken cue on each recording. Studio needs a sync point on every microphone before you can cut, mute or mark the programme. Follow [Align the recordings](Edit-the-Conversation.md) for the controls.
4. Choose **Save** to create a `.jive` project beside the first recording. See [Save and hand over a project](Project-Handover.md) for the files you need to keep.

Recognition runs locally on the CPU, with Radeon Vulkan acceleration available on supported systems. On x86-64, recognition requires AVX2, FMA and F16C, not AVX-512. You can still open a prepared project on a computer without those CPU instructions.

## Open an existing project

Choose **Open project…** in the opening dialogue and select the `.jive` file. You can also drop the project into the opening window or press <kbd>Ctrl</kbd>+<kbd>O</kbd> to open the file chooser. On macOS, use <kbd>Command</kbd> instead of <kbd>Ctrl</kbd>.

When using the development launcher, you can pass the filename:

```sh
just run /path/to/episode.jive
```

Reopen the saved project, not the individual recordings. A saved project needs the original recordings and assigned media, but no transcription model or network connection.

## Find your way around

The toolbar has four workspaces. Switch between them as you work:

- [Show](Show-and-Podcast-Profiles.md): check the recordings, project and optional podcast profile.
- [Edit](Edit-the-Conversation.md): correct the transcript, cut passages or mute a single voice.
- [Order](Order-the-Programme.md): arrange music, adverts and chapters.
- [Export](Preview-and-Export.md): enter episode details, preview the mix and prepare publication files.

**Save** stays immediately after Export. The window title and Show identify your project by its filename.

Try [editing the conversation](Edit-the-Conversation.md) by muting one voice, listening to the result and restoring the edit.
