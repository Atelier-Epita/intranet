# Signed quotes, invoices and member documents (2026-12-23)

Answered design questions that extend [electronic signature](./2026-12-18-electronic-signature.md) to finance and to
the documents members sign (charter, rules).

| Question | Decision |
|---|---|
| Quote status | `signed` replaces `accepted`: `draft → sent → signed`. Only the signature of the customer in Documenso signs a quote, and only signed quotes are converted. Existing accepted quotes are migrated to `signed` at startup (finance, and the copy kept by sales). |
| Invoices | The Atelier (the user who makes the request) and the customer sign the same copy. It is stored beside the legal Factur-X original, which never changes. |
| Preview | `POST /v1/finance/quotes/preview` and `/invoices/preview` render the form as a watermarked PDF and store nothing. |
| Member documents | Owned by `members`. Staff upload a PDF per version; the intranet adds a signature page with the name of the member, the version and the date. |
| Changes | Versions never change. At publication, staff decide whether everyone signs again; a typo fix keeps the signatures. The first version always needs one. |
| Blocking or not | Chosen per document. A blocking document is signed before using the web app, also at the end of onboarding; otherwise the dashboard shows a reminder. |

Implementation notes:

- The gate of blocking documents is in the web app only, like the onboarding form: the API does not refuse calls. When
  signing is down, the member can go on and is asked again at the next visit.
- No e-mail is sent to customers: staff hand over the link or its QR code.
- Signed copies belong to `atl:members:*:member/<id>/signature/<id>`, so they are deleted when the member is erased.
- A pending request is reused for the same version and withdrawn when a newer version is signed instead.
