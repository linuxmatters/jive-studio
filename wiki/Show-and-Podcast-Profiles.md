# Show and podcast profiles

A podcast profile stores reusable artwork, music, metadata defaults and publication templates. You can edit and export an episode without one.

## Check the show

Open **Show** to check the project filename, podcast profile and recordings. Choose **Episode details** to enter information specific to this episode in Export. **Transcription models…** manages the local models for new recording imports.

Studio names each presenter from the part of the filename that differs. For example, `show-42-alice.wav` and `show-42-bob.wav` give Alice and Bob, and suggest episode 42. To correct a name, type over it under Recordings and press <kbd>Enter</kbd>. The name appears in the editor, transcript and captions.

## Select a profile

1. In Show, choose **Podcast profiles…**.
2. Select the profile you want.
3. Choose **Use profile** to apply the selected revision to this episode.

A new project starts with the profile you last chose on this computer. Choose **No profile** for an unbranded episode. Changing the profile does not change the assigned clips in Order.

The built-in Linux Matters profile requires a one-time local PIN unlock per user on each computer. Select the profile, enter the PIN and choose **Unlock** before applying it. The unlock prevents accidental activation, not access to the built-in assets.

Personal profiles do not require a PIN.

## Create a profile for your podcast

Choose **Podcast profiles…** and **New profile…**. Configure the following tabs as needed. For example, to create a profile for a fictional podcast called Garden Chat:

| Tab | What to enter |
| --- | --- |
| Details | Enter `Garden Chat` as the show name and `GC` as the filename prefix. Set artist, album and comment tags if needed. Only the show name is required. |
| Artwork | Choose PNG images and TrueType fonts. Set the text and spectrum bar colours with hexadecimal values or the colour picker. |
| Clips | Add the intro, outro and any bumpers for the show. |
| Show Notes | Write a Markdown template for the publication draft, using the fields listed in the editor. |
| Video Description | Enter a title and description template. For example, `<nn>: <title>` for the title. Use `<episode_summary>` and `<timestamps>` in the description. |

Artwork supports PNG images up to 4096 × 4096 pixels. Profile assets have a limit of 16 MiB per file and a saved profile bundle has a limit of 96 MiB.

Choose **Save profile**, then **Use profile** in Show when you want to apply it to the episode. Saving a profile alone does not change an open episode.

## Set up reusable clips

In the Clips tab, select Intro or Outro, or choose **Add bumper** to add reusable music between segments. Give each bumper a distinctive name. Use FLAC or WAV files.

For an intro or bumper, drag the voice entry point in the waveform or enter its exact frame number. This is the point in the music at which the next presenter should start speaking. Choose **Play clip** to listen to the music as you set the cue. An outro does not need a voice entry point.

These cues are defaults for new clip assignments. Adjust an individual episode's transitions later in [Order](Order-the-Programme.md).

## Revise or delete a profile

Select the latest revision in Podcast profiles and choose **Edit…**. Saving changes creates a revision without changing existing episodes. To apply the new revision to an existing episode, choose **Use profile**. Clips already assigned keep their original revision until you change them in Order.

The profile list identifies the revision **In use** and revisions used by **Clips**. You can select earlier revisions and export them. To remove a personal or imported profile from the available choices, select its latest revision, choose **Delete profile…** and confirm.

Studio retains the revisions and assets that saved projects need, even after deletion. When you open an episode that uses a deleted profile, its referenced revisions appear as **Episode only** in Podcast profiles. You can export these revisions for handover.

## Share a profile

Select a personal profile revision in Podcast profiles and choose **Export…** to save a `.jive-profile` bundle. This contains the profile's settings and assets, not episodes, presenter recordings or model settings. Choose a new filename in a folder that supports hard links.

On the other computer, open **Podcast profiles…** and choose **Import…** to install the bundle. Importing does not apply the profile to an open episode. If you intend to share a complete edit, follow [Save and hand over a project](Project-Handover.md) to include every required revision.

Once a profile is ready, [prepare the publication text](Publication-Text.md) with the episode details and its templates.
