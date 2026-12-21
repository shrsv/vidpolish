// Package pipeline implements the vidpolish processing stages: split
// video/audio, denoise the audio with DeepFilterNet, then cut silence with
// auto-editor. Each stage shells out to an external binary resolved via
// internal/binmgr. Intermediate artifacts are kept in a persistent,
// content-addressed cache (internal/cache) so re-running with different
// edit parameters doesn't redo the expensive split/denoise/remux stages.
package pipeline

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"vidpolish/internal/binmgr"
	"vidpolish/internal/cache"
)

// Options configures a Process run.
type Options struct {
	Input     string  // path to the raw input video
	OutputDir string  // directory the final polished video is written to
	Margin    string  // auto-editor --margin value, e.g. "0.2s"
	Speed     float64 // playback speed multiplier for kept/spoken segments; 1.0 = unchanged

	// Width/Height/BitrateKbps request a resize/re-encode pass after
	// auto-editing. 0 on all three (the default) skips that pass entirely
	// and keeps the auto-edited output verbatim — i.e. the original
	// resolution and bitrate. Setting only one of Width/Height scales the
	// other to preserve the original aspect ratio.
	Width       int
	Height      int
	BitrateKbps int

	// Denoise runs the audio through DeepFilterNet before cutting silence.
	// Callers must set this explicitly (the zero value is "off"); off
	// skips the stage entirely and cuts silence directly on the split
	// audio instead of the denoised copy.
	Denoise bool

	// SkipSilence leaves silent stretches in place instead of cutting them
	// (zero value = cut, the long-standing behavior). Speed, if not 1.0,
	// then applies to the whole video; with Speed == 1.0 as well, the
	// auto-editor stage is skipped entirely.
	SkipSilence bool

	NoCache bool // if true, ignore existing cache entries and recompute everything

	// Encoder, if set (an internal/pipeline hwEncoders key, e.g.
	// "h264_nvenc"), is used in place of software libx264 for the passes
	// this package re-encodes video in (split, resize). Empty means
	// software libx264, unchanged default behavior. Callers resolve this
	// via ResolveEncoder rather than hardcoding it.
	Encoder string

	// MaxThreads caps ffmpeg's own -threads flag for the video passes this
	// package re-encodes, so several concurrent Process runs (e.g.
	// speed-variant edit cells) don't each claim every CPU core. 0 means
	// "let ffmpeg decide" (its default, unchanged CLI behavior).
	MaxThreads int

	// MaxCacheBytes caps ~/.vidpolish/cache's total size before this run
	// starts, evicting oldest entries first when exceeded. <= 0 disables
	// the cap (Sweep's 7-day TTL is still applied regardless).
	MaxCacheBytes int64

	// Log, if set, receives stage-progress messages instead of them being
	// printed to stdout. Callers that don't set it (e.g. the CLI) get the
	// original stdout behavior unchanged.
	Log func(string)

	// OnProgress, if set, receives structured stage progress as the job
	// runs: stepIndex (0-based, indexing into StageLabels(Denoise,
	// needsResize)) and stepPct (0-100, progress within that step). Unlike
	// Log's free-text lines, this is meant for a caller building a real
	// multi-step progress UI (a stepper: which stages are done, which is
	// active, its own percentage) rather than a single scrolling status
	// line.
	OnProgress func(stepIndex int, stepPct float64)
}

// StageLabels returns the ordered, human-readable stage labels a Process
// run with these settings will go through - e.g. for building a full
// step list upfront (before the run starts) for a progress UI. Mirrors
// stageBoundsFor's own stage plan exactly (same function it's built
// from), so the two can never drift apart.
func StageLabels(denoise, skipSilence bool, speed float64, needsResize bool) []string {
	bounds := stageBoundsFor(denoise, editStageLabel(skipSilence, speed), needsResize)
	labels := make([]string, len(bounds))
	for i, b := range bounds {
		labels[i] = b.label
	}
	return labels
}

const editMethod = "audio"

// editStageLabel returns the label of the auto-editor stage for these
// settings, or "" when that stage is not needed at all (silence kept and
// speed unchanged).
func editStageLabel(skipSilence bool, speed float64) string {
	switch {
	case !skipSilence:
		return "cutting silence with auto-editor"
	case speed != 0 && speed != 1.0:
		return "changing speed with auto-editor"
	}
	return ""
}

