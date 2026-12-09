---
title: Ventes
sidebar_label: Ventes
description: Tenir le catalogue des produits vendus par L'Atelier (articles, prestations, créations), leurs catégories, variantes, lots et fichiers de fabrication.
---

# Ventes

Le menu **Ventes** (`/app/sales`) rassemble ce que L'Atelier vend : vêtements brodés ou floqués, pièces imprimées en
3D, découpes, prestations… Cette première version couvre le **catalogue** ; les commandes, devis, factures et le
suivi de production arrivent dans les versions suivantes. Les boutons n'apparaissent que si vous avez le droit
correspondant. Les noms d'opérations de l'[API Sales](/dev/api/sales) sont indiqués entre parenthèses.

Le module a deux onglets : **Produits** et **Catégories**.

## Aperçu

- Un **produit** est ce qui figurera sur une commande : un **article** (objet vendu tel quel ou fabriqué), une
  **prestation** (travail facturé à l'unité ou à l'heure) ou une **création** (fichier ou motif réalisé pour le
  client). Il a un prix de vente HT, un taux de TVA et, en option, une référence (SKU), un coût de revient, une
  unité et une description reprise sur les devis.
- Une **catégorie** (Textile, Impression 3D…) définit les **attributs** de ses produits : taille, couleur,
  matière, dimensions… Un attribut a un type (texte, nombre, liste de choix, oui / non, date) et peut être
  obligatoire.
- Une **variante** est une combinaison vendue d'un produit, par exemple un t-shirt en taille M et en noir. Elle a
  sa propre référence, un écart de prix éventuel et peut être liée à un article de stock.
- Un **lot** regroupe d'autres produits vendus ensemble (un coffret, un kit), avec leurs quantités.
- Des **fichiers** (motifs de broderie, modèles 3D, textes pour le devis, références visuelles) peuvent être joints
  à un produit.

## Produits

### Rechercher et filtrer

La liste affiche les produits du catalogue (*listCatalogProducts*) avec leur prix HT, leur type, leur catégorie et leur
état (**Actif** ou **Inactif**). La recherche porte sur le nom, la référence, la référence fournisseur et les
références des variantes (deux caractères au moins). Les filtres **Type**, **Catégorie** et **En vente** se
combinent ; **Corbeille** (droit de suppression) affiche les produits supprimés.

Un produit **inactif** reste dans le catalogue mais ne pourra plus être ajouté à une commande : c'est la façon de
retirer un produit de la vente sans perdre son historique.

### Créer ou modifier un produit

**Nouveau produit** (permission `sales.product.create`) ouvre le formulaire (*createCatalogProduct*) ; un clic sur une
ligne ouvre le produit (*updateCatalogProduct*, permission `sales.product.update`, sinon la fiche est en lecture seule).

1. Renseignez au moins le **Nom** et le **Prix de vente HT** (par exemple `12,50`). La **TVA** est à 20 % par
   défaut ; les taux 10 %, 5,5 %, 2,1 % et 0 % sont proposés.
2. La **Référence (SKU)** est facultative ; elle est passée en majuscules et doit être unique dans tout le catalogue,
   variantes comprises (lettres, chiffres, `.`, `_`, `-`, 40 caractères au plus).
3. Choisissez une **Catégorie** pour faire apparaître ses attributs. Changer de catégorie retire les variantes.
4. Dans **Approvisionnement**, vous pouvez lier un **Fournisseur** (droit de lecture des fournisseurs) et sa
   référence, ainsi qu'un **Article de stock** de l'inventaire pour un article vendu tel quel.
5. **Enregistrer**. Les erreurs s'affichent sous les champs concernés.

### Attributs et variantes

Dans **Attributs**, les valeurs saisies s'appliquent au produit entier. Pour vendre plusieurs déclinaisons,
cochez jusqu'à trois **axes de variantes** (par exemple Taille et Couleur) : ces attributs disparaissent des
valeurs par défaut et se renseignent variante par variante.

Dans **Variantes**, **Ajouter une variante** crée une ligne avec :

- sa **référence**, préremplie avec celle du produit suivie d'un tiret ;
- une valeur pour chaque axe (chaque combinaison n'apparaît qu'une fois) ;
- un **écart de prix HT**, positif ou négatif (`-1,50`), ajouté au prix du produit ;
- un **article de stock** éventuel et une case **Actif**.

Un attribut obligatoire doit être renseigné sur le produit ou, s'il s'agit d'un axe, sur chaque variante.

### Lots

