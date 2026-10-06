---
title: Administration
description: Le menu Administration de l'intranet, ses sections et les tâches de paramétrage courantes.
---

# Administration

## Aperçu

Le menu **Administration** (`/app/administration`) regroupe le paramétrage de l'intranet. Il apparaît dans le
menu latéral si vous avez accès à au moins une section ; seules les sections autorisées sont affichées, sous
forme d'onglets en haut de page.

| Section | Adresse | Permission | Contenu |
|---|---|---|---|
| **Rôles** | `/app/administration/roles` | `authz.role.read` | Rôles, permissions et correspondance avec Keycloak |
| **Attributions** | `/app/administration/affectations` | `authz.role.read` | Attribuer ou retirer des rôles en masse |
| **Clés d'API** | `/app/administration/cles-api` | `authz.apikey.read` (élevée) | Toutes les clés d'API (mode administrateur) |
| **Organisation** | `/app/administration/organisation` | `settings.organization.update` ou `settings.site.manage` | Mentions légales et sites |
| **Statuts** | `/app/administration/statuts` | `members.status.manage` | Statuts d'adhésion personnalisables |
| **Formations** | `/app/administration/formations` | `members.training.manage` | Types de formation et durée de validité |
| **Journal d'audit** | `/app/administration/journal` | `audit.record.read` (sensible) | Historique vérifiable des actions |

Seule la section **Clés d'API** demande le [mode administrateur](./roles/mode-admin.md) ; le
**Journal d'audit** demande une [validation par passkey](./roles/mode-admin.md#validation-par-passkey).

Les rôles et attributions sont décrits dans [rôles : tâches courantes](./roles/taches.md), le journal
dans [journal d'audit](./audit.md).

## Tâches courantes

Les suppressions demandent toujours une confirmation (**Confirmer : Supprimer** ou **Annuler**).

### Gérer les statuts

**Administration** → **Statuts**. Le tableau affiche **Clé**, **Libellé**, **Renouvellement automatique**
et **Ordre**.

1. **Nouveau statut** (ou **Modifier** sur une ligne).
2. Remplissez la **Clé** (lettres minuscules, chiffres et `_`, 2 à 32 caractères, commençant par une lettre ;
   non modifiable ensuite), le **Libellé (français)** (obligatoire), le **Libellé (anglais)** et l'**Ordre**
   d'affichage dans les listes.
3. Cochez **Renouveler automatiquement l'adhésion chaque année** si les membres de ce statut doivent être
   réinscrits automatiquement (voir [adhésions](./membres/details.md#adhésions)).
4. **Enregistrer**.

Un statut encore attribué à des membres ne peut pas être supprimé (« Ce statut est encore utilisé par des
membres. ») : changez d'abord le statut de ces membres, par exemple avec les
[actions groupées](./membres/taches.md#actions-groupées).

### Gérer les types de formation

**Administration** → **Formations**.

1. **Nouvelle formation** (ou **Modifier**).
2. Saisissez le **Nom** (96 caractères max), la **Validité (jours)** (0 à 3650 ; 0 : pas d'expiration),
   le **Site** (ou **Tous les sites**) et une **Description** facultative.
3. **Enregistrer**.

La liste indique « valable N jours » ou « sans expiration ». Supprimer un type de formation conserve les
validations déjà enregistrées. Les formations restent indicatives : elles ne bloquent aucune machine.
Pour valider une formation d'un membre, voir [mandats et formations](./membres/taches.md#mandats-et-formations).

### Modifier les informations légales

**Administration** → **Organisation**, permission `settings.organization.update`. Champs : **Nom de
l'association** (obligatoire), **Raison sociale**, **RNA**, **SIRET**, **Adresse**, **E-mail de contact**,
**Directeur ou directrice de la publication**, **Hébergeur**, **Adresse de l'hébergeur**,
**Téléphone de l'hébergeur**. Cliquez sur **Enregistrer** : les mentions légales et le pied de page du site
public sont mis à jour. Sans la permission, les champs sont en lecture seule.

### Gérer les sites

Même page, section **Sites**, permission `settings.site.manage`.

- **Ajouter un site** : **Identifiant** (minuscules, chiffres, `-` et `_` ; non modifiable ensuite, par
  exemple `paris`), **Nom** et **Adresse**, puis **Enregistrer**.
- **Modifier** : change le nom et l'adresse.
- **Supprimer** : retire le site de la liste.

:::warning
La suppression d'un site ne vérifie pas s'il est encore utilisé (membres, permissions limitées à ce site).
Vérifiez avant de supprimer.
:::

### Voir et révoquer toutes les clés

**Administration** → **Clés d'API**, permission élevée `authz.apikey.read`.

1. Activez le mode administrateur (menu utilisateur, ou bouton **Activer le mode administrateur** affiché
   sur la page).
2. Filtrez au besoin par **Type de propriétaire** (**Tous**, **Utilisateur**, **Projet**) ou par
   **Identifiant du propriétaire**.
3. Le tableau ajoute la colonne **Propriétaire** aux colonnes de [mes clés d'API](./profil/cles-api.md).
4. Avec `authz.apikey.revoke`, le bouton **Révoquer** désactive définitivement une clé active.

## Détails

- Les permissions d'administration sont normales (sauf les clés d'API, élevées, et le journal d'audit,
  sensible) : un responsable n'a pas besoin du mode administrateur pour gérer statuts, formations ou rôles.
- Chaque modification faite ici est enregistrée dans le [journal d'audit](./audit.md).
- Les permissions sont détaillées dans le [catalogue des permissions](./roles/details.md#catalogue-des-permissions).
