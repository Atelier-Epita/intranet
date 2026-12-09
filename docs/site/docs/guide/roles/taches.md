---
title: Rôles — tâches courantes
sidebar_label: Tâches courantes
description: Créer un rôle, lui donner des autorisations, l'attribuer, le relier à Keycloak, gérer les rôles de projet.
---

# Rôles : tâches courantes

Les rôles se gèrent dans **Administration** → **Rôles** (`/app/admin/roles`) et
**Attributions** (`/app/admin/assignments`). Ces écrans n'ont pas besoin du mode administrateur.
Les noms d'opérations de l'[API Authz](/dev/api/authz) sont indiqués entre parenthèses.

## Consulter les rôles et le catalogue

- **Rôles** (*listRoles*, permission `authz.role.read`) : tableau **Nom**, **Description**,
  **Rôle Keycloak associé** et nombre de **Permissions**. Les rôles par défaut portent le badge **Système**.
  Cliquez sur un nom pour ouvrir le rôle.
- Le catalogue des permissions (*listPermissions*) apparaît dans la liste **Permission** de l'éditeur,
  regroupé par module (Membres, Inventaire, Finances…). Le détail est dans le
  [catalogue des permissions](./details.md#catalogue-des-permissions).

## Créer un rôle global

Permission : `authz.role.create`.

1. **Rôles** → **Nouveau rôle**.
2. Saisissez un **Nom** unique (100 caractères max), éventuellement une **Description** et un
   **Rôle Keycloak associé** (voir ci-dessous).
3. **Créer le rôle** : la page du rôle s'ouvre.
4. Section **Permissions** : cochez les **Permissions** voulues (**Maj** + clic pour cocher ou décocher une
   plage), choisissez leur **Portée** commune (voir [les ARN](./arn.md#portée-dans-les-formulaires)), puis
   **Ajouter**. Retirez-en une avec **Retirer**, ou plusieurs d'un coup : cochez-les dans la liste (**Maj** + clic
   pour une plage), puis **Retirer la sélection (N)**.
5. Cliquez sur **Enregistrer les permissions** (*replaceRoleGrants*, 500 autorisations au maximum par rôle).
   **Annuler les changements** revient à la liste enregistrée.

La liste enregistrée remplace entièrement l'ancienne. Pour modifier ensuite le nom, la description ou la
correspondance Keycloak : changez les champs en haut de la page du rôle puis **Enregistrer**
(`authz.role.update`). Sans cette permission, la page est en lecture seule.

## Attribuer ou retirer un rôle

Permission : `authz.role.assign`. Deux chemins mènent au même bloc : la section **Attributions** de la page
d'un rôle, ou **Administration** → **Attributions** puis le choix du **Rôle**.

- **Attribuer** (*assignRole*) : sous **Attribuer le rôle**, tapez au moins 2 caractères dans
  **Rechercher des membres**, cochez les personnes, puis **Attribuer à N membres**. Les attributions
  existantes sont conservées ; 200 personnes au maximum à la fois.
- **Retirer** (*unassignRole*) : cochez des titulaires dans la liste, puis **Retirer à N titulaires**.
  Seules les attributions manuelles peuvent être retirées ici ; celles marquées **Via Keycloak** se retirent
  dans Keycloak.

Chaque titulaire porte le badge **Utilisateur** ou **Clé d'API**. Chaque attribution apparaît dans
l'[historique du membre](../membres/details.md#historique).

:::note Bientôt
L'écran ne permet d'attribuer un rôle qu'à des membres. Attribuer un rôle à une clé d'API se fait via l'API.
:::

## Relier un rôle à Keycloak

Renseignez le champ **Rôle Keycloak associé** d'un rôle global (par exemple `Bureau` ↔ `intranet-admin`).
Les personnes ayant ce rôle dans Keycloak reçoivent alors automatiquement le rôle dans l'intranet ;
la synchronisation a lieu toutes les 5 minutes (par défaut) lorsque Keycloak est configuré.
Ces attributions ont l'origine « keycloak » (badge **Via Keycloak**) ; les autres ont l'origine « manuelle ».

## Supprimer un rôle

Permission `authz.role.delete`. En bas de la page du rôle : **Supprimer le rôle**, saisissez le nom du rôle
pour confirmer, puis **Confirmer : Supprimer le rôle**. Les attributions du rôle sont supprimées avec lui.
Les **rôles par défaut** (badge **Système** : Bureau, Trésorier…) ne peuvent pas être supprimés ; le bouton
n'apparaît pas.

## Rôles de projet

Les responsables d'un projet (permission `projects.project.manage_roles` sur le projet) gèrent les rôles du
projet : création, modification, autorisations, attributions. Ces rôles ne peuvent contenir que des
permissions de projet, sur ce projet. Les clés d'API du projet se gèrent avec `projects.apikey.manage`.

:::note
Le module Projets n'est pas encore disponible : la gestion des rôles de projet existe côté serveur (API)
mais n'a pas encore d'écran.
:::
