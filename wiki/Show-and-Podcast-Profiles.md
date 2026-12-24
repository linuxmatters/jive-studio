# Show and podcast profiles

A podcast profile stores reusable artwork, music, metadata defaults and publication templates. You can edit and export an episode without one.

## Check the show

Open **Show** to check the project filename, podcast profile and recordings. Choose **Episode details** to enter information specific to this episode in Export. **Transcription models…** manages the local models for new recording imports.

Studio names each presenter from the part of the filename that differs. For example, `show-42-alice.wav` and `show-42-bob.wav` give Alice and Bob, and suggest episode 42. To correct a name, type over it under Recordings and press <kbd>Enter</kbd>. The name appears in the editor, transcript and captions.

## Select a profile

1. In Show, choose **Podcast profiles…**.
2. Select the profile you want. The large one is the current choice. If there are more profiles than fit, use the arrows beside them.
3. Choose **Use profile** to apply it to this episode.

New project proposes the profile you last chose on this computer. Choose another one there, or **No profile** for an unbranded episode. Changing to another profile does not change the assigned clips in Order.

Choose **No profile** in the same list for an episode without one.

The opening screen has the same **Podcast profiles** screen, so you can prepare a profile before you have a recording. Studio has no built-in profiles. Create your own, or choose **Import…** to install a `.jive-profile` bundle from a co-host.

## Create a profile for your podcast

Choose **New profile** in Podcast profiles, or **New…** in New project. Fill in the pages that you need. For example, to create a profile for a fictional podcast called Garden Chat:

| Page | What to enter |
| --- | --- |
| Details | Enter `Garden Chat` as the show name and `GC` as the filename prefix. Set artist, album and comment tags if needed. Choose the spoken language of the show, and New project selects it with this profile. **Same as the last project** leaves it open. List the usual hosts, separated by commas, for the `<hosts>` field in Show Notes. Only the show name is required. |
| Artwork | Drop a PNG on the cover art, thumbnail or video background, or select the picture to choose a file. Select a colour to change it with a hexadecimal value or the sliders, and see it in a frame of the video. Select a lettering sample to choose a TrueType font. |
| Clips | Add the intro, outro and any bumpers for the show. |
| Show Notes | Write a Markdown template for the publication draft, using the fields listed in the editor. |
| Video Description | Enter a title and description template. For example, `<nn>: <title>` for the title. Use `<episode_summary>` and `<timestamps>` in the description. |

Each profile needs its own show name. Studio ignores capitals, spaces and punctuation when it compares names, so Save and Import refuse a name that matches another profile.

Artwork supports PNG images up to 4096 × 4096 pixels. Profile assets have a limit of 16 MiB per file and a saved profile bundle has a limit of 96 MiB.

Choose **Save profile**, then **Use profile** when you want to apply it to the episode. Saving a profile alone does not change an open episode.

An earlier version of Studio cannot open a profile with a spoken language, or a project that uses one. Update Studio on the other computer first.

## Set up reusable clips

The Clips page shows every clip with its own waveform. Choose a file for the intro and the outro, or choose **+ Add bumper** to add music between segments. Use FLAC or WAV files. Select the name of a bumper to give it a distinctive one.

For an intro or bumper, drag the blue handle to where the next presenter starts to speak. For an exact place, select the time under **Voice starts**, type the seconds and press <kbd>Enter</kbd>. Use the play button to listen to the clip. An outro ends the show, so it does not need a voice entry point.

These cues are defaults for new clip assignments. Adjust an individual episode's transitions later in [Order](https://github.com/linuxmatters/jive-studio/wiki/Order-the-Programme).

## Change or delete a profile

Select a profile in Podcast profiles and choose **Edit**. The list shows each profile once, with the date and time of its last change.

Each project has its own copy of its profile, so changing or deleting a profile never changes an existing episode. To delete one from this computer, choose **Delete…** and confirm.

## Update an episode to the latest profile

When this computer has a newer version of the episode's profile, Show offers **Update profile**. It replaces the artwork, templates and profile clips together. It does not change audio files that you assigned yourself, or text that you have already edited for the episode.

New clips can move a transition. After an update, listen to each transition in [Order](https://github.com/linuxmatters/jive-studio/wiki/Order-the-Programme). You cannot undo an update.

If a co-host's project uses a profile that you do not have, choose **Add to my profiles** in Show to use it for your own episodes.

## Share a profile

Select a profile in Podcast profiles and choose **Export…** to save a `.jive-profile` bundle. This contains the profile's settings and assets, not episodes, presenter recordings or model settings. Choose a new filename in a folder that supports hard links.

On the other computer, open **Podcast profiles…** and choose **Import…**. Importing does not change an open episode. If the file is not newer than the installed version, Studio shows both dates and asks before replacing it.

To share an episode, [send the project file](https://github.com/linuxmatters/jive-studio/wiki/Project-Handover). It already includes the profile.

Once a profile is ready, [prepare the publication text](https://github.com/linuxmatters/jive-studio/wiki/Publication-Text) with the episode details and its templates.
