# Two microphones without a count-in

Keep the existing level checks for shared markers. On a quiet microphone,
adjusting the levels recovered a missed overlap. But it pointed at the
wrong speaker even on the original pair. This is a controlled check of
timing and detection, not a test of natural speech or editorial value.

See [preparation measurements](prepared-compute.md) for the same
synthetic pair, including the CPU and GPU comparison.

## Reproduce the recordings

Use the development shell with the eSpeak NG 1.52.0.1 library and
headers available to `pkg-config` as `espeak-ng`. At [revision 363f5ee](https://github.com/linuxmatters/jive-studio/tree/363f5ee),
the command below generated the pair. For the retained generator and
external output directory, see [verification tools](../../wiki/Development.md#synthetic-recordings-and-offline-preparation).
From the historical checkout:

```sh
umask 077
mkdir -p renders/prepared
out=$(mktemp -d renders/prepared/check-XXXXXXXX)
go run -tags espeak experiments/transcription/pair.go "$out/pair" >"$out/turns.tsv"
```

The [generator](https://github.com/linuxmatters/jive-studio/blob/363f5ee190fa8a836eeae868f63d6d0334f91cfa/experiments/transcription/pair.go) writes two mono
WAVs to a new directory. It never plays them. The columns are filename,
start sample, exclusive end sample and script line. The sample numbers are
relative to the clap at the synthesiser's 22,050 Hz, before resampling.
Two Linux renders using the library matched byte for byte, including
the turn list. The cue positions did not change. Compared with the
original process-per-line run, some utterances ended up to 238 samples
(11 ms) earlier or later. Use the regenerated turn list for exact ends.

| File | Hz | Samples | First non-zero sample (zero-based) | Source cue |
| --- | ---: | ---: | ---: | ---: |
| fern.wav | 48,000 | 2,940,000 | 60,000 | 1.250 s |
| moss.wav | 44,100 | 2,738,610 | 92,610 | 2.100 s |

Both recordings continue for 60 s after the same synthetic clap. Choose
those source points, not a spoken word. Fern needs 850 ms of padding.
Both cues then land at sample 92,610 on a 44,100 Hz clock.

## What to check in a prepared session

The [CPU and GPU transcripts](prepared-compute.md) each contained 167
words. I ran both through `Session.WithCue`. With only Fern set, neither
produced a shared marker. After setting Moss too, both gave the same
results below. All times in this table include the 2.100 s before the clap.

| Event | Constructed interval (s) | Detected interval (s) |
| --- | --- | --- |
| Quiet between turns | 18.714 to 22.900 | 18.710 to 22.910 |
| Moss joins Fern | 27.000 to 29.905 | 27.000 to 29.810 |
| Moss repeats "my ears", first occurrence | 34.747 to 35.489 | 34.730 to 35.330 |
| Moss starts a sentence | 41.300 to 43.962 | 41.280 to 43.490 |
| Moss tries again, same seven words | 47.400 to 49.956 | 47.380 to 49.580 |

The overlap spans two utterances, not uninterrupted sound. Both tracks
reached -35 dBFS in 1.73 s of the 2.90 s of whole 10 ms blocks. The short
word ranges use synthesiser events, not human annotations. A word ends
at the next start or the end of its line, so a range can include silence.
Both recogniser runs returned "kilns" for "hills" twice. The restart
marker ends after "those" both times. Check the last word in each preview
and listen for any of Fern's intervening sentence. No listener scored it.

Moving Fern's cue to 1.300 s reduced the padding to 800 ms. The start of
the pause and the end of the overlap moved 50 ms earlier. The two edges
on Moss stayed fixed. Restoring 1.250 s restored the original markers.

## Compare the shared rules

I ran `conversation` from `b89841a` on the 59 s starting a second after
the clap. I used eSpeak NG word events for all 168 words and verified the
callback audio against the generator before resampling. Neither the
recogniser nor the detector supplied these labels. On the original audio,
substituting either saved transcript gave the same pause and overlap.

For the alternative, sort each microphone's 10 ms levels, including
silence. Subtract the value at zero-based index `95 * len(levels) / 100`
and add -20 dB to every original level. Run the same rules again. This
changes the detector input, not playback. Only Moss changes between rows.

| Input | Pause, original / alternative | Overlap, original / alternative |
| --- | --- | --- |
| Original pair | yes / yes | Moss / Fern |
| Copy the 100 ms clap into the gap at 18.700 s after sync | no / no | Moss / Fern |
| Insert a 414 ms "Yes" over Fern at 37.000 s after sync | yes / yes | Moss / Fern |
| Reduce gain by 6 dB | yes / yes | Moss / Fern |
| Reduce gain by 12 dB | yes / yes | Moss / Fern |
| Reduce gain by 24 dB | no / yes | none / Fern |
| Reduce gain by 12 dB and add hiss | yes / no | Moss / Fern |

The hiss adds uniform integer noise from -80 to 80 to each rounded
16-bit sample (Python `Random(9421).randint(-80, 80)` with one generator
per file). The isolated clap breaks the quiet interval. Neither rule
marked the single reply as competing speech or a silent microphone as
a pause while the other spoke.

Both found 5 of 6 quiet intervals. They missed different ones. The
original found 6 of 7 competing turns and identified Moss in all six.
At -12 dB it stopped 715 ms before the constructed end. The alternative
found all seven but identified Moss in none. Reducing Fern by 2.33 dB
put the first 20 ms of the overlap below the speech threshold on Fern.
The rule then treated Fern as the voice joining Moss.

Neither produced extra pause or overlap windows in 413 s (0 per hour).
These seven variants reuse one conversation, so they give no independent
estimate of precision or recall on another recording. The local controls,
labels and measurement log are under `renders/prepared/pair-study/`.
In that directory, `go test -count=1 -v ./.baseline` reruns the comparison
with the saved transcripts. The controls and audio stay out of Git.
