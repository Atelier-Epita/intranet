# Sales tree, personalisation and project production (2026-12-23)

Extends [sales](../sales.md). Nothing is specific to clothing.

| Question | Decision |
|---|---|
| Catalogue | Categories form a tree. A category gives its descendants attributes, personalisation fields and accepted option groups, and default settings to new articles |
| Options | An article accepts categories as **option groups**; any article of these categories (or below) can be sold as its option, and options can have options. Optional: plain lines, variants and bundles are unchanged |
| Personalisation | Fields of type `text`, `file` or `image`, on a category or an article. Filled per line; required ones are checked when the order is confirmed, not on drafts |
| Shared designs | A line refers to a file. The same file can be used by many lines and is stored and printed once |
| Quotes and invoices | They always store the whole tree. `print` only changes the PDF: options as a tree or summed up at the end, personalisation and pictures shown or not |
| Summed-up options | Identical options become one line with quantity, unit price and VAT rate, so the PDF keeps its legal mentions. The Factur-X data keeps every line |
| Source of truth of completion | The project. `projects` owns items, tasks, groups, designs, labels and history; `sales` keeps a read-only summary fed by events |
| Amended order | The project shows that the order changed; the update is started from the project |
| Completion of an option | Each option of each unit is its own item, with its own status. A unit is complete when it and all its options are |
| Waiting | Items can be `waiting` with a reason (delivery, customer, other) |
| Light projects | A project shows only its modules. Presets choose the modules, their order and the first needs; one default preset for ordinary projects, one for sales. Hiding a module keeps its data |
| Existing data | Items made by `sales` are imported by `projects` with their IDs and codes, so printed labels keep working. Permissions `sales.item.*` become `projects.item.*` in the existing roles |
