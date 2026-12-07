---
title: Membres — détails
sidebar_label: Détails
description: Permissions, règles de validation, création des comptes, adhésions, historique, départ et effacement.
---

# Membres : détails

## Permissions

| Permission | Permet | Particularité |
|---|---|---|
| `members.member.read` | Voir les membres (hors données privées) | — |
| `members.member.create` | Créer, importer, synchroniser des membres ; voir et relancer les créations en échec | — |
| `members.member.update` | Modifier prénom, nom, pôles, sites, statut, mandats | — |
| `members.member.delete` | Faire partir un membre, annuler un départ, voir les membres supprimés | — |
| `members.member.read_private` | Voir e-mail personnel, téléphone, date de naissance d'un autre membre | Sensible (second facteur) |
| `members.member.export` | Exporter la liste en CSV | Sensible (second facteur) |
| `members.member.force_delete` | Effacer immédiatement un membre | Sensible (second facteur) |
| `members.status.manage` | Créer, modifier, supprimer des statuts | — |
| `members.training.manage` | Gérer les types de formation | — |
| `members.training.validate` | Valider ou révoquer une formation | — |

Un membre peut toujours lire son propre profil (données privées comprises) et modifier ses champs de base.
Les permissions sur un membre peuvent être limitées à un site : elles s'appliquent alors aux membres
rattachés à ce site.

## Règles de saisie

| Champ | Règle |
|---|---|
| Prénom, nom | obligatoires, 64 caractères max |
| Nom d'usage | 64 caractères max ; par défaut « Prénom Nom » |
| E-mail personnel | adresse valide |
| Téléphone | chiffres, espaces et `+ . - ( )`, 6 à 24 caractères |
| Date de naissance | `AAAA-MM-JJ`, après 1900 et dans le passé |
| Pronoms | 32 caractères max |
| Langue | `fr` ou `en` |
| Pôles | parmi `tech`, `bike`, `textile`, `mechanics`, `printing_3d`, `communication` |
| Sites | identifiants de site (minuscules, chiffres, `-`, `_`), 20 max |
| Statut | clé d'un statut existant |

## Création des comptes

```mermaid
flowchart LR
  A[Saisie] --> B[Compte Google Workspace]
  B --> C[Compte Keycloak]
  C --> D[Liaison Keycloak ↔ Google]
  D --> E[Membre créé + adhésion ouverte]
  B -. échec .-> F[Création en échec]
  C -. échec .-> F
  D -. échec .-> F
  F -- relancer --> B
```

Une création en échec indique l'étape fautive : `workspace_failed` (compte Google Workspace),
`keycloak_failed` (compte de connexion), `keycloak_link_failed` (liaison du compte de connexion) ou
`store_failed` (enregistrement du membre). Une relance (**Relancer la création**) reprend à l'étape qui a
échoué.

Un membre peut aussi apparaître **sans passer par la création** : à sa première connexion, son profil est créé
à partir de son compte Keycloak. Un administrateur peut forcer cette synchronisation (*syncMember*).

## Adhésions

- Une adhésion couvre une **année scolaire**, du 1er septembre au 31 août (mois de départ configurable).
- Elle est ouverte à la création du membre (origine « adhésion ») puis, chaque année, automatiquement pour les
  membres non supprimés dont le statut est à renouvellement automatique (origine « renouvellement »).
- Les adhésions ne contiennent aucune donnée personnelle et sont conservées même après effacement du membre.
- Onglet **Adhésions** de la fiche : colonnes **Année**, **Période**, **Statut** et **Origine**
  (« Adhésion » ou « Renouvellement »). Les adhésions ne se modifient pas à la main.

## Historique

L'onglet **Historique** de la fiche (*getMemberHistory*, du plus récent au plus ancien) regroupe :
« Membre créé », « Profil modifié », « Statut modifié », « Départ lancé », « Membre restauré »,
« Membre effacé », « Adhésion », « Mandat », « Formation validée », « Formation révoquée »,
« Rôle attribué » et « Rôle retiré ». Chaque entrée indique sa date et ses principales données.

## Départ et effacement

| Étape | Ce qui se passe |
|---|---|
| Départ (**Lancer le départ**) | Compte Google **suspendu**, compte Keycloak **désactivé**, suppression programmée (15 jours par défaut). Le membre n'apparaît plus dans les listes (sauf filtre « supprimés » de l'API) ; sa fiche affiche « Départ en cours ». |
| Annulation (**Annuler le départ**, avant l'échéance) | Comptes réactivés, membre restauré. |
| Effacement (à l'échéance, ou **Effacer immédiatement**) | Clé de chiffrement du membre **détruite** (les données chiffrées deviennent illisibles), données d'identité supprimées, compte Keycloak supprimé, compte Google laissé suspendu. Il reste une fiche « Ancien membre #xxxxxxxx ». |

Après l'effacement :

- les **adhésions** et l'historique non personnel sont conservés ;
- côté permissions, les **clés d'API** du membre sont révoquées, ses **rôles** retirés et son historique de
  connexion supprimé ;
- le [journal d'audit](../audit.md) est conservé : il ne contient que des identifiants ;
- la suppression du compte Google reste une opération **manuelle** dans la console Google.