func (o Options) logf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	if o.Log != nil {
		o.Log(msg)
		return
	}
	fmt.Println(msg)
}

// withEncoderFallback runs fn with o.Encoder, retrying once in software
// (encoder "") if it fails and a hardware encoder was requested - passing
// ResolveEncoder's own smoke test doesn't guarantee every later encode
// succeeds too (e.g. a driver could be reset/unavailable mid-session).
func (o Options) withEncoderFallback(fn func(encoder string) error) error {
	err := fn(o.Encoder)
	if err == nil || o.Encoder == "" {
		return err
	}
	o.logf("==> hardware encoder %q failed, retrying with software libx264: %v", o.Encoder, err)
	return fn("")
}

// Stage weights: an approximate share of total wall-clock time each
// stage typically takes, used to map each stage's own real (or
// estimated, for denoise) local progress into one continuously-moving
// overall percentage and a whole-job ETA. Denoising dominates (CPU-bound
// neural net inference); splitting re-encodes video (to strip B-frames,
// see splitVideoAudio) so it's not instant but still quick relative to
// denoising; remuxing re-encodes audio to AAC so it's not instant either
// but still quick.
// These weights are estimates, not measurements — good enough to place
// stage boundaries, not a guarantee.
type stageBound struct {
	start, end float64
	label      string
}

// stageBoundsFor returns the stage plan for a run, omitting the denoise
// stage entirely when it's disabled (and giving auto-editor the reclaimed
// share), plus a trailing "resizing" stage (shrinking auto-editor's share
// to make room) when a resize/bitrate pass is actually needed.
func stageBoundsFor(denoise bool, editLabel string, needsResize bool) []stageBound {
	var bounds []stageBound
	if denoise {
		bounds = []stageBound{
			{0.00, 0.08, "splitting video and audio"},
			{0.08, 0.75, "denoising audio"},
			{0.75, 0.82, "remuxing audio with video"},
			{0.82, 1.00, editLabel},
		}
	} else {
		bounds = []stageBound{
			{0.00, 0.20, "splitting video and audio"},
			{0.20, 0.35, "remuxing audio with video"},
			{0.35, 1.00, editLabel},
		}
	}
	if editLabel == "" {
		// No auto-editor stage: the remux stage absorbs its share.
		bounds = bounds[:len(bounds)-1]
		bounds[len(bounds)-1].end = 1.00
	}
	if !needsResize {
		return bounds
	}
	last := &bounds[len(bounds)-1]
	resizeStart := last.start + (last.end-last.start)*0.85
	last.end = resizeStart
	return append(bounds, stageBound{resizeStart, 1.00, "resizing / re-encoding video"})
}

// newStageReporter builds a reporter for stage i (0-indexed into bounds),
// or a no-op if opts has no Log sink wired up by the caller in a way that
// needs live updates (it still falls back to println via logf either way).
func (o Options) newStageReporter(jobStart time.Time, bounds []stageBound, i int) *stageReporter {
	b := bounds[i]
	return &stageReporter{
		opts: o, jobStart: jobStart,
		stepIndex: i + 1, stepTotal: len(bounds),
		label:        b.label,
		overallStart: b.start, overallEnd: b.end,
	}
}

