// Quote template of L'Atelier. The available data is described in the finance documentation.
#import "atelier.typ": *

#let ink = rgb("#26385e")
#let yellow = rgb("#ffc71e")
#let slate = rgb("#5c6a86")
#let rule = rgb("#e7e7f3")

#set document(title: "Devis " + quote.number, author: quote.seller.name)
#set page(
  paper: "a4",
  margin: (left: 9.3mm, right: 9.2mm, top: 12mm, bottom: 17mm),
  footer: align(right, context text(8.5pt, counter(page).display("1/1", both: true))),
)
#set text(font: "Roboto", size: 9pt, fill: ink, lang: "fr")
#set par(leading: 0.72em, spacing: 0.72em)

// Header: logo, title and customer
#grid(
  columns: (1fr, 1fr),
  image("logo.png", width: 39.7mm),
  align(right)[
    #text(24pt, yellow, weight: "bold")[Devis]
    #v(1.5mm)
    *#quote.buyer.name* \
    #for l in quote.buyer.address [#l \ ]
    #if quote.buyer.siren != "" [N° SIREN : #quote.buyer.siren \ ]
    #if quote.buyer.vat_number != "" [N° TVA : #quote.buyer.vat_number]
  ],
)
#v(2mm)
#line(length: 100%, stroke: 0.7pt + rule)
#v(3mm)

