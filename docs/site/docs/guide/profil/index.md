---
title: Mon profil
sidebar_label: Aperçu
description: Consulter et modifier son profil, télécharger ses données, voir son historique de connexion.
---

# Mon profil

Votre profil est créé lors de votre inscription (ou automatiquement à votre première connexion).
Il contient vos informations d'identité, vos coordonnées privées, vos pôles, vos sites et votre statut.

Ouvrez-le depuis le menu utilisateur (votre nom, en haut à droite) → **Mon profil** (`/app/profile`).
La page comporte cinq parties : votre profil, **Mes données**, **Notifications**, **Mes clés d'API** et
**Historique de connexion**.

## Consulter et modifier son profil

La page affiche **Nom**, **Nom d'usage**, **Adresse Workspace**, **Pronoms** et **Langue**. Vos
**Informations privées** (e-mail personnel, téléphone, date de naissance) sont masquées : cliquez sur
**Afficher** pour les voir.

Pour les changer : **Modifier**, corrigez les champs, puis **Enregistrer** (ou **Annuler**).

| Champ | Modifiable par vous |
|---|---|
| Nom d'usage, pronoms, langue | Oui |
| E-mail personnel, téléphone, date de naissance | Oui (données privées, chiffrées) |
| Avatar | Pas encore à l'écran (API uniquement) |
| Prénom, nom, pôles, sites | Non : demandez à un administrateur |
| Statut, mandats, formations | Non : gérés par les responsables |

La **Langue** du profil est distincte de la langue de l'interface, qui se change dans le menu
utilisateur (voir [démarrage rapide](../demarrage-rapide.md#changer-la-langue-et-le-thème)).

## Mes données

**Télécharger mes données** produit un fichier `my-data.json` avec tout ce qui vous concerne (RGPD).
Voir [mes données personnelles](./donnees-personnelles.md).

## Historique de connexion

Le tableau liste vos connexions, de la plus récente à la plus ancienne (20 par page) : **Date**,
**Résultat** (« Réussie » ou « Échouée »), **Adresse IP** et **Navigateur**. Une connexion que vous ne
reconnaissez pas ? Prévenez un administrateur.

## Ce que vous pouvez aussi consulter

- Vos adhésions, mandats et formations : sur votre fiche membre (menu **Membres**, si vous avez accès à la
  liste), onglets **Adhésions**, **Mandats** et **Formations**.

:::note Bientôt
La liste de **vos rôles** et de **vos permissions effectives** (et si le mode administrateur vous est
accessible) n'a pas encore d'écran : elle est disponible via l'API.
:::

## Aller plus loin

- [Notifications](./notifications.md) : choisir ce que vous recevez et où (intranet, e-mail, Discord, webhook).
- [Mes clés d'API](./cles-api.md) : accéder à l'intranet depuis un script ou une machine.
- [Mes données personnelles](./donnees-personnelles.md) : export, durée de conservation, effacement.
