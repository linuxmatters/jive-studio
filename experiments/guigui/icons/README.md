# Studio icon

The desktop uses the dark [Cutline SVG](../../../pages/icon.svg).
The README also uses the [light variant](../../../pages/icon-light.svg).
To refresh the embedded bitmap, run this command from the repository root:

```sh
inkscape -C -w 128 -h 128 -y 0 -o experiments/guigui/icons/jive-studio.png pages/icon.svg
```

## Toolbar icons

`toolbar.otf` contains twenty-three glyphs from [Font Awesome Free 7.2.0](https://fontawesome.com/),
copyright 2026 Fonticons, Inc. The [SIL Open Font License 1.1](OFL.txt)
applies to the font, not to the Go code.

To rebuild the subset, use FontTools 4.63.0 with `Font Awesome 7 Free-Solid-900.otf`
from the `font-awesome` Nix package. Keep the original outlines for the code
points in [icons.go](../icons.go). The transport controls use `backward-fast`
for the beginning and `backward-step` and `forward-step` for contributions.

Copy the name table and CFF font, family and full names from the existing
subset. Update the glyph count in the description. This keeps the copyright
notice, licence and "Jive Studio Icons" name. "Font Awesome" is a reserved
font name.

## Video description

`symbols.otf` contains U+272A and U+1F394 from Noto Sans Symbols 2, version
2.008, copyright 2022 The Noto Project Authors (https://github.com/notofonts/symbols).
`math.otf` contains U+229A from Noto Sans Math, version 3.000, copyright
2022 Google LLC. All Rights Reserved. Both subsets use the
[SIL Open Font License 1.1](OFL.txt).
