package server

import (
	"encoding/json"
	"math"

	"vidpolish/internal/binmgr"
	"vidpolish/internal/pipeline"
	"vidpolish/internal/store"
)

// ProbeResolution returns a video file's width/height, or 0,0 if unknown.
func ProbeResolution(path string) (int, int) {
	if path == "" {
		return 0, 0
	}
	ffprobePath, err := binmgr.Resolve(binmgr.FFprobe)
	if err != nil {
		return 0, 0
	}
	info, err := pipeline.ProbeVideoInfo(ffprobePath, path)
	if err != nil {
		return 0, 0
	}
	return info.Width, info.Height
}

// DefaultEditParamsJSON returns the default profile resolved against the
// given source video's resolution, as an edit-cell params_json string.
// ok is false if no default profile is set (or it can't be parsed), in
// which case callers keep their own fallback.
func DefaultEditParamsJSON(db *store.DB, sourcePath string) (string, bool) {
	p, err := db.GetDefaultProfile()
	if err != nil || p == nil {
		return "", false
	}
	var pp ProfileParams
	if err := json.Unmarshal([]byte(p.ParamsJSON), &pp); err != nil {
		return "", false
	}
	w, h := 0, 0
	if pp.ScalePct > 0 && pp.ScalePct < 100 {
		w, h = ProbeResolution(sourcePath)
	}
	b, err := json.Marshal(ResolveProfile(pp, w, h))
	if err != nil {
		return "", false
	}
	return string(b), true
}

// ResolveProfile converts a ProfileParams template into concrete EditParams
// by resolving ScalePct against a source video's actual resolution.
// ScalePct <= 0 or >= 100, or an unknown (<= 0) source resolution, leaves
// Width/Height at 0, meaning "keep original" — the same convention EditParams
// itself uses.
func ResolveProfile(pp ProfileParams, sourceWidth, sourceHeight int) EditParams {
	ep := EditParams{
		Margin:      pp.Margin,
		Speed:       pp.Speed,
		BitrateKbps: pp.BitrateKbps,
		LockAspect:  pp.LockAspect,
		SkipDenoise: pp.SkipDenoise,
		SkipSilence: pp.SkipSilence,
	}
	if pp.ScalePct > 0 && pp.ScalePct < 100 && sourceWidth > 0 && sourceHeight > 0 {
		ep.Width = int(math.Round(float64(sourceWidth) * pp.ScalePct / 100))
		ep.Height = int(math.Round(float64(sourceHeight) * pp.ScalePct / 100))
	}
	return ep
}

// DeriveProfileParams builds a ProfileParams template from an existing
// cell's EditParams, expressing its Width against sourceWidth as a
// percentage. If the source resolution is unknown (sourceWidth <= 0) or the
// cell has no resize set, ScalePct is left 0 rather than guessed.
func DeriveProfileParams(ep EditParams, sourceWidth, sourceHeight int) ProfileParams {
	pp := ProfileParams{
		Margin:      ep.Margin,
		Speed:       ep.Speed,
		BitrateKbps: ep.BitrateKbps,
		LockAspect:  ep.LockAspect,
		SkipDenoise: ep.SkipDenoise,
		SkipSilence: ep.SkipSilence,
	}
	if ep.Width > 0 && sourceWidth > 0 {
		pp.ScalePct = math.Round(float64(ep.Width) / float64(sourceWidth) * 100)
	}
	return pp
}
