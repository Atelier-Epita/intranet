---
title: Inventaire
sidebar_label: Inventaire
description: Objets, emplacements, stock, maintenance, incidents et étiquettes QR.
---

# Inventaire

L'inventaire contient des **outils**, des **consommables** et des **machines**. Statuts : Disponible, Emprunté, En
maintenance, Hors service, Perdu. **Plus de filtres** ajoute catégorie, projet, emplacement et stock bas.

## Ajouter ou modifier un objet

- **Nouvel objet** : type, nom, site, puis emplacement, catégorie, achat, photos, formations conseillées…
- Sur la fiche : **Modifier**, **Changer le statut**, **Déplacer**, **Supprimer**, **Emprunter cet objet**.
- **Importer (CSV)** et **Exporter (CSV)** : voir les [formats](./import-csv.md#inventaire).

## Stock

Consommables, onglet **Stock** → **Nouveau mouvement** : **Entrée**, **Sortie** (avec le projet à imputer) ou
**Ajustement**. **Disponible** = stock moins **Réservé** par les [commandes](./ventes.md#stock-réservé).
Le détail des réservations n'apparaît qu'avec le droit de modifier ou de réserver le stock ; le prix d'achat, le
fournisseur et le coût unitaire, qu'avec `inventory.item.read_cost` ou
`inventory.item.update`.

## Maintenance et incidents

- **Maintenance** → **Nouveau plan de maintenance**, tous les N jours ou N utilisations ; puis **Marquer comme faite**.
- **Incidents** → **Signaler un incident**, avec photos. Avec `inventory.issue.handle` : **Prendre en charge**, **Marquer
  comme résolu**, **Rouvrir**.

## Emplacements

**Emplacements** affiche l'arbre d'un site : salle, meuble, étagère, bac, ou vos propres **Types de nœuds**. Seul un
emplacement vide peut être supprimé. Menu **⋮** → **Contenu et étiquette** : les objets à ranger à cet endroit, même
ceux qui sont sortis, et l'étiquette QR à coller dessus. **Alertes de stock bas sur ce site** est désactivé par défaut.

## Étiquettes

Onglet **Étiquette** : choisissez le format, puis **Imprimer l'étiquette** ou **Télécharger le SVG** (à imprimer à
100 %). Scanner le QR code ouvre la fiche. Les emplacements ont aussi leur étiquette
(code `L-…`) : la scanner affiche ce qui doit y être rangé.

| Format | Taille |
|---|---|
| Mini | 20 × 20 mm |
| Petit outil | 40 × 20 mm |
| Outil moyen | 62 × 29 mm |
| Grand outil / machine | 90 × 50 mm |