// Seller and details of the quote
#let label(body) = text(10.5pt, slate, weight: "bold", body)
#let badge(status) = box(
  fill: if status.positive { rgb("#d6f7eb") } else { rgb("#e5e7eb") },
  radius: 0.8mm,
  inset: (x: 2.1mm, y: 1mm),
  text(6.8pt, if status.positive { rgb("#1cb158") } else { slate }, weight: "bold", status.label),
)
#grid(
  columns: (1fr, auto),
  [
    *#quote.seller.name* \
    #if quote.seller.email != "" [#quote.seller.email \ ]
    #for l in quote.seller.address [#l \ ]
    #if quote.seller.siret != "" [N° SIRET : #quote.seller.siret \ ]
    #if quote.seller.vat_number != "" [N° TVA : #quote.seller.vat_number]
  ],
  align(right, {
    let rows = ()
    if quote.status != none { rows.push(label[Statut] + h(3.6mm) + badge(quote.status)) }
    if quote.number != "" { rows.push(label[N° du document] + h(3.6mm) + [*#quote.number*]) }
    rows.push(label[Date d'émission] + h(3.6mm) + [*#quote.issue_date*])
    rows.push(label[Date de validité] + h(3.6mm) + [*#quote.valid_until*])
    stack(spacing: 1.7mm, ..rows)
  }),
)
#if quote.subject != "" [
  #v(2mm)
  *Objet : #quote.subject*
]
#v(4mm)

// Lines: options are indented under their article, or summed up under a heading of their own
#set table.cell(breakable: false)
#let head(body) = text(yellow, weight: "bold", body)
// The defaults print the quote of an intranet that does not know these fields yet.
#let lines = quote.lines.enumerate(start: 1).map(((i, l)) => (number: str(i), level: 0, section: "", full_details: l.details) + l)
#let pictures = quote.at("pictures", default: ())
#let number-width = if lines.any(l => l.number.len() > 3) { auto } else { 9mm }
#let line-row(l) = {
  let details = (l.full_details, l.discount, l.vat_rate).filter(s => s != "")
  let weight = if l.level == 0 { "bold" } else { "regular" }
  // A row that may not fit on a page is allowed to break.
  let cell(body) = table.cell(breakable: l.full_details.len() > 1500, body)
  (
    cell(text(9.5pt, rgb("#8892a6"), weight: weight, l.number)),
    cell(pad(left: 4mm * l.level, {
      text(9.5pt, weight: weight, l.title)
      if details.len() > 0 {
        linebreak()
        text(6pt, slate, style: "italic", details.join("\n"))
      }
    })),
    ..(l.unit, l.quantity, l.unit_price, l.total).map(s => cell(text(9.5pt, s))),
  )
}
#let options = lines.filter(l => l.section == "options")
#table(
  columns: (number-width, 1fr, auto, auto, auto, auto),
  align: (center, left, right, right, right, right),
  inset: (x: 1.6mm, y: 2.4mm),
  stroke: (_, y) => (bottom: 0.7pt + if y == 0 { yellow } else { rule }),
  table.header(
    head[\#], head[Désignation et description], head[Unité], head[Quantité], head[Prix unitaire], head[Montant HT],
  ),
  ..for l in lines.filter(l => l.section == "") { line-row(l) },
  ..if options.len() > 0 { (table.cell(colspan: 6, inset: (x: 1.6mm, top: 4mm, bottom: 2mm), align: left, label[Options]),) },
  ..for l in options { line-row(l) },
)

#if quote.notes != "" {
  v(1mm)
  text(8pt, quote.notes)
}
#v(3mm)

// Payment conditions, totals and signature, kept on one page
#block(breakable: false, grid(
  columns: (1fr, 1fr),
  {
    set par(spacing: 2.6mm)
    text(12pt, weight: "bold")[Conditions de paiement]
    parbreak()
    [*Délai de paiement*]
    parbreak()
    quote.payment.delay
    parbreak()
    [*Pénalité de retard*]
    parbreak()
    block(width: 85mm, quote.payment.late_penalty)
  },
  {
    let row(name, value, strong: false) = {
      let weight = if strong { "bold" } else { "regular" }
      (text(weight: weight, name), text(weight: weight, value))
    }
    table(
      columns: (1fr, auto),
      align: (left, right),
      stroke: none,
      fill: rgb("#fffdf6"),
      inset: (x: 3.2mm, y: 2mm),
      ..row([Total HT], quote.totals.net, strong: true),
      ..for r in quote.totals.vat { row([TVA #r.rate sur #r.base], r.vat) },
      ..if quote.totals.vat.len() > 0 { row([Total TTC], quote.totals.gross, strong: true) },
    )
    if quote.vat_exemption != "" {
      v(1.5mm)
      text(7.5pt, quote.vat_exemption)
    }
    v(1.5mm)
    align(right, block(
      width: 60.8mm,
      height: 30.3mm,
      stroke: 0.8pt + rgb("#e5e7eb"),
      radius: 1mm,
      align(left, {
        place(dx: 2.8mm, dy: 2.8mm)[*Bon pour accord*]
        place(dx: 2.8mm, dy: 8.8mm, text(7pt)[Signé le :])
        place(dx: 12.6mm, dy: 7.4mm, date-field())
        place(dx: 36.8mm, dy: 8.8mm, text(7pt)[À :])
        place(dx: 40mm, dy: 7.4mm, city-field())
        place(dx: 2mm, dy: 13.4mm, signature-field())
      }),
    ))
  },
))

#if quote.bank != none {
  set text(7pt)
  block(breakable: false)[
    #quote.bank.holder \
    #if quote.bank.rib != "" [RIB : #quote.bank.rib \ ]
    IBAN : #quote.bank.iban \
    #if quote.bank.bic != "" [BIC : #quote.bank.bic]
  ]
}

// Pictures of the lines, each one once
#if pictures.len() > 0 {
  v(4mm)
  let caption(p) = text(6.5pt, slate)[*#p.name* \ #p.lines]
  let figures = pictures.filter(p => p.file != "").map(p => block(breakable: false, {
    box(width: 100%, height: 30mm, stroke: 0.7pt + rule, radius: 1mm, inset: 1mm, align(center + horizon, image(p.file, width: 100%, height: 100%, fit: "contain")))
    v(-1mm)
    caption(p)
  }))
  let columns = 4
  let row(items) = grid(columns: (1fr,) * columns, gutter: 4mm, ..items)
  block(breakable: false, { // the heading stays with the first row
    label[Visuels]
    v(1mm)
    row(figures.slice(0, calc.min(columns, figures.len())))
  })
  for i in range(columns, figures.len(), step: columns) {
    v(2mm)
    row(figures.slice(i, calc.min(i + columns, figures.len())))
  }
  for p in pictures.filter(p => p.file == "") { block(above: 2mm, text(6.5pt, slate)[*#p.name* (#p.lines), non imprimé]) }
}

// General terms of sale
#pagebreak()
#set text(7pt)
#set list(marker: text(8pt)[•], indent: 0.5mm, body-indent: 2mm)
#v(4mm)

*Conditions Générales de Vente*

*1. Devis et Commandes :*
- Les devis fournis sont estimatifs et sujets à confirmation lors de la passation de la commande.
- Toute commande est considérée comme ferme et définitive à réception de la confirmation écrite du client.

*2. Livraison :*
- Les délais de livraison sont donnés à titre indicatif. Tout retard éventuel ne peut justifier l'annulation de la commande ni donner lieu à des dommages et intérêts.
- Les risques sont transférés au client lors de la remise des produits au transporteur.

*3. Paiement :*
- Les factures sont payables à la date d'échéance convenue. Tout retard de paiement entraînera des pénalités de retard conformément à la législation en vigueur.

*4. Modifications et Annulations :*
- Toute modification ou annulation de commande doit faire l'objet d'une notification écrite et être acceptée par l'autre partie.
