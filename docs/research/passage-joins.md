# Shared passage cuts

20 December 2026. Use an 11-frame fade on each side of a shared cut,
about half a millisecond per side. Keep the exact selection. Across
16 aligned episodes the mix's 95th-percentile jump fell by 91.7%.
The largest nearby step got worse on 26 of 1,920 trials.
The fade cannot fix a misplaced word or protect a reply inside the cut.

## Frozen comparison

Baseline `dbd16e0` spliced the retained frames directly. We reserved
all 18 other complete processed trios (68 to 85, excluding `LMP-81s-*`)
before choosing parameters. Use only 98 to choose the method. Run the
[comparison](https://github.com/linuxmatters/jive-studio/blob/1c1f65216fc3c416553fc671db673fecad11982b/experiments/guigui/joins_test.go) once on the reserved
recordings. Count each episode once. Do not use a finished mix or guess
which passage a producer intended to remove.

Decode all three full recordings to 22,050 Hz mono as in the desktop.
Delay each microphone by the difference between the latest cue frame
and its own cue frame. Use the existing count-in evidence, not a search
for offsets that improve joins. Keep 73 and 75 separate as unaligned
stress tests. Neither opening supplied a complete count.

### Select the cuts

Use disjoint 441-frame blocks. Mark a microphone active at a root mean
square of 582 or more in signed 16-bit sample units. Use runs of
identical active microphones. Begin at 120 seconds and leave the last
second clear. Take up to 24 candidates per class in time order, at the
midpoints of equal bins in the candidate list, rounding indices down.

- Pause: at least 35 inactive blocks. Keep ten at either end.
- Short reply: 5 to 30 blocks on one microphone. The previous active
  block was on a different single microphone at most 50 blocks earlier.
- Break: 15 to 100 blocks on one microphone, followed by 8 to 50 inactive
  blocks and the same microphone alone. This tests a stop and restart,
  not a judgement that the first attempt was a mistake.
- Overlap: at least five blocks with the same two or three active mics.
- Loud edges: remove 16 blocks when the first removed and first retained
  blocks both contain an absolute sample above 8,192 on any microphone.

Also use both possible false starts on the original episode 98 review
clock. There are no verified false-start labels on the other episodes.
These are stress cases, not five estimates of editorial accuracy.
Different trials can cover some of the same audio.

### Compare identical selections

For each cut, test a direct splice and linear ramps on the 11, 22 or 44
retained frames on each side. At distance `i` from the nearest join
(first retained frame is zero), multiply every voice by
`min(1, (i+1)/(width+1))`. Do not combine the two sides, zero a frame
or fade at a one-sided trim. Compare a search up to 110 frames either
way per edge for the least total squared signal across microphones in
the 22 retained frames beside it. Prefer the smallest shift, then the
earlier edge. Score this alternative but reject any moved edge.

Record the absolute jump at the join, the largest adjacent step within
44 frames either side, mean square over 220 frames per side and samples
outside full scale. Measure both sides on the same scale, 32,768 per
mic and the greater of 32,768 or the episode's absolute peak sum for
the mix. Use the nearest-rank 95th percentile (p95).

Choose 11 frames from episode 98. It was the shortest ramp that cut
the mix p95 jump by at least 90%. The wider ramps lowered the jump
further but attenuated more audio. The 11-frame ramp reduced the local
maximum step on 72 of 122 trials and increased it on none.

Adopt only if the mix p95 jump falls by at least 90% on each aligned
episode, no individual jump increases, and the pooled p95 local step
does not rise on any microphone or the mix. Reject mean energy loss
above 5% of the pooled original on any channel, any new clipping,
changed selection or length, lost or leaked frames, or failed clock,
preview or restoration checks. Report individual regressions even if
the pooled checks pass. Do not retune on the reserved results.

## What changed on the reserved recordings

The 54 tracks totalled 34.12 hours. The 16 aligned episodes supplied
1,920 trials, 384 per class. Two intervals qualified as both a short
reply and a break, one each in 80 and 81. That makes 1,918 distinct
selections. We kept the original class weights. The recordings, not
the cuts, are the independent units.

| Mix method | p95 jump | p95 local step | Mean square | Larger jumps | Larger local steps | Worst step increase |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Direct | 0.23273 | 0.26811 | 0.004828 | 0 | 0 | 0 |
| 11 frames | 0.01939 | 0.15555 | 0.004670 | 0 | 26 | 0.00507 |
| 22 frames | 0.01012 | 0.13871 | 0.004519 | 0 | 19 | 0.00808 |
| 44 frames | 0.00517 | 0.11003 | 0.004199 | 0 | 15 | 0.00522 |
| Quiet search | 0.08611 | 0.14888 | 0.004517 | 402 | 344 | 0.17829 |

The 11-frame ramp reduces the jump to one twelfth by construction.
The less obvious result is that the largest nearby step also fell on
1,176 trials. It stayed the same on 718. The worst increase was a loud
edge in episode 68, from 0.02216 to 0.02723. A smaller jump is not
proof of a click-free edit. The wider ramps reduced mean square by
6.40% and 13.02%. The quiet search moved 1,838 selections and changed
the duration of 1,832. Its worst jump increase was 0.14030.

| Channel | p95 jump, direct to 11 | p95 local step, direct to 11 | Mean square loss | Largest loss on one cut | Same jump | Larger local steps | Worst step increase |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| Mark | 0.14563 to 0.01214 | 0.19818 to 0.09848 | 3.22% | 0.006115 | 1,099 | 14 | 0.00730 |
| Martin | 0.18832 to 0.01569 | 0.22900 to 0.09515 | 3.51% | 0.007613 | 977 | 14 | 0.00226 |
| Popey | 0.20392 to 0.01699 | 0.26486 to 0.12253 | 3.21% | 0.006280 | 696 | 18 | 0.00714 |
| Mix | 0.23273 to 0.01939 | 0.26811 to 0.15555 | 3.27% | 0.003482 | 106 | 26 | 0.00507 |

Largest loss is the absolute change in mean square. No measured channel
or method exceeded full scale, including on the two unaligned episodes.
This checks sample clipping at the playback gain, not inter-sample peaks
or clipping already in a recording. Of the 106 unchanged mix jumps,
85 also had identical local steps and mean square. The other 21 changed
nearby samples even though the jump was already zero.

For comparison, these are the rejected alternatives on each microphone.
The quiet search can change which sound contributes to the energy window.
Loss here does not imply deleted speech.

| Mic | Method | p95 jump | p95 local step | Mean square loss | Larger jumps | Worst jump increase |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| Mark | 22 frames | 0.00633 | 0.08997 | 6.41% | 0 | 0 |
| Mark | 44 frames | 0.00324 | 0.07080 | 13.37% | 0 | 0 |
| Mark | Quiet search | 0.06195 | 0.10245 | 7.51% | 240 | 0.20016 |
| Martin | 22 frames | 0.00819 | 0.08719 | 6.56% | 0 | 0 |
| Martin | 44 frames | 0.00418 | 0.06806 | 13.02% | 0 | 0 |
| Martin | Quiet search | 0.07431 | 0.10406 | 4.83% | 283 | 0.18262 |
| Popey | 22 frames | 0.00887 | 0.11493 | 6.40% | 0 | 0 |
| Popey | 44 frames | 0.00453 | 0.08499 | 12.89% | 0 | 0 |
| Popey | Quiet search | 0.08942 | 0.13559 | 7.74% | 382 | 0.19482 |

### Individual episodes

The first three numbers after the episode are source cues in ms.
We reused the [opening excerpts](sync-refinement.md#limits). Take the
last count with at least 700 ms between number starts and one distinct
rise into voicing per microphone within 500 ms of the leader's "four".
Nine had matching words on every track. Seven needed a sound cue for
one missing word. These approximate alignments do not establish sync
accuracy. Repeated counts differed by up to 90 ms.

The last four columns show mix p95 before and after, unchanged jumps
and increased local steps. Each row has 24 trials in each of five
classes. The two missing counts use zero delay, not verified sync.
Those 240 trials include one duplicate in 75. They gave a separate
mix p95 jump of 0.16805 to 0.01400. They did not determine adoption.

| Episode | Mark | Martin | Popey | Count | Trials | Direct | 11 frames | Same | Worse |
| --- | ---: | ---: | ---: | --- | ---: | ---: | ---: | ---: | ---: |
| 68 | 26710 | 26830 | 26730 | inferred | 120 | 0.2536 | 0.0211 | 11 | 5 |
| 69 | 27940 | 27690 | 27860 | inferred | 120 | 0.2648 | 0.0221 | 10 | 1 |
| 70 | 20670 | 20510 | 20690 | matched | 120 | 0.1958 | 0.0163 | 4 | 2 |
| 71 | 16650 | 16740 | 17120 | matched | 120 | 0.2020 | 0.0168 | 4 | 2 |
| 72 | 17150 | 17010 | 17280 | inferred | 120 | 0.2232 | 0.0186 | 4 | 1 |
| 73 | 0 | 0 | 0 | missing | 120 | 0.1664 | 0.0139 | 7 | 0 |
| 74 | 37290 | 37280 | 37390 | inferred | 120 | 0.1475 | 0.0123 | 10 | 0 |
| 75 | 0 | 0 | 0 | missing | 120 | 0.2050 | 0.0171 | 7 | 3 |
| 76 | 39790 | 39570 | 39680 | inferred | 120 | 0.2306 | 0.0192 | 3 | 0 |
| 77 | 29880 | 29970 | 29790 | matched | 120 | 0.2478 | 0.0206 | 2 | 2 |
| 78 | 32970 | 33020 | 32930 | inferred | 120 | 0.2731 | 0.0228 | 7 | 1 |
| 79 | 28840 | 28720 | 28710 | matched | 120 | 0.1833 | 0.0153 | 9 | 4 |
| 80 | 13420 | 13360 | 13470 | inferred | 120 | 0.2643 | 0.0220 | 9 | 2 |
| 81 | 54000 | 53840 | 53960 | matched | 120 | 0.2108 | 0.0176 | 11 | 1 |
| 82 | 15450 | 15410 | 15400 | matched | 120 | 0.2080 | 0.0173 | 6 | 3 |
| 83 | 20290 | 20210 | 20220 | matched | 120 | 0.2506 | 0.0209 | 7 | 0 |
| 84 | 15530 | 15620 | 15660 | matched | 120 | 0.2094 | 0.0174 | 8 | 1 |
| 85 | 19960 | 19990 | 20070 | matched | 120 | 0.1743 | 0.0145 | 1 | 1 |

## What the editor kept

A waveform selection of frames `[52001, 55223)` used to reopen as
`[51994, 55213)`. A single frame could disappear from the decision
entirely. Reselecting a rounded cut could save it twice. Rounding the
cue, track offset and word separately also shifted unchanged speech
by one frame. On the four-second control, playback added 23 silent
frames at the end.

The [session](../../internal/review/session.go) now stores source cues,
programme limits and sync-relative cuts in playback frames. It adds
padding to each source word after converting its timestamp. Playback
ends at the last decoded frame. The [loader](../../internal/review/cache.go)
reads earlier millisecond decisions with the old rounding rule for delays.
Opening does not rewrite the file. A subsequent save writes the frame
format, which needs the new build. A copy of the producer's saved session
kept its delays, bounds and cuts through Restore, Undo and reopening.
No original session or recording changed.

The independent check enumerated retained source frames rather than
calling the player's time conversion to derive its answers. At each
gap in those indices it applied the nearer ramp. It checked the following:

- Two generated 48 and 44.1 kHz tracks, with cues at 1.2 and 2.1 s:
  57 states, 5,757,360 stereo frames, 11,514,720 microphone samples,
  627 word and audibility checks, 1,154 seeks and 52,428 cached peak
  blocks. All matched. Previously 48 of 90 bars in the common control
  included a neighbouring peak. All 310 partial bars now matched.
- Single-frame cuts, adjacent and overlapping cuts, cuts before sync,
  selective restore, undo, redo, removing and replacing sync, changing
  the leading microphone and reopening without inference. A cue at
  frame 46,297 stayed there instead of moving to 46,305. A cue on the
  last frame also reopened correctly.
- Episode 98 on a temporary copy: 44 two-sided previews (3,358,460
  frames), four one-sided previews (110,944 frames) and 132 seeks.
  Preview bytes matched full playback. Six programme runs matched
  11,964,198 independently calculated stereo frames, including all 396
  ramped frames. Checks included pause and resume, a repeated selection,
  a 217 ms cue change, a cut of nearly 25 minutes, restoring the first
  cut, bounds inside cuts and reopening. A test driver pulled the
  Ebitengine player stream without starting a window or audio device.
- A generated mute split a ramp and restored the other voice to full
  gain too early. The [mixer](https://github.com/linuxmatters/jive-studio/blob/1c1f65216fc3c416553fc671db673fecad11982b/experiments/guigui/playback.go)
  now follows consecutive source frames across mute changes. One- and
  seven-frame gaps between cuts passed with and without the mute.
  This fix did not change the isolated-cut method. We repeated the
  development comparison with identical numbers, not the reserved run.

### Speech with known positions

The [scripted pair](prepared-pair.md) supplies an abandoned sentence,
a reply and a retry. Removing frames `[910665, 969354)` removed 51,893
nonzero Moss samples and none from Fern. All 46,487 nonzero reply
samples and 78,856 retry samples survived unchanged.

A second control placed the synthetic words "will go" inside
`[66150, 92610)`. The other presenter said "really" across the left
edge, "yes" inside the cut, "well" across the right edge and "no"
later. We counted nonzero decoded frames in known word regions, not
linguistic errors. Lost means removed outside the reference interval.
Leaked means retained inside it.

| Selection | Fern lost | Fern leaked | Moss lost | Moss leaked |
| --- | ---: | ---: | ---: | ---: |
| Correct text or exact waveform despite late text | 0 | 0 | 0 | 0 |
| Text 120 ms early | 2,428 | 2,423 | 2,646 | 2,646 |
| Text 120 ms late | 1,978 | 2,427 | 2,644 | 2,645 |

The intended cut removed 14,528 Fern frames. A shared cut also removed
17,684 Moss frames inside it, including all 8,954 frames of "yes".
That is a conflict, not a timing error. All 7,932 frames of "no" survived.
Delete stopped for timed, unselected speech. Untimed speech did not
trigger the warning. A waveform selection explicitly includes all voices.

Moving the waveform edges nine frames inward on the left and eight
on the right previously lost 17 extra nonzero samples. Moving them
outward leaked 17. Both now match the exact request. Across seven
cases and reopening, each isolated channel and the mix matched the
reference for 740,880 frames per stream. The 11-frame ramp attenuated
22 nonzero Moss samples on the exact cut and zeroed none. No real
episode had equivalent speech labels.

## Cost on episode 98

Five alternating pairs of fresh Linux processes used the full recordings
and a seven-minute programme starting at 133.200 s. Each made the same
ten cuts: three pauses, two repetitions, one overlap and four fixed
waveform ranges. Playback retained 9,125,832 frames (413.87 s).
The table shows medians with minimum and maximum in parentheses.

| Measure | Direct, dbd16e0 | Current |
| --- | ---: | ---: |
| Select, save and read first 1,024 preview frames, 50 edits (ms) | 88.57 (87.67 to 93.84) | 90.11 (89.22 to 92.83) |
| Render programme, wall time (ms) | 64.95 (63.60 to 66.78) | 48.65 (48.06 to 49.34) |
| Render programme, process CPU (ms) | 64.82 (63.51 to 66.63) | 48.49 (47.96 to 48.90) |
| Reopen with cached analysis (ms) | 1,093 (1,053 to 1,123) | 1,095 (1,076 to 1,135) |
| Peak editor resident memory (MiB) | 609.11 (608.11 to 609.50) | 608.33 (608.21 to 610.17) |

The mixer now looks up a retained interval once per read or interval
change rather than once per frame. The comparison includes the clock
fixes, not just the ramp. The preview timing excludes physical audio
and screen refresh. Memory excludes FFmpeg child processes. None of
these measurements estimates a producer's active editing time.

## Reproduce

Run this historical protocol from [revision 363f5ee](https://github.com/linuxmatters/jive-studio/tree/363f5ee) in a disposable checkout. The current tagged restart and join checks are in `internal/desktop`.

Use the development shell with cached Go dependencies. The synthetic
pair needs the eSpeak NG library and headers available to `pkg-config`
as `espeak-ng`. The original study used Go 1.27.5 and FFmpeg 9.0.2 on
Linux x86-64. The study now uses Statigo for decoding and conversion.
On Linux x86-64 all 2,440 episode 98 comparison rows matched the original
study byte for byte, including both channels at the 11-frame joins.
The [pair study](prepared-pair.md#reproduce-the-recordings) records the
generated recordings and cue positions. From the repository root, the
following runs the regression tests,
the scripted pair and development episode without a window, playback
device or recogniser. The optional study binary reads cue rows on
standard input and the processed FLACs from its working directory.

```sh
set -eu
umask 077
export GOPROXY=off GOTOOLCHAIN=local
unset DISPLAY WAYLAND_DISPLAY
mkdir -p renders
work=$(mktemp -d "$PWD/renders/joins-XXXXXXXX")
go test ./internal/review
go -C experiments/guigui test .
go -C experiments/guigui test -c -tags joinstudy -o "$work/compare" .
go run -tags espeak experiments/transcription/pair.go "$work/pair" >"$work/turns.tsv"
(cd "$work/pair" && "$work/compare" -test.run '^TestScriptedRestart$' -test.v)
printf '98 64600 64590 64520 original\n' >"$work/dev"
(cd testdata && "$work/compare" -test.run '^TestJoinStudy$' -test.v \
    <"$work/dev" >"$work/dev.log")
```

For a replication of the reserved comparison, use one pass on the
fixed cue table. Do not reuse these episodes to validate a new choice
of parameters. The original run used a frozen binary and a Linux
socket filter. The study now takes the same inputs via stdin and the
working directory. Neither path uses a network service. The two
episode 98 restart times came from the original markers. Their
microphone delays in the study use the difference of cue frames, not
a rounded millisecond delay.

```sh
awk '$1=="|" && $2 ~ /^[0-9][0-9]$/ && $12==120 {print $2,$4,$6,$8,$10}' \
    docs/research/passage-joins.md >"$work/cues"
test "$(wc -l <"$work/cues")" -eq 18
(cd ../jive-vocals/testdata/corpus-0.6.1/out &&
    "$work/compare" -test.run '^TestJoinStudy$' -test.v \
    <"$work/cues" >"$work/held.log")
```

Each `join` row contains episode, class, start, exclusive end, width
(0 direct, -1 search), channel (0 to 2 in table order, 3 mix), left
and right shifts in frames, jump, local step, mean square and out-of-range
count. Group on episode, class and both edges to compare like with like.
The study also checks both stereo channels against the expected samples
for each selected 11-frame join. On headless Linux a clipboard warning
does not affect the stream comparisons.

For example, summarise the aligned mix from the raw log without decoding
again. The quantile uses the same nearest-rank definition as the tables.

```sh
python3 - "$work/held.log" <<'PY'
import collections, math, statistics, sys
methods = collections.defaultdict(list)
for line in open(sys.argv[1]):
    f = line.split()
    if f[0] == 'join' and f[1] not in ('73', '75') and f[6] == '3':
        methods[int(f[5])].append(tuple(map(float, f[9:13])))
for width, rows in methods.items():
    jump, step, energy, clips = zip(*rows)
    index = math.ceil(.95 * len(rows)) - 1
    print(width, len(rows), sorted(jump)[index], sorted(step)[index],
          statistics.mean(energy), sum(clips))
PY
```

The more extensive development checks used private Go overlays, not
dependencies of the desktop. These commands require the original local
`renders/joins` directory, cached baseline and socket filter. They do
not score the reserved recordings.

```sh
bash renders/joins/clock/run.sh
bash renders/joins/truth/run.sh
EXACT=1 bash renders/joins/preview/run.sh ramps
bash renders/joins/perf/run.sh baseline
bash renders/joins/perf/run.sh candidate
```

## What still needs listening

Compare direct and ramped joins in context, especially loud edges where
the nearby step grew. Check for clicks, weakened consonants and clipped
replies. Judge the selected passage separately from the join. No one
scored naturalness, editorial intent or active editing time in this trial.
