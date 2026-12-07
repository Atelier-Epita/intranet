---
title: Membres — aperçu
sidebar_label: Aperçu
description: Ce qu'est un membre dans l'intranet, ses comptes, son statut, son adhésion et son historique.
---

# Membres : aperçu

Le module **Membres** (menu **Membres**, `/app/members`) est le point d'entrée pour les comptes de
l'association. Il est géré par les administrateurs (bureau, coordinateurs) ; chaque membre peut consulter et
compléter son propre profil (voir [mon profil](../profil/index.md)).

## Un membre, c'est…

- **Deux comptes créés automatiquement** : un compte Google Workspace `prenom.nom@<domaine>` (tout membre en
  reçoit un) puis un compte sur le serveur d'authentification (Keycloak), relié à ce compte Google.
  L'identifiant Keycloak devient l'identifiant définitif du membre.
- **Un profil** : prénom, nom, nom d'usage, pronoms, langue, avatar, coordonnées personnelles
  (e-mail personnel, téléphone, date de naissance), pôles et sites.
- **Un statut** (actif, bureau, alumni…, [personnalisable](../organisation.md#statuts-de-membre)).
- **Des adhésions** : une par année scolaire (de septembre à août par défaut), renouvelée automatiquement
  pour les statuts qui le prévoient. Il n'y a pas de cotisation.
- **Des mandats** : les postes au bureau (président·e, trésorier·e…) avec dates de début et de fin.
- **Des formations validées** : indicatives uniquement, elles n'empêchent jamais d'utiliser une machine.
- **Un historique** : adhésions, changements de statut, mandats, formations, rôles attribués.

Sur la fiche d'un membre, ces informations sont réparties en onglets : **Profil**, **Historique**,
**Mandats**, **Formations** et **Adhésions**, suivis de la section **Départ**.

## Ce qui est privé

L'e-mail personnel, le téléphone et la date de naissance ne sont visibles que par le membre lui-même et par
les personnes ayant la permission sensible `members.member.read_private` (après
[validation par second facteur](../roles/mode-admin.md#validation-par-second-facteur)). À l'écran, elles sont masquées
sous **Informations privées** jusqu'à ce que vous cliquiez sur **Afficher**. Chaque consultation de ces
données par un tiers est enregistrée dans le [journal d'audit](../audit.md).
Ces données sont chiffrées avec une clé propre à chaque membre.

## Départ d'un membre

Un départ n'efface pas tout de suite : les comptes sont suspendus et la suppression définitive a lieu
**15 jours** plus tard (délai par défaut), ce qui laisse le temps d'annuler. L'historique d'adhésion est conservé
sous un pseudonyme (« Ancien membre #xxxxxxxx »). Voir [départ et effacement](./details.md#départ-et-effacement).

## Pour aller plus loin

- [Tâches courantes](./taches.md) : créer, rechercher, modifier, importer, faire partir un membre.
- [Détails](./details.md) : permissions, règles de validation, création des comptes, historique.
- [Format d'import CSV](../import-csv.md).
