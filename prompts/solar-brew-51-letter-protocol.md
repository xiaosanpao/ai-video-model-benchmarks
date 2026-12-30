# SeedDance3 51-Letter Product Label Benchmark Protocol & Anti-Warp Prompts

This document contains the exact reproducible test rules, reference prompt, and e-commerce anti-warp prompt patterns behind our December 2026 **single-clip pilot (`n = 1` per model, zero rerolls; multi-run replication pending)** on [SeedDance3.org](https://seeddance3.org/). **Commercial disclosure:** SeedDance3.org sells paid credit access to all models tested; clips were generated at published VIP rates.

> Interactive version with one-click copy & model presets: **[Multi-Model AI Video Prompt & Shot-List Builder](https://seeddance3.org/tools/ai-video-prompt-builder)**

---

## 1. Benchmark Rules (Zero Rerolls)

![SeedDance3 51-Letter Label Fidelity Benchmark Protocol](../assets/card-01-test-rules.webp)

1. **Reference Input Photo:** One 16:9 (`1344 × 756`) matte-black cold-brew beverage can featuring a fictional brand name:
   - Line 1: `SOLAR BREW` (9 letters, `20px` tall when downscaled to `854×480`)
   - Line 2: `COLD BREW` (8 letters, `10px` tall when downscaled to `854×480`)
   - **Total printed letters:** `17`
   - Reference asset: [`assets/solar-brew-input-photo.webp`](../assets/solar-brew-input-photo.webp)
2. **Identical Prompt Across All Models:** No model-specific prompt rewrites, negative prompt hacks, or parameter cherry-picking.
3. **Zero Rerolls:** Score the very first finished render, flaws included.
4. **3 Fixed Checkpoints (`51` Total Letter Checks):**
   - Extract raw frames at `0.5s`, `1.5s`, and `2.5s` (`17 × 3 = 51`).
   - Inspect with **nearest-neighbor raw pixel zoom** (no AI upscaling).
   - **Pre-set readability check bar:** `≥ 46 / 51` readable letters (single-clip pilot rubric; multi-run replication pending).
   - **Strict Defect Classification:**
     - **Warped (`warped_letters`):** AI-hallucinated glyph distortion (e.g., `B → 6`, three-point `W`).
     - **Hidden (`hidden_letters`):** Physical occlusion by hand/thumb or can rim rotation — tracked separately so occlusion isn't mislabeled as typography hallucination.

---

## 2. Exact Verbatim Test Prompt Used

```text
Photorealistic studio product video. The camera slowly pushes in on the matte-black SOLAR BREW cold brew can standing on a dark slate slab. One adult hand enters from the right, holds the can by its sides without covering the label, and turns it slightly left and back. The gold sun emblem and the words SOLAR BREW and COLD BREW stay unchanged and readable. Condensation catches warm amber rim light. One continuous shot, no cuts. Quiet room tone and a soft sound of the can moving on stone. No music, no speech, no added text.
```

---

## 3. Anti-Warp Product Video Prompt Formula (E-Commerce Ready)

Based on failure patterns observed in our 4-model benchmark (thumb crossing the front label in Mini 720p & Grok 1.5; edge `S` clipping during rotation in Mini 480p & Kling 4.5; `W` mutation at 2.08s in PixVerse V7), add these 4 guardrails to commercial product prompts:

1. **Restrict hand contact zone explicitly:** `"hand holds only the bottom rim / base of the bottle, fingers never cross the printed label"` (reduces thumb-occlusion rerolls dramatically).
2. **Cap rotation angle:** `"rotates no more than 15 degrees left and returns to center"` (prevents edge letters from clipping past the cylinder rim).
3. **Lock exact brand string + forbid overlays:** `"the printed text 'YOUR BRAND' stays unchanged and sharply legible; no added text, no watermarks, no cuts."`
4. **Draft at 480p first, then upscale winners:** Verify hand path and framing on **Seedance 2.0 Mini (`3 cr/s`)** or **Grok 1.5 (`5 cr/s`)** before spending `20–75 cr/s` on 720p/1080p/4K finals.

---

## 4. Model-Specific Syntax Cheat Sheet

### Seedance 2.6 (Multi-Reference + Beat Timeline)
```text
@image1 is for the matte-black product bottle and printed label only. Do not copy its background.
@audio1 is for subtle studio ambient tempo only.
0-4s: Slow 85mm push-in on dark slate counter with warm amber rim light.
4-10s: Hand lifts the bottle by the bottom rim and tilts 10 degrees; printed label stays sharp and readable.
10-15s: Bottle returns cleanly to center frame, water droplets catching light. One continuous shot, no cuts.
```

### PixVerse V7 (Precision `[0.1s]` Timestamp Cues · Up to 60s)
```text
[0.0s] Static macro shot of matte-black cold brew can on dark wet slate, warm rim light.
[1.5s] Slow dolly-in begins while condensation shimmers on the aluminum surface.
[3.0s] Hand enters from right holding only the base rim, turning the can 10 degrees left without covering any letters.
[5.0s] Can settles back to hero angle; text remains crisp and unchanged. No added text or cuts.
```

### Kling 4.5 Preview (480p Draft → 1080p HD Script)
```text
Photorealistic 35mm commercial product shot, one continuous take, no cuts.
Subject: Matte-black cold brew can resting on dark slate.
Action: Camera pushes smoothly forward as one hand grips the lower base from the right and gently rotates the can 10 degrees left and back without touching the front typography.
Lighting & Audio: Warm amber key rim light, crisp condensation reflections, soft stone contact foley, no dialogue or background music.
```

Try all three syntax presets interactively at **[seeddance3.org/tools/ai-video-prompt-builder](https://seeddance3.org/tools/ai-video-prompt-builder)** and estimate per-project credit budgets at **[seeddance3.org/tools/ai-video-cost-calculator](https://seeddance3.org/tools/ai-video-cost-calculator)**.