// Process runs the full split -> denoise -> auto-edit pipeline on
// opts.Input and returns the path to the final output file.
func Process(opts Options) (string, error) {
	start := time.Now()
	if opts.Margin == "" {
		opts.Margin = "0.2s"
	}
	if opts.Speed == 0 {
		opts.Speed = 1.0
	}

	ffmpegPath, err := binmgr.Resolve(binmgr.FFmpeg)
	if err != nil {
		return "", err
	}
	ffprobePath, err := binmgr.Resolve(binmgr.FFprobe)
	if err != nil {
		return "", err
	}
	deepFilterPath, err := binmgr.Resolve(binmgr.DeepFilter)
	if err != nil {
		return "", err
	}
	autoEditorPath, err := binmgr.Resolve(binmgr.AutoEditor)
	if err != nil {
		return "", err
	}

	if root, err := cache.Root(); err == nil {
		if err := cache.Sweep(root, cache.DefaultTTL); err != nil {
			fmt.Fprintf(os.Stderr, "vidpolish: cache sweep warning: %v\n", err)
		}
		if err := cache.EnforceSizeCap(root, opts.MaxCacheBytes); err != nil {
			fmt.Fprintf(os.Stderr, "vidpolish: cache size-cap warning: %v\n", err)
		}
	}

	fp, err := cache.Fingerprint(opts.Input)
	if err != nil {
		return "", fmt.Errorf("fingerprinting input: %w", err)
	}
	dir, err := cache.Dir(fp)
	if err != nil {
		return "", err
	}
	opts.logf("==> cache dir: %s", dir)

	// Duration drives every stage's progress reporting: real fractional
	// progress for ffmpeg passes (via its own -progress output), and an
	// RTF-based estimate for deep-filter (which reports no progress of
	// its own). Probed once, up front; if it fails for any reason,
	// stages just fall back to "estimating..." rather than a percentage.
	duration, _ := probeDuration(ffprobePath, opts.Input)

	videoOnly := filepath.Join(dir, "video.mp4")
	rawAudio := filepath.Join(dir, "audio.wav")
	denoisedDir := filepath.Join(dir, "denoised")

	// The split/denoise/remux stage is keyed only by the source
	// fingerprint (not by margin/speed), so concurrent Process calls on
	// the same input (e.g. several speed-variant "edit" cells started in
	// parallel) would otherwise all see it as not-yet-cached and race to
	// redo it at once. Serialize just this shared stage per fingerprint;
	// the params-dependent final cut below still runs unlocked, so
	// parallel variants proceed concurrently once the shared stage is
	// ready.
	needsResize := opts.Width > 0 || opts.Height > 0 || opts.BitrateKbps > 0
	editLabel := editStageLabel(opts.SkipSilence, opts.Speed)
	bounds := stageBoundsFor(opts.Denoise, editLabel, needsResize)
	stage := 0

	unlock := cache.Lock(fp)
	if opts.NoCache || !exists(videoOnly) || !exists(rawAudio) {
		r := opts.newStageReporter(start, bounds, stage)
		r.report(0)
		err := opts.withEncoderFallback(func(encoder string) error {
			return splitVideoAudio(ffmpegPath, opts.Input, videoOnly, rawAudio, encoder, opts.MaxThreads, duration, r.report)
		})
		if err != nil {
			unlock()
			return "", err
		}
	} else {
		opts.logf("==> using cached split video/audio")
	}
	stage++

	audioForRemux := rawAudio
	if opts.Denoise {
		var denoisedAudio string
		if opts.NoCache || !dirHasWav(denoisedDir) {
			r := opts.newStageReporter(start, bounds, stage)
			r.report(0)
			denoisedAudio, err = denoise(deepFilterPath, rawAudio, denoisedDir, duration, r.report)
			if err != nil {
				unlock()
				return "", err
			}
		} else {
			opts.logf("==> using cached denoised audio")
			denoisedAudio, err = firstWavIn(denoisedDir)
			if err != nil {
				unlock()
				return "", err
			}
		}
		audioForRemux = denoisedAudio
		stage++
	}

	// remuxed's filename encodes whether denoising ran, since the same
	// fingerprint's cache dir would otherwise mix a denoised and a raw
	// remux under one name across runs with the toggle flipped.
	remuxed := filepath.Join(dir, "remuxed.mp4")
	if !opts.Denoise {
		remuxed = filepath.Join(dir, "remuxed-nodenoise.mp4")
	}
	if opts.NoCache || !exists(remuxed) {
		r := opts.newStageReporter(start, bounds, stage)
		r.report(0)
		if err := muxVideoAudio(ffmpegPath, videoOnly, audioForRemux, remuxed, duration, r.report); err != nil {
			unlock()
			return "", err
		}
	} else {
		opts.logf("==> using cached remux")
	}
	stage++
	unlock()

	if err := cache.Touch(dir); err != nil {
		fmt.Fprintf(os.Stderr, "vidpolish: cache touch warning: %v\n", err)
	}

	editedKeyParts := []string{
		"margin=" + opts.Margin,
		"speed=" + strconv.FormatFloat(opts.Speed, 'f', -1, 64),
		"edit=" + editMethod,
	}
	if !opts.Denoise {
		editedKeyParts = append(editedKeyParts, "denoise=off")
	}
	if opts.SkipSilence {
		editedKeyParts = append(editedKeyParts, "silence=keep")
	}
	editedKey := cache.ParamsKey(editedKeyParts...)
	edited := filepath.Join(dir, "edited-"+editedKey+".mp4")

	if editLabel == "" {
		// Nothing to cut and no speed change: the remuxed file is the result.
		edited = remuxed
	} else {
		if opts.NoCache || !exists(edited) {
			r := opts.newStageReporter(start, bounds, stage)
			r.report(0)
			if err := autoEdit(autoEditorPath, remuxed, edited, opts.Margin, opts.Speed, opts.SkipSilence, r.report); err != nil {
				return "", err
			}
		} else {
			opts.logf("==> using cached auto-edit result")
		}
		stage++
	}

	// Resizing/re-encoding is a separate, optional pass kept out of
	// auto-editor's own output so leaving Width/Height/BitrateKbps unset
	// (the default) never re-encodes video that's already correct —
	// the auto-edited file is used verbatim as final.
	final := edited
	if needsResize {
		resizeKey := cache.ParamsKey(
			editedKey,
			"w="+strconv.Itoa(opts.Width),
			"h="+strconv.Itoa(opts.Height),
			"br="+strconv.Itoa(opts.BitrateKbps),
		)
		final = filepath.Join(dir, "final-"+resizeKey+".mp4")
		if opts.NoCache || !exists(final) {
			r := opts.newStageReporter(start, bounds, stage)
			r.report(0)
			editedDuration, _ := probeDuration(ffprobePath, edited)
			err := opts.withEncoderFallback(func(encoder string) error {
				return resizeVideo(ffmpegPath, edited, final, opts.Width, opts.Height, opts.BitrateKbps, encoder, opts.MaxThreads, editedDuration, r.report)
			})
			if err != nil {
				return "", err
			}
		} else {
			opts.logf("==> using cached resized result")
		}
	}
	opts.logf("==> done (100%% overall)")

	if err := os.MkdirAll(opts.OutputDir, 0o755); err != nil {
		return "", fmt.Errorf("creating output dir: %w", err)
	}
	base := strings.TrimSuffix(filepath.Base(opts.Input), filepath.Ext(opts.Input))
	finalOut := filepath.Join(opts.OutputDir, base+"-polished.mp4")
	if err := copyFile(final, finalOut); err != nil {
		return "", fmt.Errorf("copying result to output dir: %w", err)
	}

	return finalOut, nil
}

