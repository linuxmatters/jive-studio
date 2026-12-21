# Toolbar icons

`toolbar.otf` contains fifteen glyphs from [Font Awesome Free 7.2.0](https://fontawesome.com/),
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
