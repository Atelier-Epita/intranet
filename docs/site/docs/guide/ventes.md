---
title: Ventes
sidebar_label: Ventes
description: Catalogue, options, personnalisation, promotions, commandes et marge des ventes de L'Atelier.
---

# Ventes

Le menu **Ventes** va du catalogue à la livraison : commandes, tableau de bord, catalogue et promotions, selon
vos [permissions](#permissions). La production se suit dans les [projets](./projets.md#production-dune-vente).

## Commandes

### Saisir une commande

1. **Nouvelle commande** : site (définitif), client, objet, livraison souhaitée.
2. **Ajouter une ligne** : produit, variante (taille, couleur…), quantité, remise éventuelle. Une valeur qui n'existe pas avec
   les autres choix est signalée ; la prendre passe à la variante la plus proche. Sans produit, c'est une ligne
   libre, hors catalogue. Avec plusieurs lignes, choisissez dans l'arborescence celle à modifier ; glissez-la pour la déplacer.
3. Choisissez la **Provenance** : **Revendu**, **Fourni par le client** (seul le travail est facturé) ou **Prestation seule**.
4. Ajoutez les [options et la personnalisation](#options-et-personnalisation) du produit.
5. **Appliquer une promotion** si besoin, puis **Enregistrer** : la commande est un brouillon.

### Options et personnalisation

- **Option** : un autre produit du catalogue ajouté à une ligne, comme une broderie sur un sweat. Seuls les produits acceptés
  par l'article sont proposés. Une option a son prix, sa remise et parfois ses propres options, sur quatre niveaux au
  plus. Sa **Quantité par unité** vaut pour une pièce : une broderie sur 20 sweats compte pour 20.
- **À fournir** : les textes, fichiers ou images demandés par l'article, comme la phrase d'une citation ou le dessin
  d'une broderie.
- **Reprendre un fichier déjà utilisé** : un même fichier peut servir à plusieurs lignes, il n'est gardé et imprimé
  qu'une fois.

Un brouillon peut rester incomplet : **À compléter** signale ce qui manque. Il faut tout remplir pour confirmer, et pour
enregistrer les lignes ajoutées ou changées ensuite.

### Suivre une commande

Brouillon → Confirmée → En production → Prête → Livrée → Clôturée. Une commande peut être annulée avant la livraison.

- **Confirmer** (`sales.order.confirm`) : la commande ne peut plus être supprimée. La modifier demande un motif, et
  **Révisions** garde les versions précédentes.
- **Réception** : pour une ligne fournie par le client, notez la quantité reçue et l'état des pièces.

### Stock réservé

À la confirmation, une ligne **Revendu** liée à un article de stock réserve la quantité ; elle sort du stock à la livraison.

| Statut | Signification |
|---|---|
| Réservé | tout le besoin est réservé |
| Partiel | la quantité manquante devient un besoin d'achat du projet |
| Consommé, Libéré | livré, ou rendu au stock |
| À réessayer | la réservation a échoué ; la cause est affichée |

**Actualiser le stock** relance la réservation, avec la permission `inventory.stock.reserve`.

### Devis et factures

**Générer un devis** et **Générer une facture** créent des brouillons dans [Finances](./finances.md), à émettre là-bas. Il
faut aussi le droit d'y créer ces documents.

| Type de facture | Contenu |
|---|---|
| **Totale** | tout ce qui n'est pas encore facturé |
| **Acompte** | un pourcentage du HT, avant toute autre facture |
| **Livraison** | seulement les quantités choisies |

Les options suivent leur ligne dans la même proportion. Une option ajoutée après la facturation complète de sa ligne se facture
avec une facture **Totale**. Les acomptes sont déduits des factures suivantes.

Pour choisir l'affichage des options et des images dans le PDF, voir [Mise en page du PDF](./finances.md#mise-en-page-du-pdf).

### Lancer la production

Sur une commande confirmée, **Créer le projet** et choisissez au besoin le [**Modèle de projet**](./projets.md#modèles-de-projet).
Le projet reçoit une fiche par pièce et par option, et devient la référence pour l'avancement : le travail se suit
[dans le projet](./projets.md#production-dune-vente). La commande en montre un résumé, avec **Ouvrir le projet**.

Elle passe seule à **Prête** quand toutes les pièces sont terminées, sans échec à remplacer ni tâche de la commande ou d'un
lot à finir, et revient en production si ce n'est plus le cas. **Marquer prête** le fait à la main.

### Achats et marge

Le bouton **Achats et marge** d'une commande (`sales.dashboard.read`) montre le chiffre d'affaires, les achats, la marge et les
reprises. **Lier un achat** rattache une demande d'achat à la commande, à une ligne ou à une pièce. Les matières prises en
stock ne sont pas comptées.

## Tableau de bord

Commandes en cours et leur avancement, retards, pièces en attente ou en échec, taux de reprise et marge. La charge par personne et
l'activité récente sont dans chaque projet.

## Produits

Le **Catalogue** s'affiche en **Arborescence**, avec les catégories, ou en **Tableau**, pour les actions en lot, la corbeille et
le CSV.

**Nouveau produit** : un nom, et un prix de vente HT ou un coût, au minimum. Un produit est un article, une prestation ou une création.

- **Prix et variantes** : voir [ci-dessous](#prix-et-variantes).
- **Approvisionnement** : fournisseur, référence et lien vers sa page, à ouvrir en un clic.
- **Options et personnalisation** : un produit reprend celles de ses catégories et peut avoir les siennes.
- **Lots** : ajoutez des produits au **Contenu du lot**. Un lot n'a pas de variantes et ne contient pas d'autre lot.
- **Tâches de production** : modèles recopiés dans les fiches, une fois par unité ou une fois par commande.
- **Fichiers** : PDF, images, SVG, broderie et modèles 3D, avec leur usage et leur portée. Une **Référence visuelle** peut ne
  concerner qu'une couleur ou qu'un couple ; elle s'affiche alors sur la ligne de commande.
- **Retirer de la vente** garde le produit au catalogue ; **Supprimer** le met 30 jours dans la **Corbeille**.
- **Importer** et **Exporter (CSV)** : voir le [format](./import-csv.md#produits-ventes).

### Prix et variantes

Saisissez le **Coût fournisseur HT**. La **TVA payée à l'achat** s'y ajoute quand elle n'est pas récupérable : c'est le cas
d'une association en franchise en base (art. 293 B du CGI). Le **Prix de vente** est ensuite :

| Choix | Prix obtenu pour un coût de 9,78 € HT et 20 % de TVA (11,74 €) |
|---|---|
| **Prix fixe** | le prix saisi |
| **Coût + montant** | 16,74 € avec 5 € |
| **Coût + pourcentage** | 17,61 € avec 50 % |
| **Selon la catégorie** | la règle de la catégorie ; la modifier change aussitôt le prix |

Un produit peut se décliner selon trois attributs au plus, comme la taille et la couleur. La catégorie propose les valeurs ;
retirez ou ajoutez celles du produit.

1. **Créer les couples** : chaque case de la grille est un couple vendu, avec son prix. Une case vide n'existe pas.
2. Sélectionnez une case, une ligne, une colonne ou **Tout**.
3. **Retirez** les couples que le fournisseur n'a pas, ou donnez aux couples choisis leur coût (10,07 € en XXXL, par
   exemple), leur prix de vente, ou retirez-les de la vente.

Changer un prix ne modifie pas les commandes déjà enregistrées.

## Catégories

Les catégories se gèrent dans l'arborescence du **Catalogue**. **Catégories supprimées** permet de les restaurer.

Les catégories forment une arborescence de six niveaux au plus. Une catégorie transmet ses réglages à ses sous-catégories et à leurs
produits ; en cas de doublon, le réglage le plus proche du produit l'emporte. Pour en changer un, cliquez dessus dans la
liste **Hérité** : il est copié dans la sous-catégorie, où vous pouvez le modifier.

| Réglage | Rôle |
|---|---|
| Attributs | texte, nombre, liste de choix, oui / non ou date, obligatoires ou non. **Se choisit à la vente** crée des variantes. La clé d'un attribut est définitive |
| Groupes d'options | catégories dont les produits peuvent être ajoutés en options, avec un maximum et, au besoin, obligatoires |
| Personnalisation | textes, fichiers ou images à fournir lors d'une vente, obligatoires ou non |
| Réglages par défaut | type, unité, TVA, provenance, tâches et prix des **nouveaux** produits. Les produits existants ne changent pas, sauf le prix de ceux réglés **Selon la catégorie** |

Pour vendre des broderies sur des sweats : créez une catégorie « Broderies » avec ses produits, puis ajoutez-la aux groupes
d'options de la catégorie « Sweats ».

**Réorganiser** : dans l'arborescence du catalogue, repliez ou dépliez les branches, puis glissez une catégorie ou un
produit vers sa nouvelle place. **Déplacer vers…**, dans le menu d'une ligne, fait la même chose sans glisser. Rien ne
change avant l'enregistrement, proposé en bas de l'écran.

Un groupe d'options obligatoire ne peut pas contenir la catégorie qui le demande.

Une catégorie ne peut pas être supprimée tant qu'elle contient un produit ou une sous-catégorie, ou qu'elle sert de groupe
d'options.

## Promotions

**Nouvelle promotion** : nom, code facultatif, pourcentage ou montant fixe, portée, période, montant minimum et cumul. La
commande garde une copie de la promotion : la modifier plus tard ne change rien aux commandes existantes.

## Permissions

| Permission | Permet |
|---|---|
| `sales.product.*` | voir et gérer produits et catégories |
| `sales.asset.*` | voir et gérer les fichiers des produits |
| `sales.promotion.*` | voir et gérer les promotions |
| `sales.order.*` | voir et gérer les commandes, leurs devis et factures |
| `sales.dashboard.read` | tableau de bord, achats et marge |

**Bureau** et **Trésorier** ont tout. **Coordinateur** consulte le catalogue, les promotions et les commandes. **Lab Manager**
consulte le catalogue. Les permissions de la production sont celles des
[projets](./projets.md#permissions-de-la-production).
