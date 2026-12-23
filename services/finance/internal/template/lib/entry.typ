// Entry point of every render: the watermark of the drafts does not depend on the template.
#import "atelier.typ": quote
#set page(
  foreground: if quote.draft {
    rotate(-35deg, text(size: 72pt, weight: "bold", fill: rgb(120, 120, 120, 60))[BROUILLON])
  },
)
#include "main.typ"
