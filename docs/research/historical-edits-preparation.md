# Historical edits: inputs and evidence

20 December 2026. We have **19 sets of presenter recordings and published
mixes**. Together the releases contain 10 hours 57 minutes of audio.
Use the published MP3 for every comparison. Episode 80 also has a matching
lossless mix for measuring the effect of encoding.

This is preparation for the [proposal](../proposals/historical-edits.md)
and [goal](../goals/historical-edits.md). The subsequent
[comparison](historical-edits.md) reports the results.
Matching filenames and durations do not prove
that the original editor used these exact versions of the recordings.

## What is ready

- **Episodes 68 to 85.** The 54 processed FLACs in
  `../jive-vocals/testdata/corpus-0.6.1/out/` matched both the earlier
  source hashes and the hashes in the [first-cut projects](first-cut.md).
  Use these files rather than reprocessing them and invalidating the
  existing word times, levels and decisions. Studio opened all 18 copied
  projects without a model or the original preparation cache.
- **Episode 89.** This trio had no processed set in that collection.
  Jive Vocals 0.8.0 processed copies of the three originals with its
  defaults in 143 seconds. All three source hashes matched afterwards.
  Only the processed versions go into Studio. Keep this episode separate
  from the original experiment. There is no archived first-cut score.
- **Releases.** The [Linux Matters feed](https://linuxmatters.sh/episode/index.xml)
  lists the URLs on `audio.linuxmatters.net`. The 19 downloads matched
  the enclosure lengths. They are mono, 44,100 Hz. The feed ended at
  episode 96 when checked. Use the [scripted mix](episode-mix.md) of 98
  for known edits only. Exclude the `81s` demos, not episode 81.

For the study only, FFmpeg 9.0.2 decoded each MP3 once to a mono
32-bit float WAV at its original rate. No rate conversion, normalisation
or silence removal took place. This avoids changing Studio's accepted
input formats. A WAV derived from an MP3 is still lossy evidence.
Studio's own decoder read 1,738,708,616 frames across the 19 files.
Use decoded frames rather than rounded durations in the feed.

## Why keep two copies of episode 80?

The local `../jive-encoder/testdata/LMP80.flac` contains 101,471,231
frames. The published MP3 decoded to 385 more frames, about 8.7 ms.
Ten 100 ms probes from 5 to 2,280 seconds all gave their strongest
normalised correlation at zero lag in a ±100 ms search.

Across the common length the normalised dot product was 0.99964.
The lowest value in 461 consecutive windows of up to five seconds
was 0.99808. A single fitted gain was 0.94981. This supports using
the files as two encodings of the same edit, **not two episodes**.
The nearby Jive Encoder test MP3 had a different hash from the public
download. Keep the feed copy. Do not call a length discrepancy a cut.

## Methods worth testing

- [Ramona and Peeters, DAFx 2011, sections 4 and 5](https://www.dafx.de/paper-archive/2011/Papers/94_e.pdf)
  used runs of fingerprint matches at different offsets to find insertions
  and deletions in broadcast music. Their five-second minimum run can hide
  closely spaced changes in speech.
- [Six and Leman, 2015](https://0110.be/files/publications/2015/2015.synchronized-recording.author.pdf)
  refined coarse fingerprint matches with cross-covariance. Accurate
  synchronisation within a run does not locate a splice in silence.
- [Chang and colleagues, 2022](https://www.mdpi.com/2076-3417/12/8/3783)
  allowed unmatched frames in short, simulated speech edits. They excluded
  frames within 100 ms of edits from scoring. Consider partial alignment
  if simpler methods force unrelated phrases together.
- [Barchiesi and Reiss, Reverse Engineering of a Mix](https://joshreiss.github.io/documents/2010/BarchiesiReiss-ReverseEngineeringofaMix.pdf)
  estimated source gains jointly. Similar signals can give more than one
  solution. An undetectable contribution does not prove a mute.
- [WhisperX](https://arxiv.org/abs/2303.00747) uses voice activity to
  select speech. Transcript comparison cannot measure changes in every
  skipped interval. Our [earlier comparison](first-cut.md#what-recognition-can-and-cannot-verify)
  also found recognition differences in unchanged audio.

None establishes the accuracy of reconstructing a whole multi-presenter
episode. The proposal separates known edits, inferred changes and the
producer's listening judgement.

## A separate check on episode 89

The installed `jive-vocals` needed a terminal for its progress display.
Running it under a pseudo-terminal worked. Studio then took 114 seconds
to prepare a fresh project locally. The desktop sync rule declined to
align the recordings. Only the leader's transcript contained the expected
"four". A second microphone had "For" and the third had no timed word
at that point. This is a useful example of why spelling and acoustic
alignment are separate questions.

Keep `extra/voices/89/Baseline.jive` unaligned. In a separate copy,
`Inferred.jive`, use the first pair of 10 ms voiced blocks near the
leader's count, following the [independent waveform check](sync-refinement.md#check-against-the-waveform).
The search used the same 32.230 to 32.730 s window on all three
microphones. Mark, Martin and Popey had initial rises at 32.450,
32.660 and 32.470 s. Martin had a second qualifying run at 32.710 s.
No release audio informed these provisional offsets.

The copy reopened with no cuts and the same trial convention as the
earlier study: start 120 s after the shared cue and finish 10 ms before
the shortest aligned track ends. These are not verified sync points
or programme bounds. Use this copy for sensitivity only.

## Local files and checks

Use the ignored directory below as a read-only snapshot. Create fresh
output elsewhere. The original study, listening exercises and answers
are not inputs to the matcher.

```sh
D="$PWD/renders/history-prep-k6B9yg6K"
(cd "$D" && sha256sum --quiet -c inputs.sha256 extra.sha256 inferred.sha256)
sha256sum --quiet -c "$D/extra/originals.sha256"
sha256sum --quiet -c renders/first-cut-sXGvAQEb/frozen.sha256
```

For episodes 68 to 85, `inventory.tsv` lists the groups and enclosures.
Each `voices/N/` directory contains three FLACs and `Baseline.jive`.
The releases are `published/LMPN.mp3` and `reference/LMPN.wav`.
The extra master is `control/LMP80.flac`. Episode 89 uses the same
voice and release paths under `extra/`. Never include `extra/preprocess/`
in a search for Studio inputs.

Sixteen original baselines have trial sync and programme bounds.
Nine have three matching count-in words, seven have one inferred cue.
Episodes 73 and 75 have neither a shared sync nor first-cut decisions.
These categories describe the [count-in evidence](passage-joins.md#individual-episodes),
not measured sync accuracy.

The separate `scoring/` directory holds the original decision and marker
files for the 16 aligned projects. Preparation copied and hashed those
files without interpreting their contents. After freezing the reference
maps for a group, check only that group's scores. For discovery:

```sh
(cd "$D" && grep -E '  scoring/(71|77|79|81)/' scoring.sha256 | sha256sum --quiet -c -)
```

To repeat the input checks on this workstation, run the private Go
probe from the repository root. It opens unedited projects and decodes
the reference WAVs, not the scores. The original 18 took 5.53 seconds
and peaked at 1,315,716 KiB with an empty executable search path.

```sh
go run "$D/_check/check.go" "$D"
go run "$D/_check/count89.go" "$D/extra/voices/89"
```

The private `prepare.sh` records the copy and decode steps for the original
18. It expects an empty destination beside the local MP3s. The separate
`control.py` compares the two versions of episode 80. Keep these scripts,
media, project files, manifests and individual results out of Git.
