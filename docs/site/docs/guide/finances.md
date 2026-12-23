---
title: Finances
sidebar_label: Finances
description: Clients, devis, factures, paiements, achats, notes de frais, budgets, comptabilité et connexions bancaires.
---

# Finances

Les trésoriers gèrent tout. Les membres d'un projet voient les documents de leur projet selon leur rôle. Chacun voit ses
propres demandes d'achat et notes de frais.

Seules deux actions demandent un [second facteur](./roles/index.md#second-facteur) : gérer les **connexions bancaires** et
modifier les **paramètres**.

## Clients et fournisseurs

Un tiers est une entreprise, un particulier ou une administration. Les coordonnées des particuliers sont chiffrées. Un
client peut avoir son propre délai de paiement.

## Devis

1. Créez le devis : site, client, projet éventuel, lignes, date de validité. Il reste un **brouillon** modifiable.
2. **Marquer comme envoyé**. Il expire seul après sa date de validité ; vous pouvez aussi le marquer comme refusé.
3. **Faire signer** : le client signe en ligne, sur votre appareil, avec le QR code ou avec le lien que vous lui envoyez.
   L'intranet ne lui envoie aucun e-mail. Le client indique la ville et signe. Le devis passe à **Signé** tout seul et garde le PDF signé et son certificat.
4. Une fois signé, **Convertir en facture** crée un brouillon de facture.

Dans le formulaire d'un devis ou d'une facture, **Aperçu** montre le PDF sans rien enregistrer.

### Modèle des devis

**Finances → Paramètres → Modèle des devis** (`finance.template.manage`) liste les versions du modèle imprimé.

1. **Télécharger** la version utilisée : l'archive contient le modèle, le logo, les polices et un devis d'exemple.
2. Modifiez `main.typ` ou le logo. Les textes, couleurs et conditions générales sont dans `main.typ`.
3. **Publier une version** : déposez l'archive `.zip`, vérifiez avec **Aperçu**, puis publiez. Un modèle avec une erreur
   ou sans les zones de signature est refusé, et l'erreur est affichée.

Les nouveaux devis utilisent la dernière version. Un devis envoyé garde la sienne. **Revenir à cette version** remet une
ancienne version en service.

Les prix sont HT. Les totaux et la TVA sont calculés par l'intranet. Une ligne à 0 % de TVA demande un motif d'exonération.

## Factures et avoirs

| Statut | Signification |
|---|---|
| Brouillon | modifiable et supprimable, sans numéro |
| Émise | numérotée et définitive |
| Partiellement payée, Payée | selon les paiements et avoirs |
| … (à confirmer) | réglée par un rapprochement bancaire encore provisoire |

**Émettre la facture** (`finance.invoice.issue`) attribue le numéro (`F-PARIS-2026-0042`), calcule l'échéance, archive le PDF
Factur-X et passe l'écriture comptable. L'émission est refusée si les informations légales de l'association sont
incomplètes.

Une facture émise ne se modifie plus et ne se supprime plus. Pour la corriger : **Créer un avoir**, total ou partiel, puis
émettez-le.

**Faire signer** une facture émise : vous signez pour l'Atelier et le client signe la même copie. Cette copie signée
s'ajoute à la facture légale Factur-X, qui ne change pas.

## Paiements

- **Enregistrer un paiement** (`finance.payment.record`) : date, moyen, montant et répartition sur une ou plusieurs factures.
- **Versements SumUp** : un seul versement pour plusieurs factures ; indiquez le montant net et les frais.

Un paiement enregistré ne se modifie pas.

### Rapprochement bancaire

L'onglet **Rapprochement bancaire** (`finance.payment.confirm`) propose une facture, un achat ou une note de frais pour
chaque opération importée. Rien n'est comptabilisé sans confirmation.

1. Filtrez sur **À revoir**.
2. **Confirmer** le rapprochement ou **Confirmer la meilleure suggestion** ; **Ignorer** un virement interne.
3. **Valider la catégorie** proposée, ou **Catégoriser** pour la corriger.

**Reclasser l'historique** recalcule les suggestions et catégories des opérations non validées.

## Achats

1. **Demande d'achat** : titre, justification, fournisseur, budget ou projet, lignes. Une ligne peut désigner un consommable
   de l'inventaire.
2. **Décision** : **Approuver** ou **Refuser** (`finance.purchase.approve`).
3. **Marquer comme commandé**, puis **Enregistrer une réception**, partielle ou complète : le stock augmente d'autant.
4. **Enregistrer la facture fournisseur**, puis **Enregistrer le paiement**.

Une demande se modifie jusqu'à l'approbation et s'annule jusqu'à la réception.

## Notes de frais

1. **Nouvelle note de frais** : titre, date, catégorie, montant TTC, TVA et justificatifs.
2. **Soumettre aux trésoriers**. La modifier avant la décision la repasse en brouillon.
3. Un trésorier approuve ou refuse, jamais sa propre note, puis utilise **Enregistrer le remboursement**.

## Budgets et comptabilité

- **Budgets** (`finance.budget.manage`) : enveloppe par site, éventuellement par projet. La consommation HT est calculée en
  temps réel.
- **Comptabilité** (`finance.export.run`) : journal des écritures et **Exporter le FEC**, par site et par exercice.

## Banque

L'onglet **Banque** affiche les connexions, comptes et transactions, en lecture seule (`finance.account.read`). L'intranet
ne peut faire aucun virement. Gérer une connexion demande `finance.account.manage`, que le rôle Trésorier possède, mais
pas le Bureau.

### Connecter une banque

1. **Connecter une banque** : site, nom et **Fournisseur de données**.
2. **Wise** : collez un jeton d'API en lecture seule. **Enable Banking** (LCL…) : indiquez la banque et son pays, puis donnez
   votre accord sur le site de la banque.
3. Les transactions sont importées automatiquement plusieurs fois par jour.

| Action | Effet |
|---|---|
| **Reprendre le consentement** | termine une connexion restée en attente |
| **Synchroniser** | importe tout de suite les nouvelles opérations |
| **Récupérer l'historique** | importe depuis une date, dans la limite permise par la banque |
| **Renouveler le consentement** | prolonge l'accès ; un avertissement s'affiche 7 jours avant l'expiration |
| **Déconnecter** | détruit les identifiants ; comptes et transactions sont conservés |

## Paramètres

TVA intracommunautaire, pénalités, délai de paiement, IBAN, exercice et comptes. Le nom, le SIRET et l'adresse viennent de
[l'organisation](./administration.md#organisation-et-sites).
