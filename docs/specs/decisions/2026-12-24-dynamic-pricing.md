# Prices and variants (2026-12-24)

Extends [sales](../sales.md) and the [sales tree](./2026-12-23-sales-tree.md). Nothing is specific to clothing.

| Question | Decision |
|---|---|
| Combinations | A variant is one combination of axis values (size and colour…). A combination without a variant does not exist: there is no separate list of exclusions |
| Presets | An attribute of a category marked `variant` becomes an axis of its new products, with its usual values. A product can replace these values |
| Overriding | A subcategory replaces an inherited attribute, field, option group or default by declaring it again, at any level |
| Supplier cost | On the product, and on a variant when it differs. Excluding VAT |
| VAT on purchases | A rate, inherited from the category, added to the cost. An association under the "franchise en base" (CGI art. 293 B) charges no VAT and recovers none, so this VAT is an expense. 0 for an organisation that recovers it |
| Sale price | A rule: typed, cost plus an amount, cost plus a percentage, or inherited (variant → product → closest category). Markups apply to the cost with the VAT that is not recovered |
| Changing a rule | Products following a category change price at once. Saved orders keep their prices |
| Missing cost | A computed price without a cost is refused when the product is saved. If the category stops having a rule, the last saved price applies |
| Former price differences | Replaced at startup by a fixed price on the variant, so that no price changes |
| Pictures of a variant | A file names axis values: one colour, or one exact combination |
| Units | A list of usual units, and free text for the others |
| Categories page | Removed: the catalogue tree does everything, with a window to restore deleted categories |
