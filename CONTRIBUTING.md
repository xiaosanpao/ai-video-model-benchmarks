# Contributing to AI Video Model Benchmarks

We welcome reproducible zero-reroll test submissions for newly released AI video generation models (e.g., Seedance 3.0, Veo, Sora, Runway, Wan, Kling, PixVerse).

## Submission Requirements

To keep every row in `benchmarks/` directly comparable:

1. **Use the exact input photo**: [`assets/solar-brew-input-photo.webp`](./assets/solar-brew-input-photo.webp).
2. **Use the exact verbatim prompt** from [`prompts/solar-brew-51-letter-protocol.md`](./prompts/solar-brew-51-letter-protocol.md) with zero model-specific edits.
3. **Zero rerolls**: Score the first completed render — do not retry to hide warping or occlusion.
4. **Attach raw verification evidence**:
   - Output video resolution (`ffprobe` width × height) and wall-clock generation time in seconds.
   - Nearest-neighbor crops at `0.5s`, `1.5s`, and `2.5s` (no AI upscaling).
   - Separate counts for `warped_letters` vs `hidden_letters` summing cleanly with `score_51` (`score_51 + warped_letters + hidden_letters = 51`).

Open an Issue or Pull Request with your new CSV row and verification frames.
