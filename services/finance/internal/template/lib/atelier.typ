// Helpers of the intranet for quote templates. Import with: #import "atelier.typ": *
// The intranet writes this file next to main.typ: a template cannot replace it.

/// The quote to print. Amounts, dates and quantities are ready to print.
#let quote = json("data.json")

// An empty area that Documenso fills. Sizes are absolute lengths.
#let _field(kind, width, height) = box(width: width, height: height, place(top + left, context {
  let at = here().position()
  [#metadata((
    type: kind,
    page: at.page,
    x: at.x / page.width * 100,
    y: at.y / page.height * 100,
    width: width.to-absolute() / page.width * 100,
    height: height.to-absolute() / page.height * 100,
  )) <atelier-field>]
}))

/// Where the customer signs (required, once).
#let signature-field(width: 57mm, height: 15mm) = _field("SIGNATURE", width, height)
/// The date of the signature (required, once).
#let date-field(width: 24mm, height: 5mm) = _field("DATE", width, height)
/// The city the customer types (required, once).
#let city-field(width: 20mm, height: 5mm) = _field("TEXT", width, height)
