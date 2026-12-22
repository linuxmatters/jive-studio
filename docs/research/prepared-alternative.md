# Whisper small.en on separate microphones

20 December 2026. **Do not replace Cohere 2B with this Whisper build.**
On the two reserved dialogues, Whisper gained one correctly timed word
range and lost 193 compared with 2B. This comparison does not test other
Whisper sizes, decoding settings or aligners.

## Reserved dialogues

The [shared benchmark](prepared-benchmark.md) counts a word range only
when both edges fall within 100 ms. It matches occurrences in order,
including substitutions. The denominator is all 233 reference words.

| CPU model | Start within 100 ms | Both edges | Word errors | Inference (s) |
| --- | ---: | ---: | ---: | ---: |
| Cohere 2B | 216 | 205 | 128 | 15.03 |
| Nano | 221 | 214 | 136 | 4.02 |
| Whisper small.en | 33 | 13 | 153 | 10.33 |

Whisper placed both edges on 5.6% of words (95% Wilson interval 3.3%
to 9.3%). Words in a conversation are not independent. This interval
does not measure variation between shows. Even counting only the 190
references with timed matches, just 13 passed. Of the other 43 words,
11 were missing and 32 matched untimed output. Another 17 insertions
had no times. We kept those words without estimating either edge.

| Reference group | Words | Whisper starts (95% interval) | Whisper ranges (95% interval) |
| --- | ---: | ---: | ---: |
| Ordinary | 189 | 28 (10.5% to 20.6%) | 10 (2.9% to 9.5%) |
| Short | 27 | 5 (8.2% to 36.7%) | 3 (3.9% to 28.1%) |
| Fillers | 2 | 0 (0% to 65.8%) | 0 (0% to 65.8%) |
| Overlap | 20 | 1 (0.9% to 23.6%) | 0 (0% to 16.1%) |

Groups can overlap. No immediate repetitions qualified in the reserved set.

The process took 11.14 seconds for 235.2 track seconds, including weight
checks, loading, decoding and writing results. Peak resident memory was
596 MiB. Other work ran concurrently. A repeat of the development run
reproduced all four transcripts byte for byte, but inference took 6.08
seconds instead of 7.67.

## Where the errors came from

The development set contains two Map Task dialogues. The follower has
only 24 of the 203 reference words, but the follower's microphone accounts
for 150 of Whisper's 153 insertions and 163 of Nano's 165. A microphone
can pick up the other speaker. An insertion against one person's labels
does not establish that the model invented speech.

Whisper made 189 word errors on these dialogues against Nano's 191,
but deleted 16 words against Nano's seven. Even on the givers' channels,
Whisper placed only 50 of 179 starts within 100 ms, against Nano's 168.
We fixed the method before the reserved run. No timing correction, retry,
prompt or speaker filter was added for Whisper.

## Episode 98 is diagnostic only

I checked the [original pilot](transcription-accuracy-trial.md) separately.
The [pilot scorer](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/cmd/transcribe/score.go) compares words placed
inside the six conversation clips. For 119 reference words it counted
eight substitutions, 23 deletions and three insertions with Whisper,
against two, four and one with Nano. This is not a pure recognition test.
Words with no time or the wrong time can count as missing. Across the 13
successful recognition windows, 31 of 502 output entries had no usable
interval. The mouth-noise control returned no segments. I excluded it
rather than counting a failed result as silence.

- Inspecting the surrounding text, including untimed words, found none
  of the four fillers, three complete repeated runs or single full restart.
- One of three shared cue words started between 64 and 66 seconds.
  Another was present but spanned 59.46 to 65.17 seconds. The third
  window returned only a sound label.
- The follow-up phrase appeared once in its original recognition window.
  Its first word began 3.65 seconds **before** the clip and the last
  ended 22.47 seconds after the clip began. The listener heard the whole
  phrase between seconds 8 and 14. A search confined to that interval
  would not recover all the words.

For this check I used the private pilot pack, not the unopened listening
exercise. The local helper in `renders/prepared/altmodel/.scratch/pilot.go` uses
`loadPack` and `scoreClip` from `cmd/transcribe`. It calls
[`TranscribeWindow`](https://github.com/linuxmatters/jive-studio/blob/dbd16e0/internal/transcription/window.go) with zero
length at each clip start and again at the next window boundary if needed.
I checked all 13 saved window hashes against a separate 16 kHz float decode
of the processed tracks. The 14 attempts covered 399.4 track seconds and
took 16.03 seconds of inference with four CPU threads.

## Reproduce the independent comparison

Run this historical protocol from [revision dbd16e0](https://github.com/linuxmatters/jive-studio/tree/dbd16e0) in a disposable checkout. The extra model comparison and manual weight download below are historical, not current Studio setup.

Use the [benchmark setup](prepared-benchmark.md#reproduce-locally) and a fresh output
directory. The [Q8_0 conversion](https://huggingface.co/ggerganov/whisper.cpp/tree/5359861c739e955e79d9a303bcbc70fb988958b1)
of [OpenAI Whisper small.en](https://huggingface.co/openai/whisper-small.en)
is marked MIT. I verified the 264,477,561-byte file against the publisher's
SHA-256 below.
The [benchmark command](https://github.com/linuxmatters/jive-studio/blob/dbd16e058314efd0458c454eb0c64f148785645a/cmd/wordbench/main.go) checks both before
loading the model. To fetch only missing weights, from the repository root:

```sh
set -e
file=ggml-small.en-q8_0.bin
revision=5359861c739e955e79d9a303bcbc70fb988958b1
digest=67a179f608ea6114bd3fdb9060e762b588a3fb3bd00c4387971be4d177958067
models="${JIVE_STUDIO_ROOT:-${XDG_CONFIG_HOME:-$HOME/.config}/jive-studio}/models"
mkdir -p "$models"
if [ ! -e "$models/$file" ]; then
    tmp=$(mktemp "$models/whisper-XXXXXXXX")
    curl -fLsS "https://huggingface.co/ggerganov/whisper.cpp/resolve/$revision/$file" \
        -o "$tmp"
    printf '%s  %s\n' "$digest" "$tmp" | sha256sum -c -
    mv -n "$tmp" "$models/$file"
fi
```

Run the [benchmark commands](prepared-benchmark.md#reproduce-locally)
with the socket filter. Use `wordbench score test cohere nano whisper`
on the saved outputs for the comparison above. The AVX-512
build of CrispASR 0.8.61 reported only a CPU backend. Each run used eight
threads and one OpenBLAS thread on the Ryzen AI Max+ 395.
