---
name: wf-design
description: Define the UX and visual direction of any user interface (web, desktop, mobile, TUI, CLI output) from external research and baseline UX rules, and record it in docs/design.md. Use during wf-plan whenever a task adds or reshapes UI, or when the owner asks for a design direction or design review.
---

# Design

Goal: every interface starts from a deliberate, project-specific direction for how it works (UX) and how it looks (visual), grounded in real research, not generic defaults. The baseline UX rules below are a floor, not the design: each project researches its own domain and users and writes its own UX rules in `docs/design.md`. The direction is decided once per project, then extended and corrected by later tasks, so the product stays consistent.

## Steps

1. **Check existing direction.** If `docs/design.md` exists, read it. Follow it for this task (baseline UX rules it does not address still apply) and only extend it (new flows, screens, components): research just the new part, then go to step 7. Steps 2–6 in full, with the sources and template in `references/new-direction.md`, are for a project with no direction yet or no UX section. Change a part on your own when user testing, real feedback or a measurement shows it does not serve the users, and note why next to it. Rework the whole only when the owner asks or the task changes the product's audience or purpose.
2. **Understand the content and needs.** From `docs/product.md`, the request, code and docs, write down in a few lines:
   - Product type and subject matter, target users, their main jobs, how often and under what pressure (time, stress, distraction), and context (desk, on the go, at a terminal).
   - The key tasks users come to do, as journeys from start to success.
   - Platform: web, desktop, mobile, TUI or CLI.
   - Nature of the content: data-dense, content/reading, form/workflow, marketing, creative.
   - Constraints: brand assets, domain conventions and regulations, legal accessibility requirements (e.g. Taiwan government sites must pass the MODA accessibility check), dark mode, locales (zh-TW text needs CJK-capable fonts).
3. **Research UX widely before deciding.** Consult at least one source from every row of the UX table that applies, domain-specific research for this product's domain, and the real flows of 3–5 comparable products, typically 10 or more sources in total. Open only the page or section that answers a design question, and stop when new sources no longer change a decision. For each, note what applies to this project. If you cannot browse or a site needs login, say so, use another source or your knowledge of well-known products, and mark those notes 「未查證」.
4. **Study visual references.** Pick 3–5 concrete references (specific products, screens or pages) from the visual table, and note what to borrow and what to avoid. Never copy a design or brand; extract principles (hierarchy, density, type pairing, color logic).
5. **Define the UX.** Start from the baseline UX rules below, then adapt and extend them with what steps 2–3 found:
   - core journeys as numbered flows: steps, screens, success and exit points;
   - information architecture and navigation, in the users' words and mental model;
   - every screen's states: loading, empty, error, partial and success;
   - interaction and feedback: response times, undo and confirmation, validation timing;
   - visual hierarchy and signifiers: each screen's focal point, and how interactive elements and their states look;
   - forms and input, content and microcopy, responsive behavior, accessibility.
   Write project-specific rules where the domain needs them (e.g. checkout, booking, data entry under time pressure). Where the project deliberately departs from a baseline rule, write why.
6. **Compare directions.** Within what the owner chose in `docs/product.md` (its wireframe shows the purpose, not the final layout), draft two contrasting directions in one or two lines each, covering both UX (e.g. guided steps vs. one dense screen) and visuals, compare them against the users and content from step 2, and pick one. Then check the visuals against the generic traits listed in the `frontend-design` skill; revise anything that would look the same for any similar product, and say what changed.
7. **Write the direction** (zh-TW, Taiwan usage) to `docs/design.md`, using the template for a new file, and put a 3–6 line summary plus a link in the plan's 「設計方向」 section, naming the flows and screen states this task touches.
8. **Build with it.** While implementing, follow `docs/design.md` and the `frontend-design` skill. Take new screens to a polished, finished look, not the simplest version that works. `wf-verify` and `wf-review` check the result against it.

## Baseline UX rules

Every project starts here and refines them in `docs/design.md`.

### First use and guidance

- **Intuitive first use (learnability):** a first-time user completes the main task without reading any help. The rules below serve this goal; when they pull apart, choose what passes it.
- **Guide with visual hierarchy and signifiers, not text:** users see what matters and what they can do without reading instructions.
  - Hierarchy: one focal point and at most one primary action per screen. Show importance through size, weight, contrast, position and white space, and group related things by proximity. If everything is emphasized, nothing is.
  - Signifiers: what can be used looks usable. Buttons look pressable, links look like links, fields look fillable, draggable items have a handle, expandable rows a chevron, and scrollable areas show part of the next item. Static content never looks clickable.
  - State: current, selected, disabled and done are visible at a glance, never by color alone.
  - Icons: a familiar icon may stand alone with an accessible name; an unfamiliar one gets a one- or two-word label, not a sentence.
