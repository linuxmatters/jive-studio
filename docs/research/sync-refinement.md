# Align the rise into the vowel in "four"

20 December 2026. On episode 98, the three voices reached the vowel
within 10 ms of each other after alignment, down from 60 ms by the
signal check below. This is a suggested sync point, not a listening
verdict or a measurement of the recording clocks.

The [original detector](marker-placement.md#one-clock) finds sustained
sound after quiet. Martin's first 140 ms stayed below -50 dBFS.
Popey's /f/ reached -26 dBFS before the vowel. A fixed -40 dBFS
threshold separated their vowel starts by 90 ms.

The [desktop detector](../../internal/review/sound.go) keeps the word
and sound checks. In the same 200 ms of sound, take the first two
consecutive 10 ms blocks within 12 dB of the loudest block. Use the
start of the pair, not the peak. Without a pair, leave the cue unset.
At [revision dbd16e0](https://github.com/linuxmatters/jive-studio/tree/dbd16e0),
this changed neither the original `just review` trial nor manual points.

| Episode 98 | Original cue | Suggested cue | Delay added | Vowel check |
| --- | ---: | ---: | ---: | ---: |
| Mark | 64.600 s | 64.700 s | 60 ms | 64.700 s |
| Martin | 64.590 s | 64.760 s | 0 ms | 64.750 s |
| Popey | 64.520 s | 64.660 s | 100 ms | 64.650 s |

## Check against the waveform

The cue times and vowel checks above use each source clock. To check
the result without using the detector's threshold, look within 250 ms
of the word start for two consecutive 10 ms blocks with 1 to 59 sign
changes each. At 44.1 kHz, average each group of 49 samples in a block.
Require the root mean square level of these averages to reach -50 dBFS
and stay within 8 dB of the full block level. This favours low-frequency
voicing over hiss. Add the proposed delays to these independent times,
then subtract the earliest from the latest.

| Episode | Original spread | First block at -40 dBFS or above | Suggested spread |
| --- | ---: | ---: | ---: |
| 98 | 60 ms | 90 ms | 10 ms |
| 81 | 90 ms | 70 ms | 10 ms |
| 85 | 100 ms | 130 ms | 20 ms |

Changing the 12 dB margin to 9 or 15 dB gave the same three spreads.
In a controlled check, a 10 to 180 ms lead-in, an isolated loud block
and gain changes of -3 and +5 dB left the sustained onset in place.

## Limits

We ran Cohere 2B locally on the first minute of episodes 68 to 82 and
the first two minutes of 83 to 85, using processed presenter tracks.
Only episodes 81 and 85 supplied a count with matching words and
eligible sound on all three microphones. Both had repeated counts.
We isolated the count ending at 53.800 s and 19.990 s respectively
on the leader's transcript to test the sound rule. The desktop still
withholds automatic sync in these cases. None of those 18 openings
gave a complete automatic sync. A loud consonant can still trigger
the rule early. Check the count together and replace points by ear.
