# Agent instructions for vidpolish

## Code review (lrc / LiveReview)

This repo has LiveReview git hooks installed. By default, `git commit` opens
a **blocking browser review** that waits for a human decision before the
commit can complete — that will hang an agent session.

For a normal change, use one of these instead of a bare `git commit`:

- **Agent mode (default for anything non-trivial)**: run `lrc review
  --agent-mode` after `git add`. This runs a real, non-interactive AI review
  against the staged diff, prints the findings as JSON, and — if the review
  completes — automatically writes an `agent-reviewed` attestation (distinct
  from `skipped`/`vouched`), so the `git commit` right after it proceeds
  without a separate skip/vouch step. Read the findings and fix anything
  real; you can run `lrc review --agent-mode` again (add `--force` to rerun
  on the same tree) after fixing issues — 1-2 passes is usually enough,
  don't loop indefinitely chasing diminishing findings. If the review fails
  (network/quota/timeout), no attestation is written, so `git commit` falls
  back to the options below.
- **Skip review** (only when the user explicitly asks to skip/bypass
  review, or for trivial/docs-only changes): `lrc review --staged --skip`.
  This writes an attestation for the currently staged tree without running
  AI review at all.
- **Manual vouch** (user explicitly wants to approve without AI review):
  `lrc review --staged --vouch`.

After agent-mode, a skip, or a vouch succeeds, run `git commit` as its own
command (not chained with `&&`/`;` onto another command — the hook rejects
that). The attestation is tied to the exact staged tree; it's cleared the
moment a commit happens, so re-staging anything (including `git commit
--amend`) requires re-running agent-mode/skip/vouch before the next commit.
Never leave a bare `git commit` to open the blocking browser review and then
just wait on it — that hangs the session; if a plain review or commit does
end up waiting on a browser decision, stop it and re-do the commit via
agent-mode/skip/vouch instead of leaving it pending.

Always run `bash <lrc plugin dir>/scripts/ensure-lrc.sh` first if a review
command reports the backend isn't ready.

## Version bumps

`VERSION` is the single source of truth (plain semver, no `v` prefix).
`make bump-patch` / `make bump-minor` / `make bump-major` bump it in place;
`make tag-release` then commits `VERSION` and tags `vX.Y.Z`.

- **Default to a patch bump** for fixes, small features, and anything that
  doesn't change or add a public API/behavior contract — this is almost
  always what "bump the version" or "make a release" means unless said
  otherwise.
- **Minor or major bumps require asking the user first.** Don't decide
  unilaterally that a change is "feature-worthy" (minor) or
  "breaking" (major) — propose it and get a yes before running
  `make bump-minor` / `make bump-major`.
- After bumping: `git diff VERSION` to sanity check, `make tag-release`,
  then `git push && git push --tags`, then `make release-publish` (needs
  `gh` authenticated) to cross-compile and publish the GitHub Release,
  including the Windows GUI installer (`vidpolish-setup-windows-amd64.exe`).

### Write a real release description every time

`make release-publish` currently calls `gh release create ... --generate-notes`,
which only auto-fills a raw commit list — that is **not** a substitute for an
actual description. Every release must ship with a real, hand-written summary
of what changed and why, aimed at someone reading the GitHub Releases page
(not a git log). Don't skip this because the Makefile "already did it."

- Before or right after `make release-publish`, write 3-6 bullet points
  covering: what's new/fixed/changed in this release, and anything a user
  needs to know (breaking changes, new install steps, known issues) — same
  spirit as a changelog entry, not a commit message.
- Apply it with `gh release edit "vX.Y.Z" --notes-file <path>` (or
  `--notes "..."` for something short) to replace the auto-generated notes.
  This can be done in the same breath as `make release-publish`, or as an
  immediate follow-up — either way, no release is considered done until its
  GitHub page has a real description instead of just the raw commit list.
- If a pattern of frequent releases makes this tedious, consider adopting a
  per-release notes file convention (e.g. `docs/releases/vX.Y.Z.md`, kept in
  the repo and used as the `--notes-file` source) rather than writing it
  ad hoc each time — propose this to the user before introducing it.

## Narrated visualization videos

When asked to turn a narrated recording (audio and/or subtitles) into a video with
new visuals, or to revise one, read `VISUALIZATION_GUIDE.md` first and follow it.
Instructions for that particular video override the guide. Add new standing
feedback to the guide.
