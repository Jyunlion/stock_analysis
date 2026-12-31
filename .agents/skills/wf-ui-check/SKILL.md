---
name: wf-ui-check
description: Check a UI on demand, in two ways. Screens - alignment, spacing, overflow, truncation, overlap, responsive breakpoints, cross-browser, layout shift, FOUC, empty states, visual hierarchy, consistency, contrast, touch targets, accessibility, dead controls, Chinese line breaks, needless text and generic AI look, by measuring the running app and looking at screenshots. Intuitive use - walk the main tasks as a first-time user and find where and why they get stuck. Reports in zh-TW without changing code. Use only when the owner asks, e.g. 「檢查畫面」「檢查版面」「有沒有跑版」「UI 檢查」「檢查直覺性」「好不好懂」.
---

# UI check

Goal: find what looks broken or is hard to use, with evidence. This skill checks and reports; it changes no product code unless the owner also asks for fixes.

## Which check

- 「檢查畫面」「檢查版面」「跑版」: the screen check, in the steps below.
- 「檢查直覺性」「好不好懂」「會不會用」: the intuitive-use check. Follow steps 1 and 2 below for access and safety, then `references/intuitive.md` instead of the rest.
- Both, or 「完整檢查」「UI 檢查」 with nothing more specific: run the two at the same time and give one report with one numbering.

## Steps for the screen check

1. **Scope** — the pages the owner names; otherwise every main screen in `docs/design.md` or the router, saying which you left out. Include signed-in pages, and one page per dynamic route.
2. **Start the app** with test data (Commands in `AGENTS.md`), or use staging. Never production data, real payments, or real emails and messages. The screen check writes nothing: the script clicks each control but lets only GET requests out (use `--no-press` if the app writes through GET links or WebSockets). The intuitive-use check may write, on test data only, because it finishes the tasks.
3. **Measure** with the bundled script, run from a directory where `playwright` and `axe-core` are installed. If the project lacks either, install them in a temporary directory outside the repo and run from there, so the project gets no new dependency:

   ```bash
   node <repo>/.agents/skills/wf-ui-check/scripts/measure.mjs --base http://localhost:3000 --out <temp dir> /path /other
   ```

   It opens each page at 320, 360, 768 and 1280 px and on both sides of every CSS breakpoint it finds, repeats phone and desktop in WebKit (Safari's engine), then at desktop width clicks, tabs to and hovers the controls visible at first load, and writes `report.json` and screenshots. `--state <file>` passes a Playwright login state; `--help` lists the rest. Keep the output and any login state out of the repo.
4. **Look at the screenshots.** Measurements are candidates, not verdicts: open the screenshot behind each one and drop what is intended (a badge on a card's corner, a carousel, a control that already shows its result). Then judge what the script cannot, using the table below.
5. **Try the hard cases** on the main screens: no data, one item, many items, very long names and numbers, an error, a slow load, and opened menus and dialogs, whose controls the script does not reach. Use test data or intercepted responses (Playwright `page.route`).
6. **Report** with the template below. Merge the same cause into one finding, worst first.

## What to check

| Group | Item | Script | Look for |
|---|---|---|---|
| Layout | Alignment | `alignment` | text, buttons and numbers share a line; numbers in a column align right |
| | Spacing | `spacing` | equal gaps between equal things, larger gaps between groups |
| | Overflow | `overflow` | content past its box or the screen, sideways scrolling |
| | Truncation | `truncation` | cut text that users need, with no way to read all of it |
| | Overlap | `overlap` | elements covering each other; sticky and fixed bars hiding content or the last item |
| Devices | Responsive | all, per width | each width looks designed, not just squeezed |
| | Breakpoints | both sides of each | nothing jumps, disappears or doubles at the switch |
| | Cross-browser | `webkit` screenshots | differences from Chromium at the same width |
| Loading and states | Layout shift | `layout-shift` | content that moves while loading |
| | FOUC | `*-early.png` | the first frame unstyled or clearly different from the final one |
| | Empty state | no | says why it is empty and offers the next action |
| Usability | Visual hierarchy | no | the most important thing stands out first; one primary action |
| | Consistency | `buttonLooks` | same kind of button, same look on every page |
| | Contrast | `contrast` | text over images and gradients, where the number is an estimate; dark mode if there is one |
| | Touch target | `touch-target` | main actions large and within thumb reach |
| Function | Accessibility | `accessibility`, `keyboard`, `focus` | everything works with the keyboard, with a visible focus; controls and fields have names |
| | Dead controls | `dead-control` | things that look usable and do nothing |
| Content and quality | Line breaks | `line-break` | headings, buttons and labels that leave one or two characters on the last line, split a word or wrap when they should not |
| | Needless text | `texts` in the report | each text passes the on-screen text test in `wf-design`; no repeats of a heading, no developer notes |
| | Basics | `image`, `small-text`, `heading`, `hover-shift` | broken or stretched images, text under 12 px, headings no stronger than body text, neighbors that jump on hover |
| | Generic AI look | no | see below |

**Generic AI look** — signs that nobody chose the design: purple-to-blue gradients, gradient text, glows and glass blur as decoration; cards inside cards; rows of equal cards with icon, title and one line; an icon tile or small label above every heading; a colored bar down one side of a card; big number with a tiny label as filler; emoji as icons; slogans that fit any product. One sign the product has a reason for is fine; report several together, or any that contradicts `docs/design.md`, and suggest what this product would do instead (`frontend-design`).

Judge against `docs/design.md` first, then the baseline UX rules in `wf-design`.

## Report (zh-TW)

```markdown
### 畫面檢查結果
範圍：<頁面>｜寬度：<寬度>｜瀏覽器：<Chromium、WebKit>

| # | 嚴重度 | 項目 | 頁面與位置 | 問題 | 建議修法 |
|---|--------|------|-----------|------|----------|
| 1 | 嚴重／一般／輕微 | 溢出（overflow） | `/cases` 360px，案件卡片 | <看到什麼、量到多少> | <改哪個檔案、怎麼改> |

- 沒問題的項目：...
- 沒檢查的項目與原因：...
```

嚴重 = blocks or misleads a task, 一般 = clearly looks wrong, 輕微 = polish. Show screenshots of the worst findings if your tool can. End by saying the owner can reply 「修正 1、3」 or 「全部修正」; fixes then follow the normal workflow, and you run this check again on the changed pages.

## Rules

- Screen check: account for all 21 items: a finding, no problem, or not checked with the reason. Never report an item as fine without having looked.
- WebKit on Linux is close to Safari, not identical: real iPhone behavior (toolbars, keyboard, notch) stays unchecked, so say so.
- Not a web UI (native, desktop, terminal): skip the script and Playwright and check the same items from the platform's own screenshots.
