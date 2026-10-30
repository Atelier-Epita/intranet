# Atelier screen patterns and QA

| Screen | Highest-priority jobs | Pattern | Avoid |
| --- | --- | --- | --- |
| Dashboard | Approve, return, resolve stock alerts | Task-first independent widgets | Equal-weight rainbow tiles |
| Members | Find member, check status, edit | Dense filterable table + URL slideout | Large decorative profile cards |
| Inventory | Find stock, locate item, report issue | Search-first list and context panel | Page-only search presented as global |
| Borrowing | Identify borrower, items, due date | Short step-by-step form + draft | Modal chains losing context |
| Machines | Read state and active jobs | Status-first list and details | Status color without words |
| Finance | Review pending items and money | Compact amounts, units and tables | Decorative KPIs without decisions |
| Events | Find schedule and edit event | Existing calendar + modal | New unrelated calendar widgets |
| Administration | Assign roles and review changes | Permission-aware subsections | Admin controls exposed to all |

## Visual and interaction checks

- [ ] Official logo and colors only; no generated logos or fabricated content.
- [ ] Page has one H1, clear hierarchy and grouped navigation.
- [ ] Main action obvious, 44px targets, no off-screen controls at 360px.
- [ ] Empty/error/loading/success and permissions checked.
- [ ] Data tables and filters remain keyboard accessible.
- [ ] Existing overlays preserve focus and URL state.
- [ ] French and English; no untranslated fallback keys.
- [ ] Light/dark, zoom, contrast, reduced motion and long content tested.
- [ ] Meaningful test coverage and CI commands reported honestly.
