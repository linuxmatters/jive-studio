# Recognition across edits

Use the same aligned recordings, Start and End for both mixes. Remove all
decisions for the baseline only. Run `transcribe prepare` once on both
mixes, unedited first. Keep the inputs and transcripts outside Git.

```sh
go run ./experiments/exportstudy trial.jive transcripts/0.json transcripts/1.json
```

The scorer checks each duration to 1 ms. It uses the saved presenter
words, not the mix transcripts, to define the groups. Convert each edge
to a playback frame, add that microphone's padding and subtract Start.
Use the shared render plan to count retained frames before each word.
A removed word projects to the join. A mute leaves the clock running.

- Exclude untimed or empty tokens, words outside the programme and words
  split by programme bounds, a cut or a mute on their microphone.
  Count a word wholly within a shared cut as cut. Count a word wholly
  muted without a time cut as muted.
  Edge words still compete for matches.
- Split each group by whether another microphone has a timed word that
  intersects this word before editing. This does not establish audibility.
- Neighbours are the nearest whole retained words before and after each
  decision, on the affected microphone for a mute. Partners are retained
  words on other microphones that intersect a mute. Count each word once
  in each applicable group. Both groups are subsets of retained words.
- Lowercase and strip outer punctuation. A distinctive cut or muted word
  has at least four letters or digits and no other project occurrence of
  that token within 1,500 ms of its projected start on the edited clock.

For each mix, require a single identical token starting within 750 ms of
the projected start in either direction. Count multiple candidates, or
a recognition that could match multiple source words, as ambiguous.
Report baseline misses and ambiguity over all group members. Report
edited ambiguity only over unique baseline matches.

Of the rest, count missing retained words or unexpected surviving removals.
For retained words matched in both mixes, count start errors over 100 ms
from the unedited recognition time less the planned time cut before that
word. A ratio of 0/0 means no eligible words. These comparisons neither
verify samples independently nor assess how a join sounds.
