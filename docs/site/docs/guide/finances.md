---
title: Finances
sidebar_label: Finances
description: Trésorerie - clients, devis, factures et avoirs, paiements et rapprochement bancaire, achats, notes de frais, budgets et export comptable.
---

# Finances

Le module Finances remplace l'ancien outil de facturation. Il est disponible par l'API (les écrans arrivent
ensuite) : les noms d'opérations de l'[API Finance](/dev/api/finance) sont indiqués entre parenthèses pour les
scripts. L'association est **assujettie à la TVA** ; vos clients peuvent l'être ou non.

La plupart des actions financières sont **sensibles** : émettre une facture, enregistrer un paiement, approuver
un achat ou une note de frais, gérer les budgets, exporter la comptabilité demandent une
[validation récente par second facteur](./roles/mode-admin.md#validation-par-second-facteur) (clé d'accès ou
application TOTP).

## Tableau de bord

L'accueil des finances (*getFinanceSummary*) résume en un coup d'œil, selon vos droits : le reste à encaisser et
le nombre de factures impayées et en retard, les demandes d'achat et notes de frais qui attendent votre décision
(hors vos propres notes) et les budgets de l'exercice les plus consommés.

## Qui voit quoi

- Les **trésoriers** (permissions globales du site) voient et gèrent tout : clients, factures, paiements, comptes,
  budgets, journal comptable.
- Les **membres d'un projet** ne voient que les devis, factures et demandes d'achat de leur projet (permissions
  de projet du rôle Responsable ou Participant), ainsi que les paiements qui ne règlent que des documents de
  leur projet (`finance.payment.read`, rôle Responsable). Ils peuvent préparer des brouillons et demander des achats, mais
  l'émission et l'approbation restent réservées aux trésoriers.
- Chacun voit ses propres demandes d'achat et notes de frais.

Un document que vous ne pouvez pas lire est indiqué comme introuvable.

## Clients et fournisseurs

Un client ou fournisseur est une **entreprise**, un **particulier** ou une **administration** (EPITA est une
entreprise). Renseignez la raison sociale ou le nom, le SIRET (le SIREN en est déduit), le numéro de TVA,
l'adresse de facturation, jusqu'à cinq e-mails et un délai de paiement propre (*createCustomer*,
*createSupplier*). Un client peut être lié au compte d'un membre.

Les coordonnées des **particuliers** sont chiffrées ; la recherche fonctionne quand même par nom (début des mots,
sans accents). Chaque tiers reçoit un code de compte auxiliaire (`C…` pour les clients, `F…` pour les
fournisseurs) utilisé dans la comptabilité.

## Devis

1. Créez le devis (*createQuote*) : site, client, projet éventuel, lignes et date de validité. Il reçoit un numéro
   `D-PARIS-2026-0001` et reste un **brouillon** modifiable.
2. Passez-le à **Envoyé** (*changeQuoteStatus*), puis **Accepté**, **Refusé** ou **Expiré** (automatique après
   la date de validité). Un devis envoyé, refusé ou expiré peut revenir en brouillon pour être retravaillé.
3. Un devis accepté se **convertit** en facture brouillon en un clic (*convertQuote*).

Le PDF du devis (*getQuotePDF*) porte la mention « BROUILLON » tant qu'il n'est pas envoyé.

### Lignes et totaux

Chaque ligne indique une désignation, une quantité (en millièmes : `2500` = 2,5), une unité, un prix unitaire
**HT** en centimes, un taux de TVA (20 %, 10 %, 5,5 %, 2,1 % ou 0 %) et une remise éventuelle. Les totaux sont
toujours calculés par l'intranet : le montant HT de chaque ligne est arrondi au centime, puis la TVA est calculée
**une fois par taux** sur la somme des lignes de ce taux. La TVA affichée sur chaque ligne est indicative et peut
différer d'un centime du récapitulatif. Une ligne à 0 % demande un **motif d'exonération** sur la facture.

Les devis et factures créés depuis une commande de la section **Ventes** peuvent contenir des lignes de
**déduction** (remise commerciale, acompte déjà facturé), signalées par un badge : leur montant est retiré du total,
sans jamais rendre négatif le total d'un taux de TVA. Ces documents rappellent la commande dont ils proviennent.

## Factures et avoirs

| Statut | Signification |
|---|---|
| Brouillon | modifiable, supprimable, aucun numéro |
| Émise | numérotée, définitive, en attente de paiement |
| Partiellement payée | une partie est réglée (paiements ou avoirs) |
| Payée | entièrement soldée |

**Émettre** une facture (*issueInvoice*, permission sensible `finance.invoice.issue`) :

