---
title: Finances
sidebar_label: Finances
description: Clients, devis, factures, paiements, achats, notes de frais, budgets, comptabilité et connexions bancaires.
---

# Finances

Les trésoriers gèrent tout. Les membres d'un projet voient les documents de leur projet selon leur rôle. Chacun voit ses
propres demandes d'achat et notes de frais.

Quatre actions demandent un [second facteur](./roles/index.md#second-facteur) : gérer les **connexions bancaires**, modifier
les **paramètres**, changer le **modèle des devis** et **clôturer un exercice**.

## Clients et fournisseurs

Un tiers est une entreprise, un particulier ou une administration. Les coordonnées des particuliers sont chiffrées. Un
client peut avoir son propre délai de paiement.

## Devis

1. Créez le devis : site, client, projet éventuel, lignes, date de validité. Il reste un **brouillon** modifiable.
2. **Marquer comme envoyé**. Il expire seul après sa date de validité ; vous pouvez aussi le marquer comme refusé.
3. **Faire signer** : le client signe en ligne, sur votre appareil, avec le QR code ou avec le lien que vous lui envoyez.
   L'intranet ne lui envoie aucun e-mail. Le client indique la ville et signe. Le devis passe à **Signé** tout seul et garde le PDF signé et son certificat.
4. Une fois signé, **Convertir en facture** crée un brouillon de facture.

Une ligne est un texte libre ou un article du catalogue : tapez son nom et choisissez-le dans **Articles du catalogue** pour
reprendre son prix et pouvoir lui ajouter ses options. Enregistrez le brouillon avant de joindre un fichier à une ligne.

Dans le formulaire d'un devis ou d'une facture, **Aperçu** montre le PDF sans rien enregistrer.

### Mise en page du PDF

Un devis ou une facture garde toujours toutes ses lignes, options et personnalisations. Dans le brouillon, **Présentation du
PDF** choisit ce qui est imprimé :

| Réglage | Effet |
|---|---|
| **Options** : **Sous chaque article** | chaque option sous son article, avec son prix |
| **Options** : **Résumées à la fin** | les articles, puis une ligne par option identique, avec la quantité totale |
| **Personnalisations** | textes et noms des fichiers sous les lignes, ou rien |
| **Images** | une section « Visuels » à la fin, ou rien |

**Télécharger le PDF** d'un brouillon propose les mêmes choix, pour ce téléchargement seulement. Ils sont figés une fois le
document envoyé ou émis.

Les totaux ne changent jamais. Une image utilisée par plusieurs lignes est imprimée une seule fois, en petit, avec les numéros
de ces lignes ; au-delà de 24 images, les suivantes sont seulement nommées. Les autres fichiers ne sont jamais joints au PDF.

### Modèle des devis

**Finances → Paramètres → Modèle des devis** (`finance.template.manage`) liste les versions du modèle imprimé.

1. **Télécharger** la version utilisée : l'archive contient le modèle, le logo, les polices et un devis d'exemple.
2. Modifiez `main.typ` ou le logo. Les textes, couleurs et conditions générales sont dans `main.typ`.
3. **Publier une version** : déposez l'archive `.zip`, vérifiez avec **Aperçu**, puis publiez. Un modèle avec une erreur
   ou sans les zones de signature est refusé, et l'erreur est affichée.

Un modèle personnalisé avant l'arrivée des options reste valable, mais n'imprime ni leur retrait ni les images : les champs à
ajouter sont dans la [documentation technique](../dev/services/finance.md#quote-templates).

Les nouveaux devis utilisent la dernière version. Un devis envoyé garde la sienne. **Revenir à cette version** remet une
ancienne version en service. Publier et revenir à une version demandent un
[second facteur](./roles/index.md#second-facteur) : le modèle peut afficher d'autres coordonnées bancaires.

Les prix sont HT. Les totaux et la TVA sont calculés par l'intranet. Une ligne à 0 % de TVA demande un motif d'exonération.

## Factures et avoirs

| Statut | Signification |
|---|---|
| Brouillon | modifiable et supprimable, sans numéro |
| Émise | numérotée et définitive |
| Partiellement payée, Payée | selon les paiements et avoirs |
| … (à confirmer) | réglée par un rapprochement bancaire encore provisoire |

**Émettre la facture** (`finance.invoice.issue`) attribue le numéro (`F-PARIS-2026-0042`), calcule l'échéance, archive le PDF
Factur-X et passe l'écriture comptable. La fenêtre d'émission liste ce qui manque : les erreurs bloquent, les avertissements
(IBAN, adresse du client…) laissent émettre. Une fois la plateforme connectée, un SIREN client manquant bloque aussi. Corrigez avant : la facture est figée ensuite.

Une facture émise ne se modifie plus et ne se supprime plus. Pour la corriger : **Créer un avoir**, total ou partiel, puis
émettez-le.

Une facture ne se signe pas : seul le devis est signé par le client.

### Facturation électronique

Une facture émise part toute seule vers la plateforme agréée. Le type du client décide de la suite :

| Client | Ce qui se passe |
|---|---|
| Entreprise ou association française, avec SIREN | la facture est remise au client par la plateforme (e-invoicing) |
| Particulier | les données vont à l'administration (e-reporting) ; remettez vous-même le PDF au client |
| Entreprise étrangère | idem : e-reporting, et vous envoyez le PDF |
| Organisme public | à déposer vous-même sur Chorus Pro |

La rubrique **Facturation électronique** de la facture montre son état et les réponses du client. **Rejetée** : lisez le motif,
puis **Transmettre** à nouveau, ou faites un avoir et une nouvelle facture si le contenu est faux.

### Factures reçues

**Finances → Factures reçues** (`finance.received_invoice.read`) rassemble les factures des fournisseurs arrivées par la
plateforme. Avec `finance.received_invoice.process` :

| Action | Effet |
|---|---|
| **Approuver** | le fournisseur est prévenu que la facture est acceptée |
| **Signaler un litige** | le fournisseur reçoit le motif ; la facture reste à traiter |
| **Refuser** | définitif : le fournisseur doit faire un avoir ou une nouvelle facture |
| **Rattacher à un achat** | devient la facture fournisseur d'un achat reçu du même fournisseur (demande aussi `finance.purchase.approve`) |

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
2. **Décision** : **Approuver** ou **Refuser** (`finance.purchase.approve`), jamais sa propre demande.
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
- **Clôturer l'exercice** (`finance.journal.close`, second facteur) : possible une fois l'exercice terminé, et définitif. Plus
  aucune écriture n'y est acceptée : datez les corrections de l'exercice en cours.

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

TVA intracommunautaire, adresse de facturation électronique, pénalités, délai de paiement, IBAN, exercice et comptes. Le nom, le SIRET et l'adresse viennent de
[l'organisation](./administration.md#organisation-et-sites). La carte **Plateforme agréée** indique si la connexion fonctionne.
