# Fallback fonts

These fonts fill the letters that other fonts in Studio lack. The transcript
and the interface use Noto Sans CJK. Video titles and thumbnails use both.

| File | Source | Licence |
| --- | --- | --- |
| `NotoSans.ttf` | [Noto Sans](https://github.com/google/fonts/tree/main/ofl/notosans), copyright 2022 The Noto Project Authors | [SIL Open Font License 1.1](NotoSans-OFL.txt) |
| `NotoSansCJK-VF.otf.ttc.gz` | [Noto Sans CJK](https://github.com/notofonts/noto-cjk/releases/tag/Sans2.004) 2.004, copyright 2014-2021 Adobe | [SIL Open Font License 1.1](NotoSansCJK-OFL.txt) |

The files are the unmodified variable fonts. Only the name of `NotoSans.ttf` is
shorter. The CJK file is the one that Guigui ships in `basicwidget/cjkfont`.
Studio does not import that package, because it unpacks the font at every start
and adds it to every window, which moves the text in buttons.
