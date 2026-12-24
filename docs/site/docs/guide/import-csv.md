---
title: Formats d'import CSV
description: Format des fichiers CSV acceptés par l'intranet, module par module.
---

# Formats d'import CSV

## Règles communes

- Encodage **UTF-8**, séparateur `,` ou `;`, ligne d'en-tête obligatoire, colonnes dans n'importe quel ordre.
- Plusieurs valeurs dans une cellule : séparées par `|`.
- Le fichier est vérifié en entier avant l'import : une seule erreur et rien n'est importé.
- `*` marque une colonne obligatoire.

## Membres

500 lignes et 1 Mio au maximum.

| Colonne | Format |
|---|---|
| `first_name*`, `last_name*` | 64 caractères au plus |
| `personal_email` | adresse e-mail |
| `phone` | chiffres, espaces et `+ . - ( )`, 6 à 24 caractères |
| `poles` | parmi `tech`, `bike`, `textile`, `mechanics`, `printing_3d`, `communication` |
| `site` | identifiant du site, comme `paris` |
| `status` | clé d'un statut (par défaut `active`) |

## Produits (ventes)

Une ligne crée un produit, ou met à jour celui qui a la même référence. Une cellule vide garde alors la valeur actuelle.

| Colonne | Format |
|---|---|
| `sku*` | lettres, chiffres, `.`, `_`, `-` ; 40 caractères au plus |
| `name*` | 200 caractères au plus |
| `price*`, `cost_price` | prix HT en euros, deux décimales au plus ; `price` est ignoré quand le prix se calcule à partir du coût |
| `cost_vat_rate` | TVA payée à l'achat et non récupérable, comme `vat_rate` ; `0` par défaut |
| `kind` | `good` (par défaut), `service` ou `design` |
| `unit` | 16 caractères au plus |
| `vat_rate` | `20` (par défaut), `10`, `5.5`, `2.1` ou `0` |
| `category` | nom d'une catégorie existante, à tout niveau de l'arborescence |
| `active` | `oui` (par défaut) ou `non` |
| `description` | 5000 caractères au plus |
| `supplier_id`, `supplier_ref`, `inventory_item_id` | identifiants du fournisseur et de l'article de stock |
| `supplier_url` | page chez le fournisseur, en `https` ou `http` |
| `attributes` | `clé=valeur\|clé=valeur` |

## Inventaire

5000 lignes et 5 Mo au maximum. Détail des valeurs : [référence des formats](../dev/csv-formats.md#inventory).

| Fichier | Colonnes |
|---|---|
| Outils et machines | `name*`, `site*`, `kind`, `description`, `category`, `brand`, `model`, `serial`, `location`, `status`, `project_id`, `tags`, `supplier`, `purchase_price`, `purchase_date`, `custom_fields`, `required_training_type_ids` |
| Consommables | les mêmes sans `kind`, `status` ni `required_training_type_ids`, plus `unit*` (`piece`, `m`, `g`, `kg`, `ml`, `l`, `sheet`), `quantity`, `low_stock_threshold`, `unit_cost` |
| Emplacements | `site*`, `path*` (`Salle A/Armoire 1`), `type*`, `description` ; parents d'abord |
