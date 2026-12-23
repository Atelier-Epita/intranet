---
title: Membres
sidebar_label: Membres
description: Créer, modifier, importer, exporter et faire partir des membres ; adhésions, mandats et formations.
---

# Membres

Menu **Membres**. Chaque membre a un compte Google Workspace (`prenom.nom@…`), un compte de connexion, un profil, un
statut, une adhésion par année scolaire et, éventuellement, des mandats et des formations. Votre propre fiche se gère
dans [Mon profil](../profil/index.md).

## Trouver un membre

La recherche porte sur le nom et l'adresse Workspace. Filtres : **Statut**, **Pôle**, **Site** et **Inclure les
départs** (permission de suppression). La fiche a cinq onglets : **Profil**, **Historique**, **Mandats**,
**Formations**, **Adhésions**.

**Informations privées** (e-mail personnel, téléphone, date de naissance) : **Afficher** demande la permission
`members.member.read_private` ; chaque consultation est auditée.

## Créer un membre

1. **Nouveau membre**, puis au minimum **Prénom** et **Nom**. Validez avec votre second facteur si demandé.
2. L'intranet crée le compte Google, le compte de connexion et l'adhésion de l'année.
3. Transmettez le **Mot de passe Workspace initial**, affiché **une seule fois**, puis cliquez sur
   **J'ai noté le mot de passe**. Le membre le changera à sa première connexion.

En cas de panne de Google ou de Keycloak, l'écran indique l'étape en échec et propose **Relancer la création**.

## Modifier un membre

Onglet **Profil** :

- **Modifier** : identité, pôles, sites. Affichez d'abord les informations privées pour pouvoir les changer.
- **Changer le statut** : choisissez le statut, puis **Appliquer**.
- **Redemander le formulaire d'accueil** : il s'affichera à la prochaine visite du membre.

Onglets **Mandats** (poste, début, fin) et **Formations** (valider, révoquer). L'échéance d'une formation dépend de son
type. Les formations sont indicatives : elles ne bloquent aucune machine.

## Actions groupées

Cochez des membres (200 au maximum), puis **Changer le statut**, **Définir les pôles**, **Définir les sites**,
**Lancer le départ** ou **Restaurer**. Pôles et sites **remplacent** les valeurs existantes. Les échecs sont listés
membre par membre.

## Importer et exporter

- **Importer (CSV)** : choisissez le fichier, **Vérifier le fichier**, puis **Importer N membres**. Rien n'est créé
  tant qu'une ligne est en erreur. Voir le [format](../import-csv.md#membres).
- **Exporter (CSV)** : reprend la recherche et les filtres en cours.

## Adhésions

Une adhésion couvre une année scolaire, de septembre à août. Elle est renouvelée automatiquement pour les
[statuts](../administration.md#statuts) qui le prévoient. Il n'y a pas de cotisation.

## Départ et effacement

La section **Départ** est en bas de l'onglet **Profil**.

| Étape | Effet |
|---|---|
| **Lancer le départ** | comptes suspendus, effacement programmé dans 15 jours |
| **Annuler le départ** | avant l'échéance : comptes réactivés |
| **Effacer immédiatement** | irréversible ; il faut saisir le nom du membre |

À l'effacement, les données d'identité, les accès (rôles, clés d'API) et les documents signés sont supprimés. Les adhésions et les
documents partagés restent, sous le nom « Ancien membre #… ». Le compte Google suspendu se supprime à la main dans la
console Google.

## Permissions

| Permission | Permet | Second facteur |
|---|---|---|
| `members.member.read` | voir les membres, hors données privées | |
| `members.member.read_private` | voir les informations privées | |
| `members.member.create` | créer, importer, relancer une création | oui |
| `members.member.update` | modifier profil, statut et mandats | |
| `members.member.delete` | lancer ou annuler un départ, voir les départs | oui, pour agir |
| `members.member.export` | exporter en CSV | oui |
| `members.member.force_delete` | effacer immédiatement | oui |
| `members.training.validate` | valider ou révoquer une formation | |

Ces permissions peuvent être limitées à un site.