- attribue le numéro suivant de la séquence **continue et sans trou** du site et de l'année, par exemple
  `F-PARIS-2026-0042` (les avoirs ont leur propre séquence `A-PARIS-2026-0003`) ;
- fige l'identité du vendeur (raison sociale, SIRET et adresse des [paramètres de l'association](./organisation.md),
  numéro de TVA et IBAN des paramètres financiers) et celle du client ;
- calcule l'échéance (délai de la facture, sinon du client, sinon des paramètres) et ajoute les **mentions
  obligatoires** : conditions de paiement et absence d'escompte, taux des pénalités de retard, indemnité
  forfaitaire de 40 € pour les clients professionnels, nature de l'opération (biens, services, mixte) ;
- génère le PDF **Factur-X** (PDF avec les données de facture électronique intégrées) et l'archive ;
- passe l'écriture de vente dans le journal comptable.

Si l'identité de l'association est incomplète (raison sociale, SIRET, adresse ou numéro de TVA manquant),
l'émission est refusée avec le message correspondant.

Une facture émise **ne peut plus être modifiée ni supprimée** (conservation 10 ans). Pour corriger, créez un
**avoir** (*createCreditNote*) : sans lignes il annule toute la facture, sinon il porte sur les lignes indiquées.
Le total des avoirs ne peut pas dépasser la facture. Une fois émis, l'avoir réduit le reste à payer de la facture.

