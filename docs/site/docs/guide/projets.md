---
title: Projets
sidebar_label: Projets
description: Créer et suivre un projet - modèles, modules, production d'une vente, coûts, fichiers, membres et clés d'API.
---

# Projets

Un projet rassemble tout ce qui concerne une réalisation. La liste propose **Mes projets** ou **Tous** (ceux que vous
pouvez lire) et des filtres par statut, site et étiquette.

## Créer un projet

1. **Nouveau projet** : choisissez un [modèle](#modèles-de-projet), puis **Continuer**.
2. Indiquez le **Nom**, le **Site** et, si besoin, la description, les étiquettes et le client.

Vous en devenez propriétaire, avec le rôle **Responsable**. Si l'aperçu indique « Rôles en cours de création »,
l'intranet réessaie tout seul.

## Faire avancer le projet

Onglet **Aperçu et statut** (propriétaire ou `projects.project.update`) :

| Statut | Passages possibles |
|---|---|
| Brouillon | Devis, En cours, Annulé |
| Devis | Brouillon, En cours, Annulé |
| En cours | Livré, Annulé |
| Livré | Facturé, Clos, Annulé |
| Facturé | Clos, Annulé |
| Clos, Annulé | aucun |

Un projet commence en Brouillon, ou En cours s'il vient d'une commande.

**Supprimer** demande de saisir le nom du projet ; il est effacé définitivement après 30 jours.

## Modèles de projet

Un projet n'affiche que les modules dont il a besoin. Le modèle choisi à la création fixe ces modules, leur ordre, les
étiquettes et les premiers besoins.

| Modèle fourni | Modules |
|---|---|
| **Projet d'atelier** (par défaut) | besoins, fichiers, coûts |
| **Événement** | besoins, événements, fichiers, inventaire |
| **Projet complet** | tous, sauf la production |
| **Vente** (par défaut pour une commande) | production, fichiers, besoins, coûts, trésorerie |

- **Changer les modules d'un projet** (propriétaire ou `projects.project.update`) : dans l'aperçu, **Modifier**, puis
  **Modules affichés**. Ajoutez, retirez ou réordonnez-les. Un module masqué garde ses données.
- **Gérer les modèles** (`projects.preset.manage`) : dans la liste des projets, **Modèles de projet**. L'**Usage** réserve un
  modèle aux projets ordinaires ou aux projets de vente ; chacun a son **Modèle par défaut**. Les projets existants ne changent
  pas.

## Modules

| Module | Contenu |
|---|---|
| **Besoins** | matériaux, outils ou produits à réunir : À prévoir, Demandé, Commandé, Disponible |
| **Produits** | pièces à fabriquer, quantité prévue et réalisée |
| **Coûts** | dépenses saisies à la main et sorties de stock du projet ; les achats de Finances ne sont pas encore inclus |
| **Trésorerie** | documents financiers du projet, selon vos droits |
| **Fichiers** | plans, photos, fichiers machine (`projects.file.write` pour envoyer) |
| **Événements** | créneaux liés ; choisissez le projet dans l'éditeur d'événement pour en ajouter |
| **Inventaire** | objets et consommables du projet |
| **Production** | pièces et options d'une commande, voir ci-dessous |
| **Membres et rôles**, **Clés d'API** | voir ci-dessous |

L'aperçu, les membres et les clés sont toujours là. Tout membre du projet peut modifier les besoins et les produits.

## Production d'une vente

Le projet créé depuis une [commande](./ventes.md#lancer-la-production) contient tout ce qui a été vendu, avec la même
arborescence : une fiche par pièce, et une par option de chaque pièce. C'est ici que l'avancement se met à jour.

### Suivre l'avancement

Le module **Production** montre l'avancement, le retard, les échecs sans remplacement, l'arborescence **Articles vendus**, les
**Tâches de la commande**, la charge par personne (**Qui fait quoi**) et l'**Activité récente**.

| Statut | Signification |
|---|---|
| À faire, En cours, Terminé | selon les tâches de la fiche, ou à la main sans tâche |
| En attente | bloquée par une livraison, le client ou une autre raison, à préciser |
| Échec | à refaire ; une autre fiche la remplace |
| Annulé | retiré de la commande |

Chaque option a son propre statut : la citation peut être terminée alors que le sweat attend sa livraison. Une pièce est
complète quand elle et toutes ses options sont terminées.

### Travailler sur une pièce

1. **Scanner** son étiquette, saisissez son code (`P-7K3QZ0MD`) dans la recherche ou ouvrez-la dans l'arborescence.
2. Lisez **À appliquer** : textes, fichiers et images. Puis, dans **Tâches**, **Je m'en charge** et faites avancer la tâche.
3. Changez le statut d'une fiche, d'une sélection ou, avec **Changer toute la ligne**, d'une ligne entière, avec ou sans les
   options.

- **Regrouper dans un lot** : sélectionnez plusieurs pièces pour les suivre sous un seul code. Une tâche du lot peut
  s'appliquer à toutes ses pièces.
- **Fichiers de production** : rattachez un fichier de la fiche des articles vendus à la commande, à une ligne ou à une
  sélection. Pour un fichier par pièce, collez une liste `code;nom du fichier`.
- **Signaler un échec** : donnez un motif. La fiche garde son historique. **Refaire la pièce** ouvre une remplaçante : une
  pièce est à refaire avec toutes ses options, une option seule. **Racheter la matière** ajoute un besoin d'achat au projet.

### Imprimer les étiquettes

**Étiquettes** imprime celles des lots et des pièces hors lot ; le menu d'une ligne ou la barre de sélection, seulement
celles choisies. Envoyez-les à une **Imprimante à étiquettes** ou, sans imprimante, imprimez-les depuis le navigateur, sur une
**Planche A4 à découper** ou **Une étiquette par page**.

Au format **Automatique**, une pièce avec options reçoit une **Liste des options** (62 × 100 mm) à attacher à
l'article : QR code, options et textes, avec une case par option, vide, en attente, faite ou en échec. L'étiquette montre l'état
du moment ; réimprimez-la, ou scannez-la pour voir l'état actuel.

### Commande modifiée

Le projet affiche **La commande a changé**. **Mettre à jour depuis la commande** demande aussi le droit de lire la commande :

- les nouvelles pièces sont ajoutées ;
- celles en trop sont annulées si personne ne les a commencées ;
- les autres sont gardées avec la mention **Plus demandé par la commande**. Terminez-les ou signalez-les en échec, sinon le
  projet n'atteint pas 100 %. En échec, elles ne sont pas refaites.

Changer l'article d'une ligne compte comme une nouvelle pièce. La production d'une commande clôturée ou annulée ne change plus.

### Permissions de la production

| Permission | Permet |
|---|---|
| `projects.item.read` | voir la production et les fichiers de la commande |
| `projects.item.update` | notes, lots, fichiers de production et mise à jour depuis la commande |
| `projects.item.update_task` | faire avancer et assigner les tâches, changer les statuts |
| `projects.item.report_failure`, `.print` | signaler un échec, imprimer les étiquettes |

**Bureau** et **Trésorier** les ont toutes, **Lab Manager** toutes sauf `.update`, **Coordinateur** seulement `.read`. Dans un
projet, **Responsable** les a toutes, **Participant** toutes sauf `.update`.

## Membres et rôles

Permission `projects.project.manage_roles`, donnée au Responsable. Ajoutez ou retirez des personnes dans un rôle, ou
**Créer un rôle** limité au projet.

| Rôle | Donne |
|---|---|
| **Responsable** | toutes les permissions de projet |
| **Participant** | lire le projet et ses fichiers, en ajouter, créer un événement, signaler un incident, demander un achat, faire avancer la production |

## Clés d'API du projet

Permission `projects.apikey.manage`. Une clé de projet ne reçoit que des permissions sur ce projet. Elle s'affiche une
seule fois, puis se renouvelle ou se révoque comme une [clé personnelle](./profil/cles-api.md#renouveler-ou-révoquer).
