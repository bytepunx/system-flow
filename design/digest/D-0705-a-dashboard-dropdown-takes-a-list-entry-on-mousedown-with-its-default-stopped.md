---
id: D-0705
title: "A dashboard dropdown takes a list entry on mousedown, with its default stopped, not on click, since Svelte's a11y lint refuses a click handler on an option, and its box is named by a label with for= rather than a wrapping label"
kind: decision
sources: [S-0872, T-3718]
topics: [flaiover, dashboard, sveltekit]
paths: [flaiover/src/lib/components/TouchesInput.svelte, flaiover/src/lib/components/NewItemForm.svelte, flaiover/src/lib/components/ItemEditor.svelte]
date: 2026-12-05
status: active
absorbed_by: ""
asked_again: []
cited: []
---

# D-0705 A dashboard dropdown takes a list entry on mousedown, with its default stopped, not on click, since Svelte's a11y lint refuses a click handler on an option, and its box is named by a label with for= rather than a wrapping label

S-0872 gave the dashboard's touches box a completion list, `TouchesInput.svelte`, used by both the new-item form and the item editor (T-3718). From S-0872's Decisions (`wip/archive/agents/S-0872.md`):

> T-3718 takes a list entry on mousedown, not click: Svelte's a11y lint refuses a click handler on an option, and the box keeps focus. Nothing is highlighted when the list opens, so Enter still submits and Tab still moves focus until the user arrows into the list. Both forms now use a label with for= instead of a wrapping label, so the options are not read as part of the box's name. No examples file: components.examples does not require one for a new component.

So a dashboard component that offers a list of options under a text box:

- takes an option on `onmousedown`, stopping its default so the box keeps focus, rather than `onclick`, which svelte-check's a11y rule refuses on an element with `role="option"`;
- opens the list with nothing highlighted, so Enter and Tab keep their meaning until the user arrows into it;
- names the box with `<label for=…>`, not a label wrapped around it, so a screen reader does not read the options as part of the box's name.