**Retrouver une facture** : la liste se filtre par statut (plusieurs à la fois), par échéance et sur les seules
factures **en retard** (émises ou partiellement payées dont l'échéance est passée, heure de Paris). La recherche
porte sur le numéro, l'objet et le nom du client ; elle fonctionne aussi pour les devis et, pour les achats, sur
le titre, la référence de facture fournisseur et le nom du fournisseur.

Le PDF d'une facture émise (*getInvoicePDF*) est identique au fichier archivé ; celui d'un brouillon est un
aperçu marqué « BROUILLON ». Les données Factur-X seules sont disponibles en XML (*getInvoiceFacturX*). Les
factures générées sont validées hors ligne (PDF/A-3B et Factur-X EN 16931, avec les règles françaises) sur des
exemples représentatifs ; la transmission à une plateforme de facturation électronique est prévue plus tard.

## Paiements et rapprochement bancaire

Enregistrer un paiement demande `finance.payment.record` ; consulter et rapprocher les transactions bancaires
demande `finance.payment.confirm` (permissions sensibles du rôle Trésorier).

- **Saisie manuelle** (*recordPayment*) : date, moyen (virement, chèque, espèces, carte, SumUp…), montant et
  répartition sur une ou plusieurs factures. Un paiement entrant ne peut pas dépasser le reste à payer.
- **Versements SumUp** : un seul paiement couvre plusieurs factures ; indiquez le montant net reçu et la
  commission dans **frais** (la répartition totalise montant + frais).
- **Transactions bancaires** : les opérations importées des comptes de l'association apparaissent dans
  *listBankTransactions* avec des **suggestions** (même montant qu'une facture, numéro de facture cité dans le
  libellé, échéance d'un paiement en plusieurs fois, nom du client, client déjà payé par le même émetteur ; pour
  les débits, un achat facturé ou une note de frais approuvée du même montant). Une facture peut être réglée en
  plusieurs paiements (plusieurs payeurs, échéances) : chacun est rapproché pour sa part. Un rapprochement suggéré
  est **provisoire** : rien n'est écrit en comptabilité tant qu'une personne autorisée ne l'a pas confirmé
  (*confirmBankTransaction*, avec la meilleure suggestion ou une répartition) ou ignoré (virement interne,
  frais… *ignoreBankTransaction*).
- **Catégories** : chaque transaction reçoit une catégorie probable, comptée comme effective tant que personne ne
  l'a revue (badge *Provisoire*). Les catégories d'association (achats, ventes, personnel, frais professionnels,
  charges courantes, impôts et cotisations, trésorerie) sont classées par groupe pour faciliter la correction.
  Dans l'onglet de rapprochement, le filtre **À revoir** liste ce qu'il reste à vérifier ; *Catégoriser* corrige,
  *Valider la catégorie* confirme la proposition et *Nouvelle catégorie* en ajoute une (même permission
  `finance.payment.confirm`). La catégorie choisie pour un émetteur est proposée aux opérations suivantes.
- **Factures payées à confirmer** : une facture dont le règlement n'est encore rapproché que de façon provisoire
  s'affiche en orange, *Payée (à confirmer)* ou *Partiellement payée (à confirmer)*, et n'est plus signalée en
  retard. Elle devient réellement payée quand le rapprochement est confirmé ; s'il est ignoré ou corrigé, la
  facture retrouve son état.
- **Historique** : sur la page Banque, *Récupérer l'historique* importe les opérations d'une connexion depuis une
  date (la banque limite parfois la profondeur). Dans le rapprochement bancaire, *Reclasser l'historique* recalcule
  les catégories et suggestions des opérations déjà importées qui n'ont pas été validées.

Un paiement règle aussi les remboursements de notes de frais et les factures fournisseurs des achats. Il n'est
pas modifiable une fois enregistré.

## Demandes d'achat

1. **Demande** (*requestPurchase*, permission `finance.purchase.request`, donnée au rôle Participant d'un projet) :
   titre, justification, fournisseur, budget ou projet, lignes. Une ligne peut désigner un **consommable de
   l'inventaire**.
2. **Approbation** ou **refus** par une personne autorisée (*approvePurchase*, *refusePurchase*, permission
   sensible `finance.purchase.approve`), avec un commentaire.
3. **Commandée** puis **reçue** (*orderPurchase*, *receivePurchase*) : la réception peut être partielle (quantité
   reçue par ligne) ; l'achat est alors **partiellement reçu** jusqu'à la livraison du reste. À chaque réception, le
   stock des consommables liés augmente des seules quantités livrées dans l'inventaire et leur coût unitaire est mis
   à jour (moyenne pondérée). La facture fournisseur s'enregistre une fois tout reçu.
4. **Facture fournisseur** (*attachPurchaseInvoice*) : référence, date et fichier ; l'écriture d'achat est passée.
5. **Payée** une fois le paiement enregistré.

Une demande peut être modifiée tant qu'elle n'est pas approuvée et annulée tant qu'elle n'est pas reçue.

## Notes de frais

1. Créez la note (*createExpense*) : titre, date de la dépense, catégorie (fournitures, matériel, transport,
   repas, hébergement, autre), montant TTC et TVA, projet ou budget éventuel. Ajoutez les **justificatifs** (photo
   ou PDF, facultatifs) avec la note comme propriétaire du fichier.
2. **Soumettez** la note (*submitExpense*). Tant qu'elle n'est pas traitée, vous pouvez la modifier (elle repasse
   en brouillon).
3. Un trésorier l'**approuve** ou la **refuse** (*approveExpense*, *refuseExpense*) ; personne ne peut approuver
   sa propre note.
4. Le remboursement est un paiement sortant ; la note passe alors à **Remboursée**.

## Budgets

Un budget fixe une enveloppe par site, et éventuellement par projet, pour un exercice (*createBudget*,
permission sensible `finance.budget.manage`). Sa consommation est calculée en temps réel, hors TVA : achats
approuvés et notes de frais approuvées rattachés au budget (ou au projet), montant déjà payé, chiffre d'affaires
des factures du projet et reste disponible. Les membres d'un projet voient les budgets de leur projet.

## Comptabilité et export FEC

Chaque opération passe une écriture équilibrée dans le journal (plan comptable associatif simplifié, comptes
modifiables dans les paramètres) : ventes (`VE`), achats (`AC`), banque (`BQ`) et opérations diverses (`OD`,
notes de frais). Les écritures sont numérotées sans trou par site et par exercice et ne sont jamais modifiées.

| Opération | Écriture |
|---|---|
| Facture émise | 411 clients au débit (TTC), 706 au crédit (HT), 44571 TVA collectée |
| Avoir | inverse de la facture |
| Facture fournisseur | 60x au débit (HT), 44566 TVA déductible, 401 fournisseurs au crédit |
| Note de frais approuvée | charge de la catégorie (HT), 44566, 467 membre au crédit |
| Paiement | 512 banque, 627 frais bancaires, contrepartie 411, 401 ou 467 |

Le **journal** (*listJournalEntries*) et le **fichier des écritures comptables** (*exportFEC*, permission
sensible `finance.export.run`) sont disponibles par site et par exercice. Le FEC respecte le format légal
(18 colonnes, séparateur tabulation, fichier `SIRENFECAAAAMMJJ.txt`) ; chaque export est journalisé.

## Paramètres financiers

Les paramètres (*getFinanceSettings*, *putFinanceSettings* ; modification avec la permission
`settings.organization.update`, lecture aussi pour les personnes qui lisent les factures d'un site entier) regroupent
le numéro de TVA intracommunautaire, le taux des pénalités de retard, le délai de paiement par défaut, l'IBAN et
le BIC imprimés sur les factures, l'option de TVA sur les débits, le premier mois de l'exercice comptable et la
correspondance des comptes et journaux. La raison sociale, le SIRET et l'adresse viennent des
[paramètres de l'association](./organisation.md).
