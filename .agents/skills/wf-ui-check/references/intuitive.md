# Intuitive-use check

A cognitive walkthrough of the running app as a first-time user, with causes named by Don Norman's design principles. It covers whole tasks, not single screens.

## Steps

1. **Pick the tasks** — the ones the owner names; otherwise the 2–4 main tasks in `docs/product.md` or `docs/design.md`. Write each as a goal in the user's words (「找出上週的報價單，改金額後寄給客戶」), never as a path through the menus. Note who the user is, what they already know, the device and the start screen.
2. **First glance.** Look at the start screen's screenshot before anything else and write down what the screen is for, what matters most and what you would press first. Compare with what the task needs.
3. **Walk it blind.** Drive a real browser at the size this user has. Before each action take a screenshot and choose from what is visible only: no route names, selectors, code or design docs to find the way. If you built the screen or have read its code, give the walk to a subagent that gets only the URL, the persona, the goal and a test account, plus this file. Without subagents, do it yourself and say in the report that you knew the screen.
4. **Answer four questions at every step**, each with evidence from the screenshot:
   1. Does the user know what to do now?
   2. Do they notice the control for it, without scrolling or opening things to hunt?
   3. Do its look and name say what will happen?
   4. After acting, do they see that it worked and what comes next?

   Every "no" is a finding. So is each wrong turn, hesitation between similar choices, dead end, surprise, and tooltip or help text you needed. Keep going after a wrong turn the way the user would; record how they get back. After three failed tries at one step, record the task as 未完成; you may then go on only to find more problems.

   Once the walk is recorded, you may read the code to confirm a cause or name the file to change; say so in the report.
5. **Make one mistake per task**: a wrong value, going back halfway, or leaving and returning. Check that it is prevented or easy to undo, and that input survives. It does not count as a wrong turn.
6. **Name the cause**, then compare with `docs/design.md` (if there is one) and the baseline UX rules in `wf-design`:

   | Principle | Broken when |
   |---|---|
   | Discoverability | a needed action is hidden in a menu, on hover, below the fold or behind a gesture |
   | Signifier | something usable looks static, or something static looks usable |
   | Feedback | an action shows no result, a late one, or one in the wrong place; input is lost without warning; two screens disagree |
   | Mapping | a control sits away from what it changes, or its order or direction is unexpected |
   | Constraint | an invalid or harmful choice is offered, or an action with consequences cannot be undone |
   | Conceptual model | names, order or behavior differ from how the user thinks of the job, or from the rest of the product |
   | Hierarchy | the next step does not stand out from the rest |

7. **Suggest the fix** in this order: remove the step, choose a better default, change layout or hierarchy, make the signifier clearer, rename. Added explanatory text is the last resort.

## Report (zh-TW)

```markdown
### 直覺性檢查結果
使用者：<角色>｜裝置：<寬度>｜獨立性：<由不知情的子代理走查／檢查者已熟悉畫面>

| 任務 | 結果 | 步數（最短） | 走錯次數 |
|------|------|--------------|----------|
| <目標> | 直接完成／繞路完成／看說明才完成／部分完成／未完成 | 8（5） | 1 |

第一眼：<以為這是什麼、會先按哪裡、跟任務是否一致>

| # | 嚴重度 | 任務與步驟 | 使用者的反應 | 原因 | 建議修法 |
|---|--------|-----------|-------------|------|----------|
| 1 | 嚴重／一般／輕微 | 改金額，第 3 步 | 「我以為按了就存好了」 | 回饋（feedback）：按下後畫面沒變 | <改哪裡、怎麼改> |

- 做得好、應保留：...
- 沒走到的任務與原因：...
```

嚴重 = the user cannot finish, ends with a wrong result without noticing, or loses data; 一般 = a wrong turn or a real pause; 輕微 = a brief doubt. End with this line: 「AI 模擬新手只能先抓出明顯問題，不能取代真人試用。」
