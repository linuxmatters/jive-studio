# Does the next speaker change how long a pause should be?

Distinguish a handover from a pause within one speaker's turn.
In all 17 Linux Matters programmes, the median gap was longer when
someone else spoke next. Separating the two improved predictions of
usual timing. Adding presenter identity or automatic punctuation did
not improve the average prediction.

**Use this distinction to describe a pause, not to authorise a cut.**
At the same review count, the two-group rule found no more historical
reductions than taking the longest gaps first. Neither the recordings
nor the releases tell us which version sounds most natural.

## Listen before looking at the results

The first page asks which pauses to shorten. Its eight original clips
take 48 seconds. The second asks how much time to leave. It has
six other passages, each with three versions in shuffled order. Playing
all 18 takes 2 minutes 7 seconds. Choose which sounds natural and whether
any version changes the speaker's apparent meaning or tone.

Download `jive-selection-answers.json` and `jive-timing-answers.json`
from their respective pages before reloading or closing. Neither page
sends anything.

```sh
D=renders/timing-pfQTVKWW
xdg-open "$PWD/$D/selection/Listen.html"
xdg-open "$PWD/$D/Listen.html"
```

## How long are pauses in these recordings?

We reused the [simple detector](processed-pauses.md) without changing
its levels or gap boundaries. All 51 inputs came from Jive Vocals.
We analysed the 17 unedited programme windows, not the arranged master
or the [artificial stress tests](adaptive-pauses.md).

| Inferred context | Gaps | Median | Upper quartile |
| --- | ---: | ---: | ---: |
| Same speaker continues | 8,425 | 410 ms | 580 ms |
| A different speaker takes over | 599 | 560 ms | 910 ms |

These are quiet runs of at least 200 ms, not all conversational pauses.
We did not measure interruptions or speech without a gap. Longer
handovers can include breaks between topics. The numbers describe
these programmes, not recommended durations.

Of 10,890 runs, we set aside 102 waits over three seconds and eight
at programme edges. We could not identify a supported speaker on both
sides of 1,434 runs. Another 125 had competing speakers and 197 had
a timed word in the middle. We left all these cases unclassified.

To identify each speaker, we looked for the closest word boundary
within 300 ms of that end of the gap. We required three active 10 ms
blocks overlapping the word within 400 ms on the speech side. We used
each microphone's existing calculated threshold. A competing speaker
within 100 ms of the nearest distance made the result ambiguous.
We checked for words more than 150 ms inside either end, or at the
midpoint for gaps of 300 ms or less. These are estimates, not human
turn labels.

## Does context predict the next part of the programme?

We estimated the upper quartile from the first half of each programme
and tested it on the second half. Only the timing estimates used this
split. Audio thresholds and automatic transcripts already covered the
whole recording. No new model ran.

Each rule needed eight examples per group. All four could predict
3,668 of 4,554 classified gaps in the second halves, including 262
handovers. We used the same gaps for all four rows. Lower scores are
better. The score charges 0.75 ms for each millisecond below the
observed duration and 0.25 ms for each above it. This tests a 75th
percentile estimate, not accuracy to the nearest millisecond.

| Grouping | Mean score, all gaps | Mean score, handovers | Handovers at or below estimate |
| --- | ---: | ---: | ---: |
| Whole programme | 90.55 | 208.28 | 56.9% |
| Same speaker or handover | 87.95 | 178.48 | 74.0% |
| Separate continuing presenters, pool handovers | 88.65 | 178.48 | 74.0% |
| Also split continuing presenters by sentence ending | 89.50 | 178.48 | 74.0% |

The two-group rule improved the programme score in 12 cases, tied
in one and did worse in four. Giving each programme equal weight
also favoured two groups. The advantage remained when we omitted
any one programme. As a further check, dropping the two more detailed
rules let us compare 4,535 gaps. The score still fell from 90.83 to
88.84. The extra 19 handovers in episode 85 lacked enough examples
in its first half.

## Does unusual timing identify edits?

