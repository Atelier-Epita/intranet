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

// Lines
#set table.cell(breakable: false)
#let head(body) = text(yellow, weight: "bold", body)
#table(
  columns: (9mm, 1fr, auto, auto, auto, auto),
  align: (center, left, right, right, right, right),
  inset: (x: 1.6mm, y: 2.4mm),
  stroke: (_, y) => (bottom: 0.7pt + if y == 0 { yellow } else { rule }),
  table.header(
    head[\#], head[Désignation et description], head[Unité], head[Quantité], head[Prix unitaire], head[Montant HT],
  ),
  ..for (i, l) in quote.lines.enumerate() {
    let details = (l.details, l.discount, l.vat_rate).filter(s => s != "")
    (
      text(9.5pt, rgb("#8892a6"), weight: "bold", str(i + 1)),
      {
        text(9.5pt, weight: "bold", l.title)
        if details.len() > 0 {
          linebreak()
          text(6pt, slate, style: "italic", details.join("\n"))
        }
      },
      text(9.5pt, l.unit), text(9.5pt, l.quantity), text(9.5pt, l.unit_price), text(9.5pt, l.total),
    )
  },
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
