# What the published edits tell us about the first cut

Keep the first cut experimental. **Studio shortened two of the 102 pauses
that we could identify as shorter in the releases. Neither reduction
matched within 50 ms.** Three more Studio pause cuts fell in passages that we
could not assess. Do not count them as mistakes. The releases tell us
what listeners heard, not which edit sounds better.

**The 102 reductions are not a count of manual edits.** Martin clarified
the workflow after the comparison. The editor cuts some pauses by hand,
sometimes to remove a hesitation. Audacity's Truncate Silence effect then
shortens silent gaps automatically on the rendered mix. Both steps can
affect the same gap. The source and release alone cannot separate them.
The counts below measure agreement with the finished audio, not how
often Studio reproduced a producer's decision.

The [follow-up trial](silence-truncation.md) compared the same scripted
mix before and after Truncate Silence. A pair from a production session
would isolate the effect on the show itself. Use the pre-effect mix and
aligned recordings to investigate manual cuts separately. Ask the
producer to identify hesitation removals rather than inferring them
from the remaining silence. Compare different gap lengths in context,
including handovers and music, before changing Studio's defaults.

Completed on 20 December 2026. The [frozen protocol](#frozen-protocol)
fixed the episode groups and acceptance tests. The experiment used the
[prepared recordings](#corpus-preparation-and-provenance) and the
[frozen draft](https://github.com/linuxmatters/jive-studio/blob/7c21ebeaf44cb925bf44ad2f92d5e4722b052f03/experiments/firstcut/README.md) at `7c21ebe`.
It changed neither Studio nor the recordings.

## Listen to the same passages

Run this historical protocol from [revision 7c21ebe](https://github.com/linuxmatters/jive-studio/tree/7c21ebe) in a disposable checkout. The automatic-draft command has been retired. The rest of this study describes the original checkout and private trial outputs.

From the repository root on the trial machine:

```sh
D=renders/history-PKt7PwiV
xdg-open "$PWD/$D/Listen.html"
mpv --no-config --no-video "$D"/listen/79-partial-{Original,Release,Studio}.wav
```

The local page has seven comparisons. Original mixes the aligned processed
microphones. Release uses the published MP3. Studio renders the archived
draft decisions. Compare timing, not loudness. The clips share surrounding
speech, not necessarily a duration.

- Start with the two 12-second continuous passages. The selection used
  matching runs near one third of the way through episodes 71 and 77,
  not Studio's candidates. Is there a change that the map missed?
- Compare a gap without a candidate, a kept pause and a wait flagged
  for review. Is a breath or reply part of the handover?
- In the partial match, listen to the next speaker's entry. Which
  spacing would you keep? In the unresolved example, can you identify
  the same sounds on both sides?

The page is an inspection aid, not a blind test. No listener assessed
these clips for this study. A browser check loaded all 21 WAVs. The
two-second flanks matched Studio at zero lag. On the releases, the
correlations ranged from 0.827 to 0.932 within 46 samples at 44.1 kHz.

## Frozen protocol

These were the qualification criteria and scoring conventions for this
comparison, not current Studio defaults or published accuracy claims.

### Attribution limits

With offset defined as source time minus release time:

| Observation | Supported inference | Do not infer |
| --- | --- | --- |
| Offset increases between reliable runs | Net time removed | That all removed material was a pause |
| Offset decreases | Net time added | That the new audio was a sting |
| Offset stays constant but the audio stops matching | Possible replacement or processing change | That everything survived |
| One voice disappears while another stays aligned | Possible loss of that contribution | Which control the editor used |
| Only one reliable side | Trim or unsupported interval | A bounded internal edit |

A cut followed by an insertion can cancel in the offset. Exclude programme
trims, music transitions and unresolved replacements from the primary
score. Use the full tracks to establish context before restricting the
score to the common programme. For a possible mute, require a distinct
audible source and continuing evidence from another microphone. Shared
sound, uncertain alignment, attenuation and masking remain unresolved.

### Qualification criteria

- At least 24 isolated speech deletions and 24 shortened pauses with
  known flanking speech, removing at least 250 ms each. Vary presenter,
  overlap, gain, delay and rate. Repeat through a lossy encode. Score
  each format separately, not as extra conversations.
- At least 30 minutes of retained conversation with natural handovers.
  Include stings, replacement audio, gradual timing changes, repeated
  phrases, overlapping replies, quiet speech, bleed, mutes and reduced
  gain. Report shorter edits and closely spaced changes separately.
- Require at least 95% precision and 90% recall in each positive class
  and format. Match one prediction to one true event with the correct
  flanking passages and net duration error at most 50 ms. Where speech
  edges are observable, require both within 100 ms. For silence, measure
  the reduction between the same sounds, not a guessed splice.
  Abstention on a known positive counts against recall.
- Require no confident shared cut on unchanged audio, a protected reply,
  or an isolated gain change, mute or music addition. A wrong presenter
  attribution rules out scoring that class. Withhold historical scores
  for any class that fails, without adjusting the criteria.
- Check the scripted episode 98 mix against known changes and both
  episode 80 encodings against each other. Neither provides labels for
  human preferences.

### Reserved episode groups

| Role | Episodes | Permitted use |
| --- | --- | --- |
| Development | 70, 80 | Establish feasibility, including the lossless comparison on 80 |
| Discovery | 71, 77, 79, 81 | Diagnose recurring differences after freezing reconstruction |
| Final comparison | 82, 83, 84, 85 | Compare the baseline and at most one frozen alternative once |
| Sync sensitivity | 68, 69, 72, 74, 76, 78 | Shift one microphone at a time by ±90 ms; report instability separately |
| No shared sync | 73, 75 | Check refusal of a shared score |
| Additional trial | 89 | After the final comparison, test the newly processed trio separately using inferred sync |

The split follows the [count-in evidence](passage-joins.md#individual-episodes).
The four final episodes were reserved for this comparison, not unseen
shows. No failed episode or window was to be replaced after scoring.
Episode 89 had no archived decisions. Its provisional sync came only from
the recordings, not the published mix. The frozen command generated its
decisions only after sealing the map.

### Independent scoring

The matcher had no access to candidate lists, Studio drafts or producer
answers. For each group, save and hash complete reference maps before
reading the corresponding scoring files. Do not revise a map after
scoring. Use half-open intervals on the aligned 22,050 Hz source clock:
add `OriginFrame - CueFrames[i]` to a microphone frame and `OriginFrame`
to a saved project cut. Do not add the origin to a `Draft` decision,
which already uses aligned frames.

Match one-to-one by flanking passage and event class. For speech, compare
both edges and surrounding words. For pauses, compare remaining duration.
A filler inside a removed conversation is not a successful passage cut.
Count confirmed matches, partial matches, reviews, kept candidates,
misses without candidates and cuts in demonstrably retained audio.
Report agreement per assessable Studio edit and coverage per recoverable
historical change, with numerators and denominators (no estimate for a
zero denominator). Report unknowns, excluded coverage and worst episodes.

Test at most one alternative only when the same miss occurs in at least
two discovery episodes. Use information available before publication.
Freeze the alternative before the final comparison. Reject damage to
protected speech or new cuts in confirmed retained passages. Report gains,
losses and extra prompts rather than retuning on the reserved group.

## What the measuring method could recover

A separate generator made known changes to processed episode 98 audio.
It varied gains, delays of 0, 80 and 160 ms and source rates of 32,
44.1 and 48 kHz. Each presenter had eight deletions with active edges.
The set included overlapping voices. The other positives shortened
natural pauses. The closest pair of isolated changes was 15.5 s apart.
The generator and scorer were fixed before qualification. The matcher
read the tracks and mix, not the edit recipe.

| Known change | Encoding | Correct / predicted | Correct / known | Result |
| --- | --- | ---: | ---: | --- |
| Shortened pause | Float WAV | 22/22 | 22/24 (91.7%) | Passed |
| Shortened pause | 96 kbit/s MP3 | 22/22 | 22/24 (91.7%) | Passed |
| Speech deletion | Float WAV | 19/19 | 19/24 (79.2%) | Failed |
| Speech deletion | 96 kbit/s MP3 | 19/19 | 19/24 (79.2%) | Failed |

We required 95% precision and 90% recall for each class and format.
An abstention counted against recall. Both formats missed the same
examples. These are two encodings, not two independent conversations.

- Each prediction could match one change, with net error at most 50 ms.
  All accepted reductions matched to the 8 kHz measurement sample.
  For pauses we required the same gap on both clocks, within 100 ms,
  and supporting sounds within 500 ms of each flank. The largest
  discrepancy at a flank was 105 ms. Both missed pauses had weak support.
- For speech we required both source and mix edges within 100 ms.
  The worst accepted edge error was 7.5 ms. Three misses had weak
  flanks and two had sound in the corresponding release gap. **We
  withheld all historical speech scores.** Good timing on selected
  successes does not compensate for poor recall.
- Neither format produced a shared cut in 30 unchanged minutes or
  10.5 minutes of challenges. These included mutes, reduced gain,
  quiet speech, bleed, repeated audio, music over speech, replacement,
  an insertion and a gradual 360 ms change over 120 s. We recovered
  the three-second insertion. No shared cut crossed the protected
  overlap. At least two microphones exceeded or reached -35 dBFS in
  88 of its 100 ten-millisecond blocks. That verifies simultaneous
  activity, not the meaning of a reply. The unchanged control also
  contained 16 short reply-like words such as "yes" that overlapped
  another timed word with sound on both microphones.
- A separate stress case recovered none of three changes of 80, 160
  and 240 ms or two changes separated by 300 ms. These were not part
  of the isolated positive counts.

The [scripted episode 98 master](episode-mix.md) was a harder check.
We located both one-second pause reductions and one 290 ms speech cut.
Four other changes remained unresolved, including the 127.2-second
telephone interruption. The timing step was correct there but one
flank was too weak. We missed an early 1.68-second cut before the first
supported run. Both music breaks added the expected time within one
48 kHz sample (3.150 and 3.170 s). The first and last matches were
8.66 and 1,937.85 s into the 1,944.11 s release. These are limits of
the evidence, not estimated intro or outro lengths.

For possible loss of one voice, we fitted gains jointly in 200 ms
windows, then omitted the target and checked the residual. We required
nearby evidence for that voice and a continuing second microphone.
Only one of two known mutes in the challenges produced a detection.
The scripted master also gave evidence for only the first of its two
mutes. One window straddled its start. We saw no such windows on the
eight main episodes. This does not establish that nobody was muted.
We did not score mutes, music type or replacements.

### Limits of the controls

All qualification fixtures reuse parts of one conversation. Known
pauses lasted 600 to 2,200 ms, stayed below -55 dBFS on every
microphone and had strong speech nearby. The reductions were 330 to
1,730 ms. The historical matcher accepted louder passages up to
about -42 dBFS and did not cap the bracket length.

As a check after scoring, only 36 of 102 historical brackets resembled
the controls on duration, reduction and the stored 10 ms levels inside
the bracket, excluding 30 ms at either end. Nine lasted over three
seconds. Twenty reductions lay outside the tested range. These checks
overlap and did not change the scores. **91.7% is not an estimate of
historical recall.** We do not know how many changes left no trace
that this method could measure.

## Where the first cut differed

Only `Draft` entries with `Action: apply` changed the audio. A full match
needed the same gap, the same class and a reduction within 50 ms. A
partial match means both versions shortened the gap by different
amounts. Review, keep and absent candidates are separate. No scored
pause in these two groups had only a marker or only a trial decision.

| Episode | Inferred reductions | Partial | Review | Keep | No candidate | Studio pause cuts unresolved | Speech cuts unscored |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| 71 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |
| 77 | 5 | 0 | 0 | 4 | 1 | 1 | 1 |
| 79 | 29 | 1 | 2 | 15 | 11 | 0 | 0 |
| 81 | 11 | 0 | 2 | 9 | 0 | 0 | 5 |
| **Discovery** | **45** | **1** | **4** | **28** | **12** | **1** | **6** |
| 82 | 19 | 1 | 1 | 8 | 9 | 2 | 2 |
| 83 | 27 | 0 | 0 | 12 | 15 | 0 | 0 |
| 84 | 4 | 0 | 0 | 4 | 0 | 0 | 1 |
| 85 | 7 | 0 | 1 | 5 | 1 | 0 | 0 |
| **Reserved** | **57** | **1** | **2** | **29** | **25** | **2** | **3** |

- Discovery: full coverage 0/45, agreement 0/1 assessable application.
  In 79, Studio removed 510 ms against an inferred 838.5 ms.
  The largest number without a full match was 29 in 79.
- Reserved: full coverage 0/57, agreement 0/1 assessable application.
  In 82, Studio removed 1,160 ms against 666.625 ms. Episode 83 had
  27 inferred changes and no pause cut. No episode other than 79 and
  82 had an assessable application. There is no coverage estimate for 71.
- Neither group had a confirmed Studio pause cut where elapsed time
  stayed unchanged. With three unresolved applications and only two
  assessable, this is weak evidence. Unchanged elapsed time does not
  prove unchanged content. An insertion can cancel a deletion.

In discovery the draft kept 28 of the 45 gaps. The full word gap failed
the sound or evidence check on 20, across 77, 79 and 81. Three failed
the check around the cut itself. Five fell within the usual range for
that speaker or handover. In the reserved set, the checks rejected
11 and 18 respectively. These are the rules' recorded reasons, not
diagnoses of what made a sound.

**36 of 37 gaps without a candidate spanned at most a second between
matched sounds.** The [pause rule](https://github.com/linuxmatters/jive-studio/blob/7c21ebeaf44cb925bf44ad2f92d5e4722b052f03/experiments/firstcut/pause.go)
only considers gaps over one second between timed words. Acoustic and
word boundaries are not interchangeable. A missing candidate does not
by itself indicate a transcription error.

### One alternative, tested once on the reserved episodes

In a private copy we allowed sound near a gap's edges. We still required
audible words on both sides, complete levels, eight comparable pauses
and the same duration test. The cut plus 150 ms on either side still
had to stay below -70 dBFS on every microphone. We did not change
the pauses used to estimate normal spacing.

The alternative passed a positive case with sound outside the margin.
It refused a timed word, simulated breaths, laughter and replies in
the protected area, missing levels and a missing flank. Neither new
cut touched timed words or levels at or above -70 dBFS at the saved
offsets or ±90 ms. This tests timing and levels, not semantic safety.

We froze the alternative after discovery. It added one unresolved cut
in 71 and one partial match in reserved episode 83. The latter removed
820 ms, **452.875 ms more** than the inferred change. No previous cut
or review prompt changed. It added no review prompts and no confirmed
cut in retained time. Coverage remained 0/45 and 0/57. Agreement was
0/1 and 0/2 respectively. Reject this change for lack of demonstrated
benefit. We did not retune it.

## Coverage and exclusions

Minutes refer to the aligned trial window. Unmatched means no direct
run of matching audio. Eligible includes those runs, supported gaps
and inferred changes, less exclusion guards. Unmatched and excluded
therefore overlap. A supported interval does not certify every voice.
Unknown candidates include keeps and reviews, not just applications.

| Episode | Window | Eligible | Excluded | Unmatched | Unknown pause candidates / total | Unresolved map events |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 71 | 32.10 | 28.41 | 3.69 | 8.91 | 54/54 | 58 |
| 77 | 33.20 | 30.77 | 2.44 | 5.85 | 52/57 | 113 |
| 79 | 34.62 | 31.59 | 3.02 | 6.87 | 45/64 | 59 |
| 81 | 34.16 | 31.20 | 2.95 | 6.72 | 28/48 | 72 |
| **Discovery** | **134.07** | **121.97** | **12.11** | **28.36** | **179/223** | **302** |
| 82 | 33.16 | 31.84 | 1.32 | 5.24 | 37/49 | 22 |
| 83 | 45.28 | 39.82 | 5.46 | 8.59 | 62/76 | 218 |
| 84 | 41.54 | 39.85 | 1.69 | 6.12 | 56/65 | 25 |
| 85 | 34.75 | 25.36 | 9.40 | 13.02 | 42/51 | 98 |
| **Reserved** | **154.73** | **136.88** | **17.86** | **32.97** | **197/241** | **363** |

Eligible time covered 91.0% of discovery and 88.5% of reserved windows.
Episode 85 lost the most time. Episode 83 had the most unresolved
events, including 67 weak flanks and 65 handovers. Unresolved events
are gaps in evidence, not a count of edits.

We also excluded 31 and 30 possible speech cuts, six and one net
insertions, one ambiguous pause in each group and one pause outside
the discovery window. Eleven discovery and two reserved pause decisions
lay outside the common window. We counted 74 and 94 desktop pause
markers. The fixed-duration control proposed 12 and 11 applications.
Neither markers nor control proposals counted as draft edits.

## Sync sensitivity, not additional scores

We translated the independent microphone anchors by 720 samples at
8 kHz. We moved one cue at a time by the opposite 1,985 frames at
22,050 Hz, about 90 ms. We rebuilt the runs, checked the flanks again
and regenerated each shifted draft. We did not search for better cues
in the release. The perturbations reuse the original anchor search,
not six new searches of the summed signal.

Stable means exactly one corresponding bracket in each shifted map,
both flanks within 120 ms of their original cue-relative positions,
reduction within 50 ms and the same decision category. New events
can appear even when every original one survives.

| Episode | At saved cues | Range across six shifts | Stable original events | Stable outcomes |
| --- | ---: | ---: | ---: | --- |
| 68 | 0 | 0 | 0 | No estimate |
| 69 | 3 | 1 to 3 | 1 | 1 keep |
| 72 | 20 | 21 to 26 | 20 | 2 keep, 18 absent |
| 74 | 28 | 26 to 31 | 21 | 1 partial, 6 keep, 1 marker only, 13 absent |
| 76 | 5 | 5 to 7 | 5 | 1 partial, 4 keep |
| 78 | 7 | 5 to 6 | 3 | 1 partial, 2 keep |

The three stable partial applications removed 467.5 ms less in 74,
330 ms more in 76 and 253.125 ms more in 78 at the saved cues.
Another application in 78 was unresolved. Episodes 73 and 75 had
no shared sync. The matcher refused both and wrote no maps.

**Episode 89 is unscored.** After the main comparison we used the
[provisional count-in](#a-separate-check-on-episode-89)
rather than the unaligned baseline. We sealed seven maps before running
the original first-cut command on fresh local copies. Six changes at
the saved cues became six to ten under perturbation. Five keeps survived
all shifts. The apparent match at the saved cues differed by only
14.375 ms, but became a keep in two runs. Neither that apparent match
nor the additional events enter the main results.

## How the experiment worked

1. Develop only on 70 and 80. Decode the three processed FLACs and
   the reference with Studio's decoder. Use SoXR for rate conversion.
   Add `OriginFrame - CueFrames[i]` to microphone positions. Use
   half-open intervals. Ignore transcripts during reconstruction.
2. Search at 8 kHz. Compare short patterns of changes in four energy
   bands from summed voices against pairs of spectral peaks from
   individual microphones. Count release seconds with at least one
   waveform correlation of 0.75. The sum and individual methods reached
   1,155 and 1,646 seconds in 70, then 1,828 and 2,257 in 80.
   This measures density, not correctness. Use both sets of anchors.
3. Keep competing offsets. Test 40 ms windows every 20 ms near
   anchors. Require correlation of 0.72 and separation of 0.07 from
   a competing peak more than 10 ms away. Form ordered runs with
   nearby support. A change in source minus release time measures net
   removal, not necessarily a single edit.
4. Check both flanks separately at the release rate. Refine a 60 ms
   window within ±1 ms, then approach the join in 5 ms steps using
   20 ms windows. Save the last supported source edge, first recovery,
   release positions, microphone indices, strengths and uncertainty.
   A splice inside a pause can move anywhere in the remaining gap.
   The stored midpoint is a convention, not an observed boundary.
5. Withhold conflicting evidence, weak flanks, possible gradual changes,
   suspect handovers and unexplained release sound. For example, in
   80 the most common difference between two microphones was 110 ms.
   We excluded handovers with a repeated offset above 35 ms rather
   than correcting sync from the mix. The local slope check cannot
   rule out every drift or replacement. The two encodings of 80 gave
   identical flanks and reductions for four pauses and 13 possible
   cuts, but 67 unresolved events on MP3 versus 65 on FLAC.
6. Require 250 ms removal for the comparison. Intersect the trial
   bounds with the outer matched runs. Guard excluded events by 100 ms.
   Count a retained gap only with both flanks within three seconds
   of each other, no conflicting evidence and at most 50 ms spread
   in their offsets. Match one draft cut to one change between the
   same sounds, allowing 100 ms at the edges. Compare remaining
   duration, not a guessed splice. Draft frames already include the
   display origin. Only saved project cuts need the origin added.

Mapping took 8.77 to 12.47 seconds per main episode with four concurrent
jobs. The largest process peaked at 3,056,848 KiB. These times exclude
preparation, transcription, scoring and rendering. They do not measure
editing time saved.

## Private evidence and checks

The disposable Go code, fixtures, individual decisions, maps, checksums
and listening clips remain under the ignored directory below. The
matcher read only track filenames and sync from the projects. We froze
the method before qualification and the comparison rules before discovery.
For each group, `stage.sh` wrote and hashed every map before checking
that group's archived scores. The last four matched episodes ran once.
They were reserved for this comparison, not previously unseen shows.

| Manifest | SHA-256 prefix |
| --- | --- |
| Matcher and qualification inputs | `6ebbad01cdaabc61` |
| Comparison rules and executables | `93f87e35b5d349f2` |
| Discovery maps | `8d0d5663f6f46564` |
| Alternative before reserved run | `945042aa2c910971` |
| Reserved maps | `2b4a0663e36f3d1d` |
| Sensitivity maps | `eadccf84e9347745` |
| Separate episode 89 maps | `06c269b5eb654c6f` |

Inspect the evidence without rerunning the held-out comparison:

```sh
D=renders/history-PKt7PwiV
P=renders/history-prep-k6B9yg6K
(cd "$P" && sha256sum --quiet -c inputs.sha256 extra.sha256 inferred.sha256)
sha256sum --quiet -c "$P/extra/originals.sha256" renders/first-cut-sXGvAQEb/frozen.sha256
sha256sum --quiet -c "$D"/*.sha256 "$D/_qual/frozen.sha256"
python3 "$D/_qual/score.py" | cmp - "$D/qualification.json"
python3 "$D/scripted.py"
python3 "$D/report.py"
python3 "$D/limits.py"
go test -count=1 ./experiments/firstcut "./$D/_variant"
```

`qualify.sh` records the control run. `stage.sh` takes a group
(`discovery`, `reserved`, `sensitivity` or `extra`) and a phase
(`map` before `compare`). `alternative.sh` compares the separate rule
on sealed discovery and reserved maps. The private `_qual/README.md`
and `_compare/README.md` give the fixture and counting details.
All prepared input hashes and the frozen first-cut hashes matched
again after the study.

## Corpus preparation and provenance

20 December 2026. We have **19 sets of presenter recordings and published
mixes**. Together the releases contain 10 hours 57 minutes of audio.
Use the published MP3 for every comparison. Episode 80 also has a matching
lossless mix for measuring the effect of encoding.

The corpus was prepared before the comparison.
Matching filenames and durations do not prove
that the original editor used these exact versions of the recordings.

### What is ready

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

### Why keep two copies of episode 80?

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

### Background to the method

- [Ramona and Peeters, DAFx 2011, sections 4 and 5](https://www.dafx.de/paper-archive/2011/Papers/94_e.pdf)
  used runs of fingerprint matches at different offsets to find insertions
  and deletions in broadcast music. Their five-second minimum run can hide
  closely spaced changes in speech.
- [Six and Leman, 2015](https://0110.be/files/publications/2015/2015.synchronized-recording.author.pdf)
  refined coarse fingerprint matches with cross-covariance. Accurate
  synchronisation within a run does not locate a splice in silence.
- [Chang and colleagues, 2022](https://www.mdpi.com/2076-3417/12/8/3783)
  allowed unmatched frames in short, simulated speech edits. They excluded
  frames within 100 ms of edits from scoring. Partial alignment was of
  interest where simpler methods force unrelated phrases together.
- [Barchiesi and Reiss, Reverse Engineering of a Mix](https://joshreiss.github.io/documents/2010/BarchiesiReiss-ReverseEngineeringofaMix.pdf)
  estimated source gains jointly. Similar signals can give more than one
  solution. An undetectable contribution does not prove a mute.
- [WhisperX](https://arxiv.org/abs/2303.00747) uses voice activity to
  select speech. Transcript comparison cannot measure changes in every
  skipped interval. Our [earlier comparison](first-cut.md#what-recognition-can-and-cannot-verify)
  also found recognition differences in unchanged audio.

None establishes the accuracy of reconstructing a whole multi-presenter
episode. The [frozen protocol](#frozen-protocol) separates known edits,
inferred changes and the producer's listening judgement.

### A separate check on episode 89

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

### Local files and checks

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