// Passthrough is the "no edit" path: it copies input verbatim (byte for
// byte, no re-encode, no denoise, no silence cut) into outputDir under the
// same "<base>-polished.mp4"-style name Process uses, so a cell can carry an
// unmodified 1:1 copy of the source forward (e.g. to an upload cell).
// The extension is kept as-is since nothing is remuxed.
func Passthrough(input, outputDir string) (string, error) {
	if err := os.MkdirAll(outputDir, 0o755); err != nil {
		return "", fmt.Errorf("creating output dir: %w", err)
	}
	ext := filepath.Ext(input)
	base := strings.TrimSuffix(filepath.Base(input), ext)
	out := filepath.Join(outputDir, base+"-original"+ext)
	if err := copyFile(input, out); err != nil {
		return "", fmt.Errorf("copying original to output dir: %w", err)
	}
	return out, nil
}

// exists reports whether path is a usable cached artifact: present and
// non-empty. A 0-byte file (e.g. left behind by an ffmpeg run that opened
// its output but failed before writing any frames) must not be mistaken
// for a valid cache hit, or a later run silently "succeeds" by copying
// that empty file through without ever re-running the failed stage.
func exists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Size() > 0
}

func dirHasWav(dir string) bool {
	files, err := wavFiles(dir)
	if err != nil {
		return false
	}
	for name := range files {
		if info, err := os.Stat(filepath.Join(dir, name)); err == nil && info.Size() > 0 {
			return true
		}
	}
	return false
}

func firstWavIn(dir string) (string, error) {
	files, err := wavFiles(dir)
	if err != nil {
		return "", err
	}
	for name := range files {
		return filepath.Join(dir, name), nil
	}
	return "", fmt.Errorf("no wav file found in %s", dir)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	return err
}
