# English identifiers

Everything that is not text displayed to users is in English: URLs, route paths, query and path
parameters, JSON field names, enum values, event types, error codes, seeded identifiers. French text is
only shown through i18n (web) or stored as display labels (seeded data such as role names, status labels).

Old French values are not migrated: reset local data after upgrading (`docker compose down -v`).

## API enum values

| Service | Field | French → English |
|---|---|---|
| borrowing | sheet status | brouillon → draft, en_attente_signature → awaiting_signature, en_attente_validation → pending_approval, en_cours → checked_out, partiellement_rendu → partially_returned, rendu → returned, annule → cancelled |
| borrowing | person status | actif → active, archive → archived, efface → erased |
| borrowing / vision | document type | cni → fr_id_card, autre → other (epita_card unchanged) |
| inventory | item status | disponible → available, emprunte → borrowed, en_maintenance → in_maintenance, hors_service → out_of_service, perdu → lost |
| inventory | issue status | ouvert → open, en_cours → in_progress, resolu → resolved |
| inventory | unit | feuille → sheet (piece, m, g, kg, ml, l unchanged) |
| inventory | maintenance period | jours → days, utilisations → uses |
| inventory | default location node types | salle → room, meuble → furniture, etagere → shelf, bac → bin (French kept as labels) |
| members | pole | velo → bike, mecanique → mechanics, impression_3d → printing_3d (tech, textile, communication unchanged) |
| members | seeded status slugs | actif → active, honoraire → honorary, bureau → board, inactif → inactive, alumni unchanged (French kept as labels) |
| projects | project status | brouillon → draft, devis → quoted, en_cours → in_progress, livre → delivered, facture → invoiced, clos → closed, annule → cancelled |
| projects | need kind | materiau → material, outil → tool, consommable → consumable, produit → product |
| projects | need status | a_prevoir → planned, demande → requested, commande → ordered, disponible → available |
| finance | party kind | entreprise → company, particulier → individual, administration → public_body |
| finance | quote status | brouillon → draft, envoye → sent, accepte → accepted, refuse → rejected, expire → expired |
| finance | invoice status | brouillon → draft, emise → issued, partiellement_payee → partially_paid, payee → paid, annulee → cancelled |
| finance | invoice kind | facture → invoice, avoir → credit_note |
| finance | purchase status | demande → requested, approuvee → approved, refusee → rejected, commandee → ordered, partiellement_recue → partially_received, recue → received, facturee → invoiced, payee → paid, annulee → cancelled |
| finance | invoice `operation_category` (nature) | biens → goods, services unchanged, mixte → mixed |
| finance | expense status | brouillon → draft, soumise → submitted, approuvee → approved, refusee → rejected, remboursee → reimbursed |
| finance | expense category | repas → meals, transport → travel, hebergement → accommodation, fournitures → supplies, materiel → equipment, autre → other |
| finance | payment method | virement → transfer, carte → card, cheque unchanged, especes → cash, prelevement → direct_debit, sumup unchanged, autre → other |
| finance | bank transaction match | nouveau → new, suggere → suggested, rapproche → matched, ignore → ignored |
| finance | bank suggestion `reason` | montant → amount, numero → number (montant+numero → amount+number) |
| projects | JSON field `roles.*` | responsable_role_id → manager_role_id |
| members / finance | download file names | mes-donnees.json → my-data.json, brouillon-<id>.pdf → draft-<id>.pdf |
| vision / borrowing | identity warning codes | mrz_not_french_cni → mrz_not_fr_id_card, cni_pre_2021_not_supported → fr_id_card_pre_2021_not_supported |

Document numbers (`F-PAR-2026-0001`, `A-…`) are legal document content and stay as they are.
Any other French identifier found in code follows the same rule (English snake_case slug, French label via i18n).

## Web routes and parameters

| Old | New |
|---|---|
| /connexion | /login |
| /evenements | /events |
| /mentions-legales | /legal-notice |
| /confidentialite | /privacy |
| /app/membres (nouveau) | /app/members (new) |
| /connexion?error=login_failed (gateway redirect) | /login?error=login_failed |
| /app/profil (#agenda) | /app/profile (#calendar) |
| /app/administration (affectations, cles-api, formations, journal, organisation, roles, statuts) | /app/admin (assignments, api-keys, trainings, audit-log, organization, roles, statuses) |
| /app/inventaire (nouveau, $id/modifier, lieux) | /app/inventory (new, $id/edit, locations) |
| /app/emprunts (nouveau, personnes) | /app/borrowing (new, people) |
| /app/evenements (nouveau, $id/modifier) | /app/events (new, $id/edit) |
| /app/projets (nouveau, $id/modifier) | /app/projects (new, $id/edit) |
| /app/finances (clients, fournisseurs, devis, factures, nouvelle, paiements, achats, notes-de-frais, budgets, comptabilite, banque, retour, parametres) | /app/finance (customers, suppliers, quotes, invoices, new, payments, purchases, expenses, budgets, accounting, bank, callback, settings) |
| /app/machines | /app/devices |
| query `ajout` | `add` |

`/q/$code` (QR labels) and `/finance/bank/callback` (bank redirect) are unchanged.
