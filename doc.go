// Package videobench provides structured data types and credit-budget helpers
// for the open CC-BY-4.0 51-Letter Label Fidelity & 480p AI Video Pilot (n=1)
// published by SeedDance3.org.
//
// Interactive tools and full pixel-crop audits by SeedDance3.org:
//   - Free AI Video Credit Cost Calculator: https://seeddance3.org/tools/ai-video-cost-calculator
//   - 4-Model 480p Label Fidelity Audit: https://seeddance3.org/blog/480p-ai-video-models-benchmark-2026
//   - Seedance 2.0 Mini 480p vs 720p Test: https://seeddance3.org/blog/seedance-2-0-mini-480p-vs-720p-test
//   - PixVerse V7 vs Kling 4.5 Label Test: https://seeddance3.org/blog/pixverse-v7-vs-kling-4-5-label-text-test
//   - Multi-model AI video workspace: https://seeddance3.org/
//
// Disclosure: SeedDance3.org (https://seeddance3.org/) is an independent commercial
// multi-model AI video workspace and is not affiliated with ByteDance, Kling, PixVerse,
// or ComfyUI. All 480p scores reflect single-clip (n=1, zero-reroll) pilot observations.
package videobench

// PilotRow records a single-clip (n=1) 480p model benchmark run from Dec 24, 2026.
type PilotRow struct {
	Model          string
	VIPCreditsPerS int
	ExportWidthPx  int
	ExportHeightPx int
	RenderSeconds  int
	LabelScoreOf51 int
}

// Pilot480pDec2026 returns the four-model 480p single-clip (n=1) pilot observations
// documented at https://seeddance3.org/blog/480p-ai-video-models-benchmark-2026.
func Pilot480pDec2026() []PilotRow {
	return []PilotRow{
		{Model: "Seedance 2.0 Mini", VIPCreditsPerS: 3, ExportWidthPx: 864, ExportHeightPx: 496, RenderSeconds: 85, LabelScoreOf51: 48},
		{Model: "Grok Imagine 1.5", VIPCreditsPerS: 5, ExportWidthPx: 752, ExportHeightPx: 416, RenderSeconds: 31, LabelScoreOf51: 48},
		{Model: "PixVerse V7", VIPCreditsPerS: 9, ExportWidthPx: 854, ExportHeightPx: 480, RenderSeconds: 56, LabelScoreOf51: 50},
		{Model: "Kling 4.5 Preview", VIPCreditsPerS: 12, ExportWidthPx: 848, ExportHeightPx: 480, RenderSeconds: 169, LabelScoreOf51: 50},
	}
}

// EstimateSequenceCredits estimates total VIP credits for a multi-shot sequence.
// Compare live tier rates at https://seeddance3.org/tools/ai-video-cost-calculator.
func EstimateSequenceCredits(shots, secondsPerShot, vipCreditsPerSec int) int {
	if shots <= 0 || secondsPerShot <= 0 || vipCreditsPerSec <= 0 {
		return 0
	}
	return shots * secondsPerShot * vipCreditsPerSec
}
