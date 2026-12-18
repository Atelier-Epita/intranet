# Electronic signature (2026-12-18)

Answered design questions for electronic signature of borrowing sheets and member applications.

| Question | Decision |
|---|---|
| Provider | Documenso (AGPL, self-hosted, image unmodified). DocuSeal was rejected: creating documents from our own PDF and embedding the signing form are Pro-only on premises. |
| Documents | Borrowing sheets and member applications (first two kinds). The owner service generates the PDF (versioned in git, no template to maintain in Documenso). |
| Borrowing signature | Documenso only: the on-screen signature pad is removed. A sheet cannot be signed while Documenso is down. |
| Member application | Staff-initiated at onboarding; the applicant signs on the staff device or on their own phone (QR code). |
| Signing UX | Embedded signing (Documenso `/embed/sign/<token>` iframe, same protocol as `@documenso/embed-react`, no npm dependency) on the staff device; a QR code opens the same signing page on the signer's phone. No account, no e-mail (distribution method `NONE`). |
| Archive | Signed PDF and signing certificate copied to S3 through `files`, attached to the owner resource. The document is then deleted from Documenso (data minimisation); S3 is the system of record. |
| Integration | A dedicated `signatures` service is the only Documenso client. Owner services call its internal API and react to `signatures.envelope.v1` events. |
| Trust | Webhooks carry no trusted state: a webhook (shared secret, constant-time check) only triggers a read of the Documenso API. A reconciliation job catches missed webhooks. |

Implementation notes:

- Embedded signing is free self-hosted: Documenso only enforces the `embedSigning` claim when billing is
  enabled. Only embedded authoring needs an enterprise licence (not used).
- The Documenso API token and webhook can only be created in its UI: one-time manual bootstrap (chart README).
- Documenso runs on the Postgres cluster of Permify (own database and user), queues its jobs with BullMQ
  on Valkey (so it scales to several replicas), sends e-mails through SMTP and logs staff in through
  Keycloak SSO (client `documenso`, accounts created on first login, e-mail/password disabled). Signers
  never need an account.
