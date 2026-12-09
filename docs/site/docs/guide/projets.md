---
title: Projets
sidebar_label: Projets
description: Créer et suivre un projet - statuts, besoins, produits, coûts, fichiers, membres, rôles et clés d'API.
---

# Projets

Un projet centralise tout ce qui concerne une réalisation (une commande, une fabrication interne, un atelier) :
ses besoins, les produits à fabriquer, les coûts, les fichiers, les événements, les objets d'inventaire et les
personnes qui y participent. Tout se passe dans le menu **Projets** (`/app/projects`). Les boutons n'apparaissent
que si vous avez le droit correspondant. Les noms d'opérations de l'[API Projects](/dev/api/projects) sont indiqués
entre parenthèses pour les scripts.

## Liste des projets

La liste affiche les projets que vous pouvez voir : les vôtres (créés ou dont vous êtes membre) et ceux que vos
rôles vous permettent de lire (*listProjects*).

- **Mes projets** : ne garde que les projets dont vous êtes propriétaire ou membre.
- **Statut**, **Site** et **Étiquette** : filtres.
- **Recherche** : par mots du nom ou des étiquettes, sans tenir compte des accents ni des majuscules ; le début
  d'un mot suffit (« perc » trouve « Perceuse »).
- **Charger plus** affiche la page suivante.

En [mode administrateur](./roles/mode-admin.md), la permission `projects.project.read_all` affiche tous les
projets, ce qui n'est utile que pour l'administration.

## Créer un projet

Tout membre peut créer son propre projet (permission `projects.project.create`, donnée par le rôle `Membre`).

1. Cliquez sur **Nouveau projet**.
2. Renseignez le **Nom**, le **Site**, éventuellement une **Description**, des **Étiquettes** et un **Client**.
3. Validez (*createProject*). Le projet démarre au statut **Brouillon** et vous en êtes le **propriétaire**.

L'intranet crée automatiquement deux rôles de projet, **Responsable** (tous les droits sur le projet) et
**Participant** (lecture, fichiers, création d'événements, signalement de pannes, demandes d'achat, production des commandes : voir les fiches, faire avancer les tâches, imprimer les étiquettes), et vous
attribue le rôle Responsable. Si le service des droits est momentanément indisponible, l'aperçu indique
« Rôles en cours de création » : l'intranet réessaie tout seul, ou vous pouvez cliquer sur **Réessayer**
(*provisionProject*). Le propriétaire garde tous les droits sur son projet pendant ce temps.

## Statuts et transitions

| Statut | Passages possibles |
|---|---|
| Brouillon | Devis, En cours, Annulé |
| Devis | Brouillon, En cours, Annulé |
| En cours | Livré, Annulé |
| Livré | Facturé, Clos, Annulé |
| Facturé | Clos, Annulé |
| Clos, Annulé | aucun (définitif) |

Dans l'onglet **Aperçu et statut**, choisissez le nouveau statut puis validez (*changeProjectStatus*). Il faut être
propriétaire ou avoir `projects.project.update`. Le même onglet permet de **Modifier** le nom, la description, le
client et les étiquettes (*updateProject*) et de **Supprimer** le projet (`projects.project.delete`,
*deleteProject*) ; un projet supprimé disparaît des listes puis est effacé définitivement après 30 jours.

## Besoins

L'onglet **Besoins** liste ce qu'il faut réunir : matériaux, outils, consommables ou produits, avec une quantité,
une unité et un état (**À prévoir**, **Demandé**, **Commandé**, **Disponible**). Un besoin peut pointer vers un
objet de l'inventaire. Tout membre du projet peut ajouter, modifier ou supprimer des besoins (*createNeed*,
*updateNeed*, *deleteNeed*).

## Produits à fabriquer

L'onglet **Produits** suit ce qui doit être fabriqué : nom, quantité, quantité réalisée et notes. Mettez à jour la
quantité réalisée au fil de l'avancement (*updateProduct*). Tout membre du projet peut les modifier.

## Coûts

L'onglet **Coûts** additionne :

- les **dépenses saisies à la main** (libellé, montant en euros, date ; un montant négatif pour un remboursement),
  réservées au propriétaire et aux personnes ayant `projects.project.update` ;
- la **consommation de l'inventaire** : les sorties de stock rattachées au projet, valorisées au coût unitaire du
  moment. Si l'inventaire est indisponible ou si vous ne pouvez pas le consulter, la section l'indique et n'est pas
  comptée dans le total ;
- les **achats** (module Finances) viendront plus tard.

## Fichiers

L'onglet **Fichiers** stocke les plans, devis, photos et fichiers machine du projet. Les membres peuvent les
consulter ; l'envoi et la suppression demandent `projects.file.write` (rôles Responsable et Participant) ou
d'être propriétaire. Les images sont converties et leurs métadonnées retirées à l'envoi.

## Événements et inventaire

- L'onglet **Événements** affiche les créneaux et réservations de machines liés au projet. Pour en ajouter un,
  créez un événement et choisissez le projet dans le champ **Projet**.
- L'onglet **Inventaire** liste les objets et consommables appartenant au projet. Les formulaires d'inventaire,
  de mouvements de stock et d'emprunt proposent un sélecteur de projet.

## Membres et rôles

L'onglet **Membres et rôles** (permission `projects.project.manage_roles`, rôle Responsable) permet de :

- voir les rôles du projet et leurs permissions, en créer d'autres limités à ce projet ;
- **ajouter un membre** à un rôle en le cherchant par son nom, ou le **retirer**.

Les membres d'un projet sont son propriétaire et toutes les personnes ayant un rôle sur ce projet. La liste se met
à jour quelques secondes après un changement. Voir aussi [rôles : tâches courantes](./roles/taches.md#rôles-de-projet).

## Clés d'API du projet

L'onglet **Clés d'API** (permission `projects.apikey.manage`) crée des clés appartenant au projet, par exemple
pour une machine ou un script. Une clé de projet ne peut recevoir que des rôles de ce projet. La clé complète
n'est affichée **qu'une seule fois** à la création : copiez-la tout de suite. Vous pouvez la **renouveler** ou la
**révoquer** à tout moment.

## Données personnelles

Quand un membre quitte l'association et que son compte est effacé, il est retiré des membres du projet ; s'il en
était propriétaire, le projet est conservé et affiche « Ancien membre ».
