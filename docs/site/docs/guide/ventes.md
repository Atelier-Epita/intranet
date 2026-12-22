---
title: Ventes
sidebar_label: Ventes
description: Catalogue, promotions, commandes, production et marge des ventes de L'Atelier.
---

# Ventes

Le menu **Ventes** va du catalogue à la livraison. Onglets : **Commandes**, **Production**, **Tableau de bord**, **Produits**,
**Catégories** et **Promotions**, selon vos [permissions](#permissions).

## Commandes

### Saisir une commande

1. **Nouvelle commande** : site (définitif), client, objet, livraison souhaitée.
2. **Ajouter une ligne** : produit, variante, quantité, remise éventuelle. Sans produit, c'est une ligne
   libre, hors catalogue.
3. Choisissez la **Provenance** : **Revendu**, **Fourni par le client** (seul le travail est facturé) ou **Prestation seule**.
4. **Appliquer une promotion** si besoin, puis **Enregistrer** : la commande est un brouillon.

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

Les acomptes sont déduits des factures suivantes.

## Production

### Lancer la production

**Créer le projet**, sur une commande confirmée, crée un projet et **une fiche par pièce** à fabriquer, avec ses tâches. Si
la commande change ensuite, utilisez **Synchroniser la production** : les pièces déjà commencées sont conservées.

### Travailler sur une pièce

1. Dans **Production**, retrouvez la fiche avec **Scanner ou saisir un code** (`P-7K3QZ0MD`) ou les filtres.
2. Prenez une tâche avec **M'assigner**, puis **Démarrer**, **Terminer** ou **Passer**.
3. La fiche est terminée quand toutes ses tâches le sont.

- **Regrouper dans un lot** : un seul code pour plusieurs fiches. **Appliquer aux pièces du lot** change les tâches de même
  nom dans toutes les pièces. **Dissoudre le lot** les libère.
- **Imprimer les étiquettes** : par défaut les lots et les pièces hors lot, sinon la sélection.
- **Designs** (production filtrée sur une commande) : rattachez un fichier à la commande, à une ligne ou à une sélection. Pour
  un fichier par pièce, collez une liste `code;nom du fichier` dans **Correspondance par pièce**.

### Signaler un échec

**Signaler un échec** demande un motif. La fiche passe en **Échec** et une pièce de remplacement est ouverte, sauf si vous
décochez l'option. **Racheter la pièce** ajoute un besoin d'achat au projet.

### Achats et marge

**Achats et marge**, sur la production filtrée d'une commande, montre le chiffre d'affaires, les achats, la marge et les
reprises. **Lier un achat** rattache une demande d'achat à la commande, à une ligne ou à une pièce. Les matières prises en
stock ne sont pas comptées.

## Tableau de bord

Commandes en cours, retards, pièces bloquées, taux de reprise, charge par personne et activité récente.

## Produits

**Nouveau produit** : nom et prix de vente HT au minimum. Un produit est un article, une prestation ou une création.

- **Attributs et variantes** : la catégorie fixe les attributs ; jusqu'à trois peuvent devenir des axes de variantes (taille,
  couleur…). Chaque variante a sa référence et son écart de prix.
- **Lots** : ajoutez des produits au **Contenu du lot**. Un lot n'a pas de variantes et ne contient pas d'autre lot.
- **Tâches de production** : modèles recopiés dans les fiches, une fois par unité ou une fois par commande.
- **Fichiers** : PDF, images, SVG, broderie et modèles 3D, avec leur usage et leur portée.
- **Retirer de la vente** garde le produit au catalogue ; **Supprimer** le met 30 jours dans la **Corbeille**.
- **Importer** et **Exporter (CSV)** : voir le [format](./import-csv.md#produits-ventes).

## Catégories

**Nouvelle catégorie** : nom et attributs (texte, nombre, liste de choix, oui / non, date), obligatoires ou non. La clé d'un
attribut est définitive. Une catégorie utilisée ne peut pas être supprimée.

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
| `sales.item.read` | voir la production |
| `sales.item.update` | notes, lots et designs |
| `sales.item.update_task` | faire avancer et assigner les tâches |
| `sales.item.report_failure`, `.print` | signaler un échec, imprimer les étiquettes |
| `sales.dashboard.read` | tableau de bord, achats et marge |

**Bureau** et **Trésorier** ont tout. **Coordinateur** consulte le catalogue, les promotions, les commandes et la production.
**Lab Manager** consulte le catalogue et participe à la production. Dans un projet, **Responsable** a toutes les permissions
`sales.item.*`, **Participant** toutes sauf `sales.item.update`.
