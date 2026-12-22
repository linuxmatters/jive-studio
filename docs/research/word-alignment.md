# Episode 98: independent word timing

20 December 2026. **Keep the full-track times for review.** English
wav2vec2 moved two bad phrase boundaries into the listener's interval
without changing any words. But it gave 122 words just 20 ms each,
including both occurrences of a repeated word. Use disagreement to
choose passages to hear, not to replace timings automatically.

## Same words, same audio

We took every original recognition chunk touching the [12 pilot clips
and follow-up](transcription-accuracy-trial.md), including both sides
of a split. That gave 14 chunks from three processed microphones, not
14 independent listener judgements. We supplied each saved CPU transcript
separately. No recognition ran. The comparisons below include the rest
of each chunk, not just the eight seconds the listener heard.

For clip 02, the listener heard the whole phrase between 8 and 14 seconds.
All three transcripts contained it once. Times below run from the first
start to the last end relative to the clip, not to the recognition chunk.

| Supplied transcript | Original (s) | wav2vec2 (s) |
| --- | ---: | ---: |
| Nano | 3.36 to 12.58 | 10.99 to 12.43 |
| Cohere 2B | 10.94 to 12.58 | 10.99 to 12.43 |
| Parakeet | 10.75 to 20.35 | 10.99 to 12.43 |

Nano no longer put four starts before the follow-up. Parakeet no longer
ran past it. Both separately written initials in Nano received just
20 ms. CrispASR warned of possible alignment collapse on all three
passes here and all three on the first chunk of clip 03. The reported
coverage was below 5% of each chunk. A short phrase in a long quiet
window can produce that warning. Neither the warning nor the agreement
settles the word edges.

### Short replies and the count-in

These are source seconds before sync. Cohere 2B supplied the cue on all
three microphones. Where Nano and Parakeet supplied it, wav2vec2 returned
the same times as for 2B. It cannot recover an omitted reply.

| Clip | 2B original (s) | wav2vec2 (s) | Missing from |
| --- | ---: | ---: | --- |
| 04 | 64.66 to 64.74 | 64.58 to 65.16 | Parakeet |
| 08 | 64.48 to 65.20 | 64.56 to 65.02 | Nano and Parakeet |
| 12 | 64.55 to 65.17 | 64.64 to 64.98 | Neither |

For 04 we then supplied "For" from the [context trial](transcription-accuracy-trial.md#context-trial)
instead of "Four." on the same 56.10 to 85.75 second chunk. Both
returned 64.58 to 65.16. We did not import the other window's times.
On the processed 44.1 kHz track, the 420 ms after the original 2B end
up to the new end measured -15.4 dBFS root mean square. There is sound
worth hearing beyond the original 80 ms. This does not set a sync point.

### Which repetition?

We matched by position, not spelling. In 05 the first repeated pair
remained separate, with spans of 40 and 60 ms for all three inputs.
For the next pair, Nano and Parakeet each got 20 ms per occurrence.
The first span at 586.000 to 586.020 seconds measured -35.2 dBFS.
The following 200 ms, Nano's original selection, measured -19.2 dBFS.
The new selection misses that louder sound. 2B supplied a hesitation
instead of the first occurrence. In 11 the listener reported three
occurrences and all inputs supplied only two. In 07 only Parakeet
supplied all three restart words. Independent timing repaired neither
the missing text nor the substitutions.

## Agreement, not accuracy

Each comparison pairs both edges of the same original word with its
new times. The middle columns count absolute differences up to 100 ms.
This is a descriptive interval, not a listening or editing tolerance.

| Input | Words | Median absolute start / end difference (ms) | Starts | Ends | Both | New 20 ms spans |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Nano | 519 | 50 / 40 | 450 | 426 | 405 | 43 |
| Cohere 2B | 523 | 50 / 30 | 461 | 434 | 412 | 39 |
| Parakeet | 523 | 80 / 120 | 326 | 242 | 164 | 40 |

All 1,565 supplied words returned ordered, positive, in-chunk spans.
None originally lasted 20 ms. Nine of 42 chunk and model combinations
had no timed words, including the quiet and mouth-noise controls for all
three models. Six untimed Parakeet words across the complete recordings
have no known chunk. The log lists them separately. We did not assign
them to a clip. The extra homophone run is outside these counts.

One hyphenated compound in 07 initially produced an extra alignment
label for each model. We removed the hyphen in the alignment input only
and checked the returned labels in order. The report keeps the original
spelling. On failure or a label mismatch, the report keeps the originals
and records the failure rather than pairing a partial result. A word
without measured characters or a valid span gets no new times.

These selected examples have no human reference for exact edges,
the isolated occurrence of a repeat or the sound of an edit. Leave
those scores open. Compare original and proposed selections blind,
including neighbouring speech and unflagged controls.

## Reproduce locally

Run this historical protocol from [revision b89841a](https://github.com/linuxmatters/jive-studio/tree/b89841a) in a disposable checkout. The alignment command has been retired.

The [command](https://github.com/linuxmatters/jive-studio/blob/b89841aa45246c6d3998eb020904aa229db2426c/cmd/alignstudy/main.go) pins
[cstr's Q4_K conversion](https://huggingface.co/cstr/wav2vec2-large-xlsr-53-english-GGUF/tree/3de5f69700e163286eaae85952fba9bf4ab761f6)
of `jonatasgrosman/wav2vec2-large-xlsr-53-english`. The publisher lists
Apache-2.0. The downloaded `wav2vec2-xlsr-en-q4_k.gguf` matched the
revision's LFS metadata: 221,901,472 bytes, SHA-256
`e28e4131af7eb4cc2dc2c15464801f4a6437a5f7cd51f45e5b12883ef7e8bc8f`.
The command verifies the cache again before inference.

Use the development shell and the [original trial's](transcription-trial.md#reproduce-the-comparison)
Linux x86-64 AVX-512 CrispASR 0.8.61 library and socket filter. Put the
saved CPU results in `renders/trial/cpu/full` and the pilot manifest in
`renders/episode-98-reference`. Point the input redirection at the saved
14-second position from the context trial. Only `fetch` needs the network
on a cache miss. Both output files contain private words.

```sh
set -eo pipefail
umask 077
cpu="$PWD/bin/asr/avx512/libcrispasr-linux-x86_64-avx512"
export CGO_CFLAGS="-I$cpu/include" CGO_LDFLAGS="-L$cpu/lib"
export LD_LIBRARY_PATH="$cpu/lib:$(dirname "$(g++ -print-file-name=libstdc++.so.6)"):${LD_LIBRARY_PATH:-}"
export OMP_NUM_THREADS=8 OPENBLAS_NUM_THREADS=1
go build -tags crispasr -o bin/alignstudy ./cmd/alignstudy
bin/alignstudy fetch
out=$(mktemp -d renders/align-XXXXXXXX)
echo "$out"
setpriv --no-new-privs --seccomp-filter renders/transcription-IzGeUb8O/offline.bpf \
    bin/alignstudy <renders/context-42DTFd6G/04.14.cohere.json \
    >"$out/pairs.jsonl" 2>"$out/alignment.log"
```

The offline run took 68 seconds with eight threads. Each JSON line gives
the track, model, pilot IDs, chunk bounds, sample digest and paired words.
The [binding](https://github.com/linuxmatters/jive-studio/blob/b89841a/internal/transcription/align.go) requests zero native
offset and adds the source offset once when converting centiseconds to
milliseconds. We independently decoded all three processed tracks to
mono 16 kHz float samples. All chunk digests matched the indicated
half-open ranges. The 856.350 to 886.300 second chunk also matched both
saved control digests, words and original times.
