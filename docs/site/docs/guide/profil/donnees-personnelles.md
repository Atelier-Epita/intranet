---
title: Mes données personnelles
description: Données conservées, export RGPD, chiffrement et effacement.
---

# Mes données personnelles

## Ce que l'intranet conserve sur vous

- Identité et profil (prénom, nom, nom d'usage, pronoms, langue, avatar, pôles, sites, statut).
- Coordonnées privées (e-mail personnel, téléphone, date de naissance), **chiffrées** avec une clé propre à vous.
- Adhésions, mandats, formations, rôles et historique de connexion.
- Le journal d'audit contient vos actions, mais **uniquement des identifiants** (jamais votre nom ni vos
  coordonnées).

Les cookies utilisés sont strictement nécessaires (session, langue `lang`, thème `theme`) : il n'y a ni
traceur ni bandeau de consentement. Le mode administrateur n'utilise pas de cookie : il est mémorisé dans
l'onglet du navigateur.

## Exporter mes données

Sur la page **Mon profil**, section **Mes données**, cliquez sur **Télécharger mes données** (*exportMyData*) :
vous obtenez un fichier `mes-donnees.json` avec votre profil, vos adhésions, mandats, formations et
historique. Il ne contient **que** des données vous concernant, jamais celles d'autres personnes.

## Effacement

Quitter l'association ou supprimer son compte ne supprime pas l'appartenance passée : l'historique
d'adhésion est conservé sous un pseudonyme. Lors de l'effacement (15 jours après le départ, par défaut),
votre clé de chiffrement est détruite, vos données d'identité supprimées et vos accès retirés. Les données
partagées avec d'autres (projets communs, emprunts, factures) restent rattachées à « Ancien membre #xxxxxxxx ».
Détail : [départ et effacement](../membres/details.md#départ-et-effacement).

:::note Emprunts non rendus
Lorsque le module Emprunts sera disponible, l'identité (nom, date de naissance) d'une personne ayant encore
du matériel emprunté sera conservée jusqu'au règlement de l'emprunt (intérêt légitime de l'association).
:::
