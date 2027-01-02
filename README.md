# AI Video Model Benchmarks (2026) — 51-Letter Product Label Test & Real 480p Pixel Audit

[![License: CC BY 4.0](https://img.shields.io/badge/License-CC%20BY%204.0-lightgrey.svg)](./LICENSE)
[![Veo 3.1 Lite: n=3](https://img.shields.io/badge/Veo%203.1%20Lite-2027--01--02%20(n%3D3)-10b981.svg)](https://seeddance3.org/blog/google-veo-3-1-lite-51-letter-benchmark-2027)
[![Pilot Date: Dec 2026](https://img.shields.io/badge/480p%20Pilot-Dec%202026%20(n%3D1)-0ea5e9.svg)](https://seeddance3.org/blog/480p-ai-video-models-benchmark-2026)
[![Protocol: Zero Rerolls](https://img.shields.io/badge/Protocol-Zero%20Rerolls-6366f1.svg)](#methodology-51-letter-label-fidelity-pilot)
[![Free Cost Calculator](https://img.shields.io/badge/Tool-AI%20Video%20Cost%20Calculator-f59e0b.svg)](https://seeddance3.org/tools/ai-video-cost-calculator)

> **Scope & Commercial Disclosure:** The Dec 24, 2026 480p/720p SeedDance3 rows below are a **single-clip pilot (`n = 1` clip per model, zero rerolls)**, while the **Jan 2, 2027 Google Veo 3.1 Lite** rows are a **3-run multi-seed replication (`n = 3`, zero rerolls)**. **Independence & commercial disclosure:** [SeedDance3.org](https://seeddance3.org/) is a commercial multi-model workspace that sells paid credits for Seedance, Kling, PixVerse, and Grok (those clips were generated on SeedDance3.org at published VIP credit rates). **Google Veo 3.1 Lite is not sold on SeedDance3.org** and was tested independently on **Google Flow (`flow.google.com`)** using paid Google Flow credits (`5` Flow cr/clip, `15` total, `$0` external paid API spend).

**Direct Summary (Checked Dec 30, 2026):** In our single-clip, zero-reroll **SeedDance3 51-Letter Label Fidelity Pilot (`n = 1` per model)** across four budget 480p AI video models, every single clip cleared the pre-set `≥ 46/51` readability check — yet `"480p"` exported at four different pixel sizes (`752×416` to `864×496`) and varied 5.5× in render time (`31s`–`2m 49s`) and 4× in credit rate (`3`–`12 VIP cr/s`). In these `n = 1` clips, **Kling 4.5 Preview** (`50/51`, 0 warped letters in this clip) and **PixVerse V7** (`50/51`, `56s`, `9 VIP cr/s`, 1 warped `W`) tied for the highest label count, **Seedance 2.0 Mini** had the lowest credit rate and largest exported frame (`3 cr/s`, `864×496`, `48/51`), and **Grok Imagine 1.5** had the shortest render time (`31s`, `48/51`, 0 warped letters in this clip, near-silent `-62.6 dB`).

Published by the **[SeedDance3.org](https://seeddance3.org/) Benchmark Team** & **[AI Trend Kitchen (YouTube)](https://www.youtube.com/channel/UCtVQXZNhDrh39tkPs-lPn_w)** — open raw data, pixel crops, and reproducible e-commerce prompts under CC BY 4.0.

---

## Table of Contents

- [2027-01-02 Update: Google Veo 3.1 Lite 720p Multi-Run Replication (n = 3)](#2027-01-02-update-google-veo-31-lite-720p-multi-run-replication-n--3)
- [4-Model 480p Pilot Scoreboard (Dec 2026 · n = 1)](#4-model-480p-pilot-scoreboard-dec-2026--n--1)
- [Seedance 2.0 Mini: 480p vs 720p Pilot (n = 1)](#seedance-20-mini-480p-vs-720p-pilot-n--1)
- [Dec 2026 Flagship Comparison: Seedance 2.6 vs Kling 4.5 vs PixVerse V7](#dec-2026-flagship-comparison-seedance-26-vs-kling-45-vs-pixverse-v7)
- [Raw Pixel Evidence & Scorecards](#raw-pixel-evidence--scorecards)
- [Methodology: 51-Letter Label Fidelity Pilot](#methodology-51-letter-label-fidelity-pilot)
- [Quick Start: Use the Open CSV Data & Prompts](#quick-start-use-the-open-csv-data--prompts)
- [Interactive Free Tools & Full Guides](#interactive-free-tools--full-guides)
- [Frequently Asked Questions](#frequently-asked-questions)
- [Contributing & License](#contributing--license)

---

## 2027-01-02 Update: Google Veo 3.1 Lite 720p Multi-Run Replication (`n = 3`)

**Direct Verdict (Tested Jan 2, 2027 on Google Flow · `n = 3` · Zero Rerolls):** Across 3 consecutive unedited 4-second i2v runs (`1280×720` native 720p, `24 fps`, H.264) using the exact same `SOLAR BREW / COLD BREW` product photo (`1344×756`) and verbatim prompt, **Google Veo 3.1 Lite** scored **`153 / 153`** readable checks (**`51/51` on all 3 runs**, `0` warped letters, `0` hidden letters), rendered in **`40–52s`** (`44.0s` mean, `40s` median), cost **`5` Google Flow credits per 4s clip** (`15` Flow credits total, `$0` external API spend), and generated quiet native 48 kHz stereo AAC audio (`-40.4` to `-47.9 dB` mean). Full bilingual analysis with all 3 playable raw MP4 clips: **[EN Full Report](https://seeddance3.org/blog/google-veo-3-1-lite-51-letter-benchmark-2027)** · **[中文评测报告](https://seeddance3.org/zh/blog/google-veo-3-1-lite-51-letter-benchmark-2027)**.

| Run | Google Flow Edit ID | Exported Pixels (`fps`) | Length | Gen Time | Cost (Google Flow) | Audio (48 kHz Stereo AAC) | 51-Check Score | Warped / Hidden | Visual & Motion Audit |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Run 1** | `04fd35d3-f652-4420-90fd-8b3cc79cd81a` | `1280 × 720` (`24 fps`) | `4.011s` | `52s` | `5 Flow cr` | `-40.4 dB` mean / `-22.7 dB` peak | **`51 / 51`** | `0W` / `0H` | Thumb crossed center-right of gold sun emblem by `2.5s`; ~5–10° late can turn (`2.5s–3.5s`). |
| **Run 2** | `c0f8c05c-776d-4171-87a1-cb7c7b7412b1` | `1280 × 720` (`24 fps`) | `4.011s` | `40s` | `5 Flow cr` | `-47.9 dB` mean / `-25.5 dB` peak | **`51 / 51`** | `0W` / `0H` | Hand entered ~`1.5s`; thumb rested on upper-right of gold sun emblem by `2.5s`; mild rotation. |
| **Run 3** | `d8116149-c504-402a-8f62-1b601559153b` | `1280 × 720` (`24 fps`) | `4.011s` | `40s` | `5 Flow cr` | `-44.8 dB` mean / `-28.5 dB` peak | **`51 / 51`** | `0W` / `0H` | Hand entered ~`1.5s`; thumb covered right-center of gold sun emblem by `2.5s`; minimal rotation. |
| **Aggregate (`n = 3`)** | 3 consecutive clips, `0` rerolls | `1280 × 720` (`921.6k px`) | `4.011s` | **`44.0s` avg** (`40s` med) | **`15 Flow cr` total** (`1.25/s`) | **`-44.4 dB` mean** | **`153 / 153`** (`51.0` avg) | **`0W` / `0H`** | **`3/3` emblem thumb overlap**; conservative ~5–10° rotation. |

**Honest Caveats (Read Before Comparing Across Models):**
1. **Native 720p vs 480p pixel budget (>2× gap):** Veo 3.1 Lite exports native `1280×720` (`921,600 px`), more than double the pixel budget of the 480p pilot models (`312.8k–428.5k px`). Compare it first against `Seedance 2.0 Mini 720p` (`1280×720`, `n = 1`, `42/51` with `0` warped and `9` thumb-hidden letters), never as an apples-to-apples 480p result.
2. **3/3 gold sun emblem overlap:** Veo 3.1 Lite kept every letter of `SOLAR BREW` and `COLD BREW` completely untouched, yet in all 3 runs (`3/3`) the adult thumb crossed over the center-right/upper-right of the gold sun emblem by `2.5s`.
3. **Conservative ~5–10° rotation:** The can turned gently and late (`2.5s–3.5s`) compared with larger turns in other models, making front-facing typography easier to preserve.
4. **Separate credit economy & independence disclosure:** SeedDance3.org sells paid credits for Seedance, Kling, PixVerse, and Grok; Google Veo 3.1 Lite was tested independently on Google Flow (`flow.google.com`) using paid Google Flow credits (`5 Flow cr` per 4s clip = `1.25 Flow cr/s`), which are not equivalent to SeedDance3 VIP credits.

![Google Veo 3.1 Lite n=3 raw contact sheet across 0.5s, 1.5s, and 2.5s plus zoomed label crops showing 153/153 readable letters and 3/3 thumb-over-emblem overlap](./assets/veo31-lite-n3-contact-sheet.webp)

![Cross-resolution scorecard separating 720p native Veo 3.1 Lite (n=3) and Seedance 2.0 Mini 720p (n=1) from 480p single-clip pilot models (n=1)](./assets/veo31-lite-vs-pilot-scorecard.webp)

---

## 4-Model 480p Pilot Scoreboard (Dec 2026 · n = 1)

Every row below is a **single-clip (`n = 1`) run** generated on **December 24, 2026** via [SeedDance3.org](https://seeddance3.org/) from one identical product photo (`SOLAR BREW / COLD BREW`, 17 printed letters), one identical prompt, and **zero rerolls** (multi-run replication pending). Raw CSV: [`benchmarks/2026-12-solar-brew-51-letter-benchmark.csv`](./benchmarks/2026-12-solar-brew-51-letter-benchmark.csv) · Combined JSON dataset: [`benchmarks/benchmarks-2026.json`](./benchmarks/benchmarks-2026.json).

| Model (480p Setting) | VIP Credits/s | Non-VIP Clip Cost | Real Exported Pixels | Gen Time | Pilot Score (`n=1`) | Warped / Hidden (in clip) | Audio Measured | Full Write-Up |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| **Seedance 2.0 Mini** | **3 cr/s** | `12 cr` (4s · no markup ≤5s) | **`864 × 496`** (`428.5k px`) | `1m 25s` | **48 / 51** (`n=1`) | 1 warped (`B→6`), 2 hidden edge `S` | Native audio ON | [Mini 480p vs 720p](https://seeddance3.org/blog/seedance-2-0-mini-480p-vs-720p-test) |
| **Grok Imagine 1.5** | **5 cr/s** | `15 cr` (3s) | `752 × 416` (`312.8k px`) | **`31s`** | **48 / 51** (`n=1`) | **0 warped in clip**, 3 hidden by thumb | Near-silent (`-62.6 dB`) | [4-Model 480p Audit](https://seeddance3.org/blog/480p-ai-video-models-benchmark-2026) |
| **PixVerse V7** | **9 cr/s** | `34 cr` (3s) | `854 × 480` (`409.9k px`) | `56s` | **50 / 51** (`n=1`, tied) | 1 warped 3-pt `W` (`2.08s`), **0 hidden** | Native ambient audio | [PixVerse vs Kling](https://seeddance3.org/blog/pixverse-v7-vs-kling-4-5-label-text-test) |
| **Kling 4.5 Preview** | **12 cr/s** | `45 cr` (3s) | `848 × 480` (`407.0k px`) | `2m 49s` | **50 / 51** (`n=1`, tied) | **0 warped in clip**, 1 briefly hidden `S` | Native ambient audio | [PixVerse vs Kling](https://seeddance3.org/blog/pixverse-v7-vs-kling-4-5-label-text-test) |

**Key pilot observation (`n = 1`):** Selecting `"480p"` on Seedance 2.0 Mini exported **37% more pixels** (`864×496`) than Grok Imagine 1.5 (`752×416`) at 40% lower credit cost — while Kling 4.5 Preview and PixVerse V7 tied at `50/51` in this single-clip run with different trade-offs (Kling logged 0 warped letters in its clip; PixVerse rendered ~3× faster at 25% lower credit cost).

---

## Seedance 2.0 Mini: 480p vs 720p Pilot (n = 1)

Is 480p usable for product prompt drafts (and covered by the 15 one-time welcome credits on [SeedDance3.org](https://seeddance3.org/seedance-2-6)), or should you immediately pay 2× for 720p?

| Metric | Seedance 2.0 Mini · 480p (4s, `n=1`) | Seedance 2.0 Mini · 720p (4s, `n=1`) |
| --- | --- | --- |
| **Actual Exported Resolution** | `864 × 496` | `1280 × 720` (true HD) |
| **51-Letter Pilot Score (0.5s / 1.5s / 2.5s)** | **48 / 51** (`n=1`) | **42 / 51** (Inconclusive · 42 + 9 = 51) |
| **Warped Letters (in clip)** | `1` (`B→6` in 10px `COLD BREW` at `2.5s`) | **`0` warped letters in this clip** |
| **Hidden / Occluded Letters** | `2` (edge `S`) | `9` (generated thumb crossed `BREW`) |
| **VIP Credit Rate** | **3 cr/s** (`12 cr` for 4s · `15 cr` for 5s) | **6 cr/s** (`24 cr` for 4s) |
| **Non-VIP Credit Rate** | `3 cr/s` up to 5s | `30 cr` for 4s |
| **Best Role in Workflow** | Rapid framing, camera & hand-placement drafts | Crisp mobile ad renders when sub-text is `<12px` at 480p |

Watch the 5-minute side-by-side video walkthrough on YouTube: [Seedance 2.0 Mini 480p vs 720p Test](https://www.youtube.com/watch?v=lGaNzdaSI6M) · Read full post: [seeddance3.org/blog/seedance-2-0-mini-480p-vs-720p-test](https://seeddance3.org/blog/seedance-2-0-mini-480p-vs-720p-test).

---

## Dec 2026 Flagship Comparison: Seedance 2.6 vs Kling 4.5 vs PixVerse V7

Full 8-model spec and credit CSV: [`benchmarks/2026-12-flagship-specs-and-pricing.csv`](./benchmarks/2026-12-flagship-specs-and-pricing.csv).

| Feature / Metric | Seedance 2.6 ([Studio](https://seeddance3.org/seedance-2-6)) | Kling 4.5 Preview ([Studio](https://seeddance3.org/kling-4-5)) | PixVerse V7 ([Studio](https://seeddance3.org/pixverse-v7)) |
| --- | --- | --- | --- |
| **Developer** | ByteDance (Seed) | Kuaishou | PixVerse |
| **Max Native Resolution** | **True 4K** (`720p / 1080p / 4K`) | `1080p` (`480p Draft / 1080p HD`) | **2K** (`480p / 720p / 1080p / 2K`) |
| **Max Single-Pass Duration** | Up to **30s** | Up to **45s** | Up to **60s** |
| **480p Draft VIP Rate** | Mini (`3 cr/s`) or 2.5 (`9 cr/s`) | `12 cr/s` | **`9 cr/s`** |
| **720p VIP Rate** | `20 cr/s` | — | **`18 cr/s`** |
| **1080p VIP Rate** | `46 cr/s` | `45 cr/s` | **`36 cr/s`** |
| **2K / 4K VIP Rate** | `75 cr/s` (4K) | — | **`67 cr/s`** (2K) |
| **Signature Strength** | Up to **50 multimodal refs** + native 4K | Action physics, anime & `50/51` tied (`0W` in `n=1` pilot) | **60s continuous takes** + `[0.1s]` cues (`50/51` tied in `n=1` pilot) |

Full flagship guide with curated community video demos: [Seedance 2.6 vs Kling 4.5 vs PixVerse V7 (2026)](https://seeddance3.org/blog/seedance-2-6-vs-kling-4-5-vs-pixverse-v7).
Tracking **Seedance 3.0** (previewed at ByteDance's Dec 16, 2026 FORCE conference for early 2027)? See [`docs/seedance-3-release-tracker.md`](./docs/seedance-3-release-tracker.md) and the live [Seedance 3.0 Release Date & Status Tracker](https://seeddance3.org/blog/seedance-3-release-date-status-tracker).

---

## Raw Pixel Evidence & Scorecards

All crops below use **nearest-neighbor raw pixel zoom** (zero AI upscaling or post-sharpening):

![SeedDance3 4-Model 480p AI Video Benchmark Scorecard comparing Seedance Mini, Grok 1.5, PixVerse V7, and Kling 4.5](./assets/card-04-4model-benchmark.webp)

![6x raw pixel zoom comparing PixVerse V7 3-point warped W vs Kling 4.5 Preview clean text at 2.5 seconds](./assets/day1-zoom6x-25s.webp)

![Side-by-side 2.5s raw pixel comparison of Seedance 2.0 Mini 480p vs 720p on SOLAR BREW can](./assets/day2-mini-480-vs-720-zoom-25s.webp)

![Static 480p scientific baseline control showing SOLAR BREW at 20px and COLD BREW at 10px height](./assets/solar-brew-480p-baseline-control.webp)

---

## Methodology: 51-Letter Label Fidelity Pilot

Most AI video comparisons recycle marketing sheets or cherry-pick the best of 10 rerolls. Our open pilot protocol (`n = 1` clip per model to date; multi-run replication planned) enforces four reproducible controls:

1. **Fictional brand packaging (`SOLAR BREW / COLD BREW`, 17 printed uppercase letters)** — prevents models from recalling famous real logos from pre-training data.
2. **One identical prompt** — zero model-specific prompt tuning across candidates.
3. **Zero rerolls (`n = 1` initial pilot)** — the first finished clip is scored as-is, defects included.
4. **3 fixed timestamps (`0.5s`, `1.5s`, `2.5s` × 17 letters = 51 checks; pre-set readability check bar ≥ 46/51)** — strictly separates **warped** (AI glyph mutation) from **hidden** (normal physical occlusion by hand or can rotation).

Read the exact test prompt, anti-warp prompt formula, and model-specific syntax notes in [`prompts/solar-brew-51-letter-protocol.md`](./prompts/solar-brew-51-letter-protocol.md).

---

## Quick Start: Use the Open CSV Data & Prompts

Clone the dataset and inspect the benchmark tables locally:

```bash
git clone https://github.com/xiaosanpao/ai-video-model-benchmarks.git
cd ai-video-model-benchmarks

# Inspect the 51-letter 480p & 720p raw benchmark CSV
column -s, -t < benchmarks/2026-12-solar-brew-51-letter-benchmark.csv

# Inspect the 8-model flagship specs & credit rate table
column -s, -t < benchmarks/2026-12-flagship-specs-and-pricing.csv
```

Or load the benchmark directly in Python:

```python
import csv

with open("benchmarks/2026-12-solar-brew-51-letter-benchmark.csv", newline="") as f:
    for row in csv.DictReader(f):
        print(
            f"{row['model']} ({row['resolution_setting']}): "
            f"{row['exported_width']}x{row['exported_height']} | "
            f"{row['score_51']}/51 (warped={row['warped_letters']}, hidden={row['hidden_letters']}) | "
            f"{row['vip_credits_per_sec']} VIP cr/s"
        )
```

---

## Interactive Free Tools & Full Guides

- **Free [AI Video Cost & Credit Calculator](https://seeddance3.org/tools/ai-video-cost-calculator)** — Compare monthly spend, reroll multipliers (`1×–4×`), 480p draft-first savings, annual subscriptions vs non-expiring one-time packs across 8 AI video models (no login required).
- **Free [Multi-Model AI Video Prompt & Shot-List Builder](https://seeddance3.org/tools/ai-video-prompt-builder)** — Build structured prompts for Seedance 2.6 (`@image1` + beat timelines), PixVerse V7 (`[0.5s]` timestamps), Kling 4.5 scripts, and 51-letter anti-warp e-commerce label locks.
- **Full Benchmark Video Series ([AI Trend Kitchen on YouTube](https://www.youtube.com/channel/UCtVQXZNhDrh39tkPs-lPn_w)):**
  - [PixVerse V7 vs Kling 4.5: Which Keeps Label Text Readable?](https://www.youtube.com/watch?v=AC7RUmcTstY)
  - [Seedance 2.0 Mini 480p vs 720p: Is 480p Good Enough?](https://www.youtube.com/watch?v=lGaNzdaSI6M)
  - [4 Budget 480p AI Video Models Tested Side-by-Side](https://www.youtube.com/watch?v=GPmvJtCvRww)
  - [How to Turn a Storyboard into a Full AI Video (Seedance 2.6)](https://www.youtube.com/watch?v=tZbtHzpXisw)
- **Interactive Prompt Library:** [SeedDance3 Prompt Library](https://seeddance3.org/prompts) — curated Seedance 2.6, Kling 4.5, and PixVerse V7 multimodal prompt templates & shot lists.

---

## Frequently Asked Questions

### Why did "480p" export four different pixel resolutions across models?
Each model family snaps 16:9 frames to different internal spatial grids or macroblock multiples. On our 16:9 test image, Seedance 2.0 Mini exported `864×496` (428.5k px), PixVerse V7 exported standard `854×480` (409.9k px), Kling 4.5 Preview exported `848×480` (407.0k px), and Grok Imagine 1.5 exported `752×416` (312.8k px).

### Which 480p AI video models logged the fewest warped letters in the pilot?
In our single-clip pilot (`n = 1` per model, multi-run replication pending), **Kling 4.5 Preview** (`50/51`, 0 warped letters in this clip, 1 briefly hidden `S`) and **Grok Imagine 1.5** (`48/51`, 0 warped letters in this clip, 3 thumb-hidden) logged no glyph warps across the 51 checked timestamps. **PixVerse V7** tied Kling at `50/51` and rendered ~3× faster (`56s`) at 25% lower credit cost (`9 VIP cr/s`), with one warped `W` appearing from `2.08s` onward. Because `n = 1`, treat these as single-run pilot observations rather than guaranteed behavior on every prompt.

### Has ByteDance officially released Seedance 3.0 yet?
As of **December 30, 2026**, ByteDance has launched **Seedance 2.6** (Dec 16, 2026 FORCE conference) and previewed **Seedance 3.0** for **early 2027**. Live updates and our launch-day 51-letter test schedule are tracked at [seeddance3.org/blog/seedance-3-release-date-status-tracker](https://seeddance3.org/blog/seedance-3-release-date-status-tracker).

### How can I compare Seedance 2.6, Kling 4.5, and PixVerse V7 without buying separate subscriptions?
You can run all of them from one browser workspace and shared credit balance (including non-expiring one-time credit packs and automatic refunds on failed renders) at **[SeedDance3.org](https://seeddance3.org/pricing)**.

---

## Contributing & License

- **Contributing:** Want to submit reproducible 51-letter test runs for new video models (Veo, Sora, Runway, Seedance 3.0 upon launch)? Follow [`CONTRIBUTING.md`](./CONTRIBUTING.md).
- **License:** All benchmark data, CSV tables, prompt protocols, and original crops in this repository are licensed under **[CC BY 4.0](./LICENSE)** — free to cite, chart, and redistribute with attribution to `SeedDance3.org (ai-video-model-benchmarks)`.
