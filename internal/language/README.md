# Language rules

`language.go` holds how a language is written: the marks that end a sentence, the
space between words and the width of a character. `speech.go` holds the spoken
words that Studio looks for. Add a rule here, not in the code that uses it.

Magic Edit cuts what the filler and repeat lists mark, so a missing word is better
than a wrong one. Change a list when a producer reports a wrong or missing word,
with an example from a recording. No speaker has checked the lists for the 12
languages other than English.

- A *filler* is a sound that is never a word. A sound that also has a meaning
  counts only between commas. Alone in a sentence, it is a reply.
- "mm" and "hum" are not fillers, because they also agree. For the same reason,
  leave out Chinese "嗯" and Vietnamese "ừ", which mean yes. Chinese "那个", Korean
  "그" and Japanese "あの" are the word "that".
- *Doubled words* never start a repetition. They are replies, emphasis and
  ordinary grammar, such as "nous nous levons" in French.
- *Replies* are the words that the second recognition pass can add. Only the English
  list has a test with recordings. Leave out English "huh" and "what", because the
  recogniser also writes them for laughter and for parts of other words.

## Sources of the fillers

| Language | Fillers | Only between commas | Source |
| --- | --- | --- | --- |
| Chinese | | 呃 | [Zhao and Jurafsky, 2005][zh], Wiktionary |
| Dutch | eh, ehm, uh, uhm, euh | | Wiktionary |
| English | um, uh, er, erm | | The edit of one episode |
| French | euh | | [Wiktionnaire][fr] |
| German | äh, ähm, öh, öhm | | [German Wiktionary][de] |
| Greek | εε, εεμ | | [Michalis][el] |
| Italian | ehm | | Wiktionary |
| Japanese | えーと, えーっと | ええと, ええっと | Wiktionary |
| Korean | | 음 | Wiktionary |
| Polish | yyy | | [GeWiss transcription rules][pl] |
| Portuguese | aa, aam, amm, uum | | [Moniz and others, 2007][pt], [HESITA][pt2] |
| Spanish | | eh | [Rodríguez and Torres, 2003][es] |
| Vietnamese | ờm | | Wiktionary |

## Sources of the other lists

The numbers and most doubled words come from the English Wiktionary. The words
that grammar repeats come from the [repeated word rules][lt] of LanguageTool for
German, Italian, Portuguese, Spanish and Dutch, and from Wiktionary for Greek.

| Language | Source of the replies |
| --- | --- |
| English | Two episodes, and Wiktionary |
| German | [Pilán and others, 2023][r1], [Knudsen and others, 2020][r2] |
| French | [Pilán and others, 2023][r1], [Prévot and others, 2013][r3] |
| Italian | [Pilán and others, 2023][r1], [Sbranna and others, 2022][r4] |
| Dutch | [Knudsen and others, 2020][r2], Wiktionary |
| Spanish | [Liesenfeld and Dingemanse, 2022][r5], [Amador Moreno and others, 2013][r6], Wiktionary |
| Korean, Polish | [Liesenfeld and Dingemanse, 2022][r5], Wiktionary |
| Chinese, Greek, Japanese, Portuguese, Vietnamese | Wiktionary |

[r1]: https://arxiv.org/abs/2309.15656
[r2]: https://pmc.ncbi.nlm.nih.gov/articles/PMC7677452/
[r3]: https://aclanthology.org/W13-4011.pdf
[r4]: https://www.isca-archive.org/speechprosody_2022/sbranna22_speechprosody.pdf
[r5]: https://www.isca-archive.org/interspeech_2022/liesenfeld22_interspeech.pdf
[r6]: https://dspace.mic.ul.ie/mic7/server/api/core/bitstreams/77922beb-9d2f-4367-a969-317400fe4d2e/content
[zh]: https://nlp.stanford.edu/pubs/zhao2005pauses.pdf
[fr]: https://fr.wiktionary.org/wiki/euh
[de]: https://de.wiktionary.org/wiki/%C3%A4hm
[el]: https://www.eshop.ins-auth.gr/images/companies/1/archive/MEG_PLIRI/MEG_35_374_387.pdf
[pl]: https://czasopisma.uwr.edu.pl/slin/article/view/4680
[pt]: https://doi.org/10.21437/Interspeech.2007-695
[pt2]: https://aclanthology.org/L14-1473.pdf
[es]: https://gtts.ehu.eus/gtts/NT/fulltext/RodriguezEtal03a.pdf
[lt]: https://github.com/languagetool-org/languagetool
