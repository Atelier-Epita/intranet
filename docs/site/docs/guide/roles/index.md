---
title: Rôles et permissions
sidebar_label: Aperçu
description: Comprendre les permissions, gérer les rôles, le mode administrateur et le second facteur.
---

# Rôles et permissions

Tout est interdit par défaut. Un droit s'obtient par un **rôle** :

1. une **permission** est une action précise, comme `inventory.item.update` ;
2. un rôle associe des permissions à des **ressources** : toute l'association, un site, un projet ou un seul objet ;
3. le rôle est **attribué** à des personnes, dont les droits s'additionnent.

Un droit donné sur un site ou un projet vaut pour tout ce qu'il contient. Les rôles par défaut et la liste des
permissions sont dans les [détails](./details.md).

## Gérer les rôles

**Administration** → **Rôles** (`authz.role.read`). Toute modification demande le [second facteur](#second-facteur).

### Créer un rôle

1. **Nouveau rôle** : **Nom**, **Description** et, si besoin, **Rôle Keycloak associé** ; puis **Créer le rôle**.
2. Onglet **Permissions** → **Ajouter une permission** : cochez les permissions (**Maj** + clic pour une plage),
   choisissez leur **Portée**, puis **Ajouter**.
3. **Enregistrer les permissions**. **Annuler les changements** revient à la version enregistrée.

Pour retirer des permissions : cochez-les, **Retirer la sélection (N)**, puis enregistrez. L'onglet **Général** permet de
modifier ou de supprimer le rôle (saisissez son nom). Un rôle marqué **Système** ne peut pas être supprimé.

### Attribuer ou retirer un rôle

Onglet **Titulaires** du rôle, ou **Administration** → **Attributions** (`authz.role.assign`).

- **Attribuer le rôle** : cherchez les membres, cochez-les, puis **Attribuer à N membres**.
- Pour retirer : cochez les titulaires, puis **Retirer à N titulaires**.

### Ce que vous pouvez donner

Vous ne pouvez créer, modifier, supprimer, attribuer ou retirer un rôle que si vous avez **toutes** ses permissions, sur
une portée au moins aussi large. Le Bureau ne peut donc pas donner le rôle Trésorier. La même règle vaut pour les clés
d'API d'un projet.

Le rôle **Super-administrateur** a toutes les permissions : lui seul peut gérer tous les rôles. Donnez-le à une ou deux
personnes. Le premier est nommé dans Keycloak, avec le rôle `intranet-superadmin`.

### Donner toutes les permissions

Dans **Ajouter une permission**, **Toutes les permissions** (`*`) couvre tout l'intranet et **Tout : (module)**
(`finance.*`) couvre un module, sur toute l'organisation ou un site. Les permissions ajoutées par les prochaines versions
sont incluses. Il faut donc avoir soi-même une telle permission pour la donner : en pratique, être
super-administrateur.

### Rôles Keycloak

Avec un **Rôle Keycloak associé**, les personnes qui ont ce rôle dans Keycloak reçoivent automatiquement celui de
l'intranet. Ces attributions, marquées « Via Keycloak », se retirent dans Keycloak.

## Rôles de projet

Les responsables d'un projet gèrent ses rôles dans l'onglet **Membres et rôles** du [projet](../projets.md#membres-et-rôles).
Un rôle de projet ne contient que des permissions de projet, sur ce projet uniquement.

## Ressources (ARN)

Un ARN est l'adresse d'une ressource : `atl:<module>:<site>:<type>/<identifiant>`. `*` signifie « tous ».
L'éditeur de permissions l'écrit pour vous à partir de la **Portée** :

| Portée | ARN |
|---|---|
| **Toute l'organisation** | `atl:<module>:*:<type>/*` |
| **Un site** | `atl:<module>:<site>:<type>/*` |
| **Une ressource** | `atl:<module>:<site ou *>:<type>/<id>` |
| Un projet (rôles de projet) | `atl:projects:<site>:project/<id>/*` |

## Mode administrateur

Certaines permissions sont **élevées** : elles donnent accès à tout, même à ce qui ne vous concerne pas. Elles ne
comptent que si le **Mode administrateur** est activé dans le menu utilisateur.

- Il n'ajoute aucun droit : il active ceux que vos rôles vous donnent déjà.
- Un bandeau reste affiché tant qu'il est actif. Fermer l'onglet ou se déconnecter le désactive.
- Laissez-le désactivé au quotidien : vos listes restent courtes.

| Permission élevée | Permet |
|---|---|
| `authz.apikey.read`, `authz.apikey.revoke` | voir et révoquer toutes les clés d'API |
| `inventory.item.read_all` | voir tous les objets, supprimés compris |
| `borrowing.sheet.read_all` | voir et exporter toutes les fiches d'emprunt |
| `events.event.manage_all` | gérer tous les événements |
| `projects.project.read_all` | voir tous les projets |
| `finance.invoice.import`, `finance.payment.import` | importer des factures et des paiements |

## Second facteur

Certaines permissions sont **sensibles** : elles demandent de confirmer votre identité avec un
[second facteur](../profil/index.md#authentification-à-deux-facteurs).

1. La fenêtre **Valider votre identité** s'ouvre au moment de l'action.
2. Utilisez votre clé d'accès, ou saisissez le code de votre application TOTP.
3. La validation reste valable **15 minutes**. Après 5 échecs en 5 minutes, elle est bloquée temporairement.

| Domaine | Actions concernées |
|---|---|
| Rôles | créer, modifier, supprimer, attribuer |
| Membres | créer, importer, exporter, lancer ou annuler un départ, effacer |
| Organisation | modifier les mentions légales, les paramètres financiers, les sites |
| Banque | gérer les connexions bancaires |
| Discord | autoriser ou révoquer un serveur |
| Emprunts | lire l'identité et la pièce d'identité d'un emprunteur externe |
| Profil | ajouter un facteur supplémentaire, supprimer un facteur |

À part la pièce d'identité, **consulter** ne demande pas de second facteur : ni les finances, ni le journal d'audit, ni les
informations privées d'un membre. Les clés d'API ne peuvent jamais utiliser une permission sensible.
