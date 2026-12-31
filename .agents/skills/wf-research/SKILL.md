---
name: wf-research
description: Research the product's market on the web - competitors, user feedback, trends, and relevant technology, security and regulation changes - and add dated product suggestions to docs/research-updates.md. Use for the weekly scheduled research run (「執行每週研究」), when the owner asks for research, or when Autopilot runs low on ideas.
---

# Research

Goal: a steady, sourced stream of product ideas that Autopilot and the owner can act on.

## Steps

1. **Context** — read `docs/README.md`, the product direction (`docs/product.md`, or `README.md` if it is missing), and earlier entries in `docs/research-updates.md`. Note which earlier suggestions were built (check `docs/autopilot.md` and merged PRs) so you do not repeat them.
2. **Research on the web.** This needs network access; if you have none, say so in one zh-TW line and end this skill (an Autopilot run continues with its other sources). Cover:
   - competitors and comparable products: new features, pricing, changelogs and launches; and what people use when they have no such product (a spreadsheet, a chat group, paper);
   - user feedback: reviews, app stores, forums, social posts about this product or its competitors. Weigh what people did (paid, switched, built a workaround) above what they say they want, and say how many separate people said it and when: one post is one opinion;
   - trends and technology: new versions or security advisories for the project's dependencies, platform changes; skills or open source that could now replace work this project does itself;
   - regulation, when the product touches payments, privacy, health or similar areas;
   - **other kinds of products:** describe the hardest open user problem without this product's own terms and search how unrelated products solved it. Keep an idea only if you can say what makes it work there and why that also holds here;
   - **beyond the chosen direction:** `docs/product.md` guides what gets built, not what you look at. Each time, look for other users, problems or approaches worth more than the current ones, and for evidence that the current direction is wrong. Start with the 「假設」 rows in `docs/product.md`: check the one that would change the most if wrong and has not been checked yet. If you find nothing convincing, say so instead of forcing an idea.
   Search narrowly and open only what could change a suggestion. Prefer primary sources, but a vendor's page only proves that a feature exists, not that it works well or is wanted. Cite only pages you opened, never a search snippet or memory, with link and date.
   Before you suggest something, check in the code or the app that it does not exist already, and search once for the case against it (who dropped it, who complains about it); put what you find in the reason. Write 「沒找到」 and where you looked, never 「沒有人做」.
3. **Write a new entry** at the top of `docs/research-updates.md` (zh-TW), creating the file if needed:

   ```markdown
   ## YYYY-MM-DD

   ### 本週重點
   - <2–4 條最重要的發現>

   ### 競品動態
   | 產品 | 變化 | 來源 |
   |------|------|------|

   ### 使用者回饋與趨勢
   - <發現>（[來源，YYYY-MM](URL)）

   ### 技術、資安與法規
   - <發現>（[來源，YYYY-MM](URL)）

   ### 建議
   | 建議 | 理由、來源與反面證據 | 類別 | 價值 | 成本 |
   |------|-----------|------|------|------|

   ### 方向以外的機會
   - <機會，或目前方向可能有錯的證據>（[來源，YYYY-MM](URL)）— 會改變什麼、反面證據、影響與成本；沒有就寫「無」

   ### 過往建議追蹤
   - <之前的建議> — 已實作／進行中／未採納（原因）
   ```

   Use the categories from `docs/autopilot.md` when it has them.
4. **Ship it** as a docs-only change with `wf-ship`: branch `docs/weekly-research-update`, PR into `develop`, merge (no CI, no deploy).
5. **Report** the top findings and suggestions in 3–5 zh-TW lines, including the one or two strongest opportunities beyond the direction, counting the open proposals in `docs/autopilot.md`; skip those already reported unless something changed. This informs the owner: do not ask for a decision or wait for one.

## Weekly schedule

Set this up when the owner asks for weekly research or when Autopilot starts. If your environment can create recurring scheduled tasks (e.g. Claude Code cloud), make sure exactly one weekly task exists for this repository that sends 「執行每週研究」. Record its name and id under 排程 in `docs/autopilot.md`, or, if the project has no such file, on a 「排程」 line at the top of `docs/research-updates.md`. If your environment cannot schedule, write 「無」 there and tell the owner the research only runs when asked.

## Rules

- Suggestions are ideas, not commitments: Autopilot decides within the direction, and only the owner changes who the product serves, the problem it solves and 「不要做」.
- Never copy competitors' designs, text or brand; describe what users need instead.