- **On-screen text:** no explanatory text by default; headings, labels and buttons carry the meaning.
  - Test: imagine the screen without its helper text. If a first-time user can still tell what it is for, what matters most and what to do next, delete the text. If not, fix the hierarchy, signifiers, name, layout or flow first, and add help only when users would otherwise enter something wrong, spend money, lose something, or miss a result the screen does not show: one sentence, next to where it matters, longer help behind 「了解更多」.
  - Never repeat: no subtitle that restates the heading, no hint or placeholder that restates the label.
  - Requirements, design rationale, feature descriptions (「此功能會…」) and developer notes belong in the docs, not on the screen.
  - Error messages, accessible names and legally required text are not subject to trimming.
- **Hover reveal** (web and desktop): show at rest only what users scan for, and reveal secondary details and actions in place on hover: a card's description, a table row's edit and delete buttons, an image's caption, a chart point's exact value. Use a tooltip only for a short label, such as an icon-only button.
  - Reveal on keyboard focus too (`:focus-within`), and keep the content open while the pointer moves onto it.
  - Cause no layout shift (reserve the space or overlay it); keep the transition short.
  - Touch has no hover: hide only under `@media (hover: hover)`; elsewhere show the content or open it with a tap.
  - Never leave users guessing: what the main task needs stays visible, and when hover hides the only way to do something, keep a cue at rest, such as a ⋯ button.
- **Never hidden** behind hover or 「了解更多」: the primary action, costs, consequences, required formats, errors.
- **Onboarding:** show value before asking for effort; ask for permissions in context; no forced tours.

### Structure and interaction

- **Consistency and conventions:** follow platform conventions users already know (Jakob's law); the same word always means the same action.
- **Navigation:** organized by users' mental model, not the code or org chart; every screen has a clear way back.
- **Recognition over recall:** visible navigation, the current location shown, key actions never hidden behind gestures alone.
- **Choices:** keep choices per step few (Hick's law); move advanced options behind progressive disclosure.
- **Natural mapping:** put a control on or beside what it changes, in the same order and direction.
- **Direct manipulation:** prefer inline editing, drag to reorder and resizing over a separate form or settings page when the change is small and easy to undo. Every drag also works with a click or tap and with the keyboard (WCAG 2.2, 2.5.7).

### Feedback, errors and forms

- **System status:** responses under 0.1 s feel instant; after about 1 s show a spinner or skeleton; beyond about 10 s show progress and a way to cancel (NN/g response-time limits).
- **Immediate feedback:** show the effect of a change in place at once: a live preview for a color, an updated total for a quantity. When the server can still refuse it, use optimistic UI: mark it pending, and roll back with an explanation on failure.
- **No blank screens:** every data view designs loading, empty (say why and offer the next action), error (what happened, how to fix, retry) and success states, each in a sentence or two.
- **User control:** prefer undo for destructive actions; confirm only when undo is impossible, naming the object and the consequence, with no default "yes"; require typing the name for severe, irreversible actions.
- **Error prevention and recovery:** constrain inputs and use sensible defaults; error messages say what went wrong and how to fix it, in plain language, next to the field, with a linked summary on long forms; never "invalid", "error occurred" or bare codes; keep what the user entered.
- **Forms:** one column, labels above fields, mark optional fields instead of required ones, validate when a field is left or on submit (not while first typing), and use the right input types and autocomplete.

### Reach and trust

- **Accessibility:** WCAG 2.2 AA: keyboard operable, visible focus never hidden, sufficient contrast, labeled controls, no puzzle-style authentication, reduced-motion support.
- **Targets:** at least 24×24 CSS px (WCAG 2.2 AA), 44×44 for touch; primary actions large and within thumb reach on mobile (Fitts's law).
- **Responsive:** works from 320 px wide (WCAG 2.2, 1.4.10) up to desktop without horizontal scrolling; layouts and tables adapt instead of shrinking.
- **Content:** plain zh-TW in the users' words, no internal jargon; buttons start with a verb and say what happens.
- **Honesty:** no dark patterns (hidden costs, confirmshaming, forced continuity, preselected upsells). Never invent proof: testimonials, user counts, ratings, customer logos and certifications appear only when real; otherwise leave that section out.

## Rules

- The owner's explicit design instructions or brand guidelines always win over references and defaults.
- The baseline UX rules never replace project research: a `docs/design.md` whose UX section only restates the baseline is incomplete.
- In Involved mode the design direction is approved together with the plan. Otherwise, record it and continue; where the `frontend-design` skill says to confirm with the client, record your assumption instead of asking.
- Keep `docs/design.md` short and decisive; it is a reference for future tasks, not an essay. `wf-docs` rules apply.
- CLI-only tasks: apply the same steps at a smaller scale (commands and flags, output layout, messages, errors, help text) following clig.dev.
