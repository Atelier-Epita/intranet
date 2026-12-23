# Quote templates (2026-12-23)

| Question | Decision |
|---|---|
| Who changes the look of a quote? | Staff with `finance.template.manage`, by uploading a template. No editor in the intranet |
| Format | Typst: one static binary, deterministic, and it reports where the signature fields land. HTML needs a browser and a way to find those fields |
| Versions | Never modified. The last published or restored one is current; a sent quote keeps its own |
| Storage | MongoDB of `finance`: printing a quote must not need a permission on the template files |
| Bad templates | Refused on upload, after printing three sample quotes |
| Watermark of drafts | Added by the intranet, not by the template |
| Invoices | Not covered: they must stay valid Factur-X files with their legal mentions |
