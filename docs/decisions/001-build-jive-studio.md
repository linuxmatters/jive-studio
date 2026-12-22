# Build Jive Studio as an independent Go application

Agreed 19 December 2026.

Build Jive Studio rather than adopting or extending another editor. The
aim is to control both the editing experience and where the product goes
next. The transcript should lead, with waveforms for checking and refining
edits. One producer should be able to finish an episode alone.

ShareCut Studio covers much of the workflow, but its emphasis on a
multitrack workstation and collaboration differs from ours. Maintaining
its Python application would also take us away from Go. This is a product
decision, not a finding about ShareCut's audio quality.

The prior-art review informed the techniques and checks in the
[technical design](../DESIGN.md). Reuse libraries where they fit. This
decision does not select a GUI toolkit, transcription engine or audio library.
