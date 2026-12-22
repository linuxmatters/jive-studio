# Releases

Studio has no published releases or installation downloads yet. The Linux x86-64 packages are ready for private testing. The Apple silicon app still needs a native build and desktop checks. Use [Getting started](Getting-Started.md#install-studio) to run from source.

## What a version means

- `go run ./cmd/jive-studio --version` reports `dev` in the development shell.
- Just, the release workflow and Nix set `main.version` at build time. A clean tag such as `v1.2.3` gives `Version: 1.2.3`. Untagged workflow builds report `0.0.0`.
- On a clean checkout, `just release 1.2.3` creates a local annotated tag. It does not publish a release.
- Pushing a version tag triggers [the release workflow](../.github/workflows/build-go.yml). For a stable release, the workflow writes the version to `nix/version` on a separate commit and moves `latest` there. It does not change `main`.

## Check a local snapshot

Use a clean, disposable checkout on the target desktop with the [native build dependencies](../.github/workflows/build-go.yml). The [packaging scripts](../packaging/) verify the same Statigo and CrispASR versions as the [Nix package](../nix/package.nix). Do not prepare the native build over a development shell's Statigo link.

The intended first tag is `v0.1.0`. These commands build version `0.1.0` without creating a tag or publishing:

```sh
bash packaging/runtime.sh
bash packaging/build.sh 0.1.0
GORELEASER_CURRENT_TAG=v0.1.0 goreleaser release --snapshot
(cd artifacts && shasum -a 256 -c ../dist/jive-studio_0.1.0_checksums.txt)
```

Check the extracted packages, including the notices and linked libraries. Without media commands installed, export to a new folder and reopen progress during the job. Play the finished movie, jump to a chapter and listen through the outro. Verify the MP3 size and duration in Show Notes. On Apple silicon, also check the signature, Finder launch and VideoToolbox. A Nix evaluation does not test the app.

## Publish a checked build

After native verification and approval to publish:

1. Push the intended commit to `main`. Check both native jobs in [Builder](https://github.com/linuxmatters/jive-studio/actions/workflows/build-go.yml). The jobs must run tests and check the extracted desktop packages. A push to `main` produces temporary workflow downloads, not a release.
2. On a clean checkout of the checked commit, run `just release 1.2.3` and then `git push origin v1.2.3`, substituting the release version. Both runners rebuild with the version. Only the release job can write to the repository.
3. Check the three downloads against the SHA-256 file from [GoReleaser](../.goreleaser.yaml). In the download folder, use `shasum -a 256 -c jive-studio_1.2.3_checksums.txt` with the matching filename and all three packages present.
4. Test on each desktop. Download a model, import recordings, save, reopen offline, preview and export. A successful runner check does not verify sound output, Finder or desktop integration.

Before wider distribution, check redistribution rights for the [show assets](../internal/profile/CREDITS.md), [cover](../internal/encoder/NOTICE.md), [video backgrounds and fonts](../internal/video/README.md), media libraries, recogniser and model downloads. Profile activation does not grant redistribution rights.

## Package links

[Haberdasher](https://github.com/wimpysworld/Haberdasher) reads the latest published release of each registered project. Studio is not registered. The README already links to all eight package repositories. The package keys in [the Tailor configuration](../.tailor.yml) select the buttons, not the release targets.

After registration and publication, check that each host opens the Studio installation instructions at `#jive-studio`. Verify each package on its target platform before listing it in release notes.

## Publish the manual and social assets

The files in `wiki/` are the source of the manual. Tailor cannot publish the wiki while the repository is private. Before any visibility change, review the repository history and the rights to the bundled assets.

- Review `tailor baste --verbose` for the wiki import plan and other repository changes before applying settings. If the enabled wiki has no pages, save the approved Home page in GitHub first. Review the subsequent import, the wiki base revision and the publishing workflow. Check links in both the checkout and the published wiki.
- Run `just og` inside the development shell to create the social preview. Use `just og --force` only when replacing it. GitHub's social preview needs a separate upload under **Settings > General > Social preview**.
- The README uses local light and dark artwork so it also works in a private checkout. Run `tailor social --static --output-dir pages/social` to refresh the buttons and footer. Keep the animated Cutline banners in `pages/`. Check both themes.
- The social workflow also generates live assets on the `social-assets` branch. Tailor reads issue and pull request counts for the statistics panel. When updating the managed workflow, check that the job still grants `issues: read` and `pull-requests: read`. With a GitHub remote, `--update-readme` switches image links to that branch.
