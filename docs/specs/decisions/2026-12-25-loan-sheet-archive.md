# Archive of signed loan sheets (2026-12-25)

- **Kept 5 years after the last return**, even when the borrower is erased: the sheet belongs to the association and
  proves the loan. 5 years is the ordinary limitation period of French law (Code civil, art. 2224).
- The signed PDF still names the borrower, so it is deleted at the end of that delay, for every borrower. The privacy
  page and the notice given to outside borrowers say so.
- Once the borrower is erased, the copies are only opened with `borrowing.identity.read`.
- A sheet cancelled before the checkout proves no loan: its signed copies go with the borrower.
- `BORROWING_SIGNED_RETENTION_YEARS` changes the delay.