We started with the earlier 2,611 mix proposals that passed the word
check using the 500 ms control. We could classify 2,224. For each gap
we calculated quartiles from the other gaps in its group across the
programme. We selected gaps above the upper quartile plus 1.5 times
the interquartile range. This tests unusual length, not final timing.

Across all shows, one programme-wide rule selected 116 handovers.
Separate timing for handovers selected 31. Across the eight shows with
[historical comparisons](historical-edits.md), we checked 1,026
classified proposals. Each comparison uses the original proposal
to locate the gap, not a newly rendered splice.

| Selection on eight shows | Selected | Shorter in release | Timing unchanged | Unknown |
| --- | ---: | ---: | ---: | ---: |
| Whole programme | 213 | 48 | 40 | 125 |
| Same speaker or handover | 184 | 43 | 48 | 93 |
| Longest first, same count per show as row above | 184 | 43 | 28 | 113 |
| Separate continuing presenters | 183 | 43 | 48 | 92 |
| Also split by sentence ending | 183 | 43 | 61 | 79 |

The two lists of 184 shared 140 proposals. The 44 unique to the
context rule were all pauses within turns. The 44 unique to the
longest-first list were all handovers. Each set contained seven
inferred reductions. The context rule found five fewer reductions
on episodes 71, 77, 79 and 81, then five more on 82 to 85. We cannot
rank quality from the unchanged counts. The two lists have different
numbers of unresolved passages.

After scoring, we paired the disagreements within each episode by
closest length, excluding microphone warnings and overlapping clips.
We took the two closest pairs from each group of four episodes.
The gaps in each pair differ by only 10 to 50 ms. This gives the
first listening page a direct comparison without selecting on the
release outcome. Seven of its eight examples were unresolved in the
maps.

The historical maps also resolve speaker changes less often. Of the
150 classified handover proposals, 94 were unresolved, compared with
238 of 876 within turns. The matcher rejects some changes between
microphones when their timing is uncertain. The release combines
manual editing and automatic truncation. Neither a missing match
nor unchanged timing tells us what a producer wanted.

## How much time to leave

Before scoring we chose to audition the continuing-presenter rule
with pooled handovers. It selected 313 gaps. Of these, 275 passed
the microphone and word checks for both proposed edits without a
warning on the original control. We compared the same gaps throughout.

| Context | Gaps | Original median | Leave the upper quartile | Remove half the excess |
| --- | ---: | ---: | ---: | ---: |
| Continuing presenter | 247 | 1,180 ms | 570 ms | 880 ms |
| Handover | 28 | 1,825 ms | 810 ms | 1,345 ms |

We removed time from the centre and kept at least 300 ms. We checked
each removal and 100 ms on both sides against every microphone and
timed word. **Passing the checks does not prove silence.** Both edits
crossed two faint breath-like sounds from the [independent sound
search](processed-pauses.md#would-the-cuts-remove-quiet-sounds).
The larger edit also crossed 15 ms of one possible reply. None has a
listener label.

The second page samples three reduction sizes per context from
six shows outside the historical comparison. It excludes the known
telephone interruption. The simpler two-group rule also selected all
six. Its targets differed by at most 50 ms. The page uses the original
aligned voices and Studio's join ramps. Sample, duration, playback and
answer download checks passed. No listener has rated these versions.

Compare listener judgements before choosing a duration rule. Keep the
simple level check and avoid adding presenter profiles or punctuation
rules on this evidence.

## Private evidence

20 December 2026 at `7c21ebe`. No Studio changes. From the repository root:

```sh
D=renders/timing-pfQTVKWW
sha256sum --quiet -c "$D"/{freeze,runs,evidence,selection}.sha256
python3 -B "$D/report.py"
python3 -B "$D/check.py"
```

The method, run and evidence manifest hashes start with
`74d71b49d20c28a8`, `7d7bc5a66cb99eab` and `d8432592b7be9681`.
The ignored directory holds the protocol, scripts, selections, reports
and listening material. The programme data and historical mappings
remain in the [processed pause study](processed-pauses.md#local-listening-and-evidence).