Dans **Contenu du lot**, **Ajouter un produit au lot** permet de chercher un produit, d'indiquer une variante (par
sa référence) et une **Quantité** (de 1 à 1000). Un lot ne peut pas avoir de variantes, ne peut pas contenir un
autre lot ni se contenir lui-même. Un produit qui entre dans un lot ne peut pas être supprimé tant qu'il n'en est
pas retiré.

### Tâches de production

**Tâches de production** décrit le travail à faire pour chaque vente : par exemple « Préparer le fichier » **une
fois par commande** et « Broder » **une fois par unité**, avec des instructions. Ces modèles seront recopiés dans le
projet créé à partir d'une commande (version suivante du module).

### Fichiers du produit

La section **Fichiers** d'un produit existant liste ses fichiers (*listProductAssets*, permission
`sales.asset.read`). Pour en joindre un (permissions `sales.asset.create` et `sales.product.update`) :

1. choisissez son **Usage** : fichier de fabrication, texte pour le devis, référence visuelle ou autre ;
2. choisissez sa **Portée** : toute la commande, une ligne de commande ou chaque unité ;
3. déposez le fichier dans **Joindre un fichier**.

Sont acceptés : PDF, images (converties en webp), SVG, texte, broderie (`dst`, `pes`, `jef`, `exp`) et modèles 3D
(`stl`, `obj`, `3mf`, `step`). Un produit a au plus 100 fichiers. Le menu de chaque ligne permet d'**Ouvrir** le
fichier (lien temporaire), de le **Modifier** (nom, usage, portée, notes) ou de le **Supprimer**.

### Actions groupées

Cochez des produits pour **Mettre en vente**, **Retirer de la vente**, **Changer de catégorie** ou **Supprimer**
(*bulkCatalogProducts*, 200 produits au plus). Dans la corbeille, l'action est **Restaurer**. Chaque produit est traité
séparément : la fenêtre liste ceux qui ont échoué et pourquoi (par exemple un produit qui entre dans un lot).

### Supprimer et restaurer

**Supprimer** (permission `sales.product.delete`) place le produit dans la corbeille : sa référence redevient
libre et il peut être **restauré** pendant 30 jours, tant que sa référence n'a pas été reprise. Passé ce délai, le
produit et ses fichiers sont supprimés définitivement.

### Import et export CSV

**Exporter (CSV)** télécharge `produits.csv` avec tous les produits du catalogue (*exportCatalogProducts*). **Importer**
(permissions de création et de modification) vérifie d'abord le fichier (**Vérifier**), affiche les erreurs ligne
par ligne, puis **Importer** crée les nouveaux produits et met à jour ceux dont la référence existe déjà. Les
colonnes sont décrites dans les [formats d'import CSV](./import-csv.md#produits-ventes).

## Catégories

L'onglet **Catégories** liste les catégories et leurs attributs (*listCategories*). **Nouvelle catégorie**
(permission `sales.product.create`) ouvre le formulaire :

1. donnez un **Nom** (unique) et une description ;
2. **Ajouter un attribut** : saisissez son **libellé** (« Taille du col ») ; la **clé** technique est proposée
   automatiquement (`taille_du_col`) et sert dans l'import CSV ;
3. choisissez le **Type** ; pour une **Liste de choix**, saisissez un choix par ligne ;
4. cochez **Obligatoire** si chaque produit doit renseigner cet attribut.

La clé d'un attribut existant ne peut plus changer. Une modification qui rendrait des produits existants invalides
(choix retiré alors qu'il est utilisé, attribut rendu obligatoire mais non renseigné…) est refusée : corrigez
d'abord les produits concernés. Une catégorie ne peut être supprimée que si aucun produit ne l'utilise ; elle reste
30 jours dans la corbeille.

## Permissions

| Permission | Permet |
|---|---|
| `sales.product.read` | voir le module, les produits et les catégories |
| `sales.product.create` | créer des produits et des catégories |
| `sales.product.update` | modifier produits et catégories, actions groupées, joindre des fichiers (avec `sales.asset.create`) |
| `sales.product.delete` | supprimer et restaurer, voir la corbeille |
| `sales.asset.read` / `create` / `update` / `delete` | voir, joindre, modifier et retirer les fichiers des produits |

À l'installation, le rôle **Trésorier** reçoit toutes ces permissions ; **Coordinateur** et **Lab Manager**
peuvent consulter le catalogue et ses fichiers. Sur une installation existante, ces permissions sont à ajouter aux
rôles depuis **Administration** → **Rôles**.
