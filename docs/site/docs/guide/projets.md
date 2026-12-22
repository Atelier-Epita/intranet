---
title: Projets
sidebar_label: Projets
description: Créer et suivre un projet - statuts, besoins, produits, coûts, fichiers, membres et clés d'API.
---

# Projets

Un projet rassemble tout ce qui concerne une réalisation. La liste propose **Mes projets** ou **Tous** (ceux que vous
pouvez lire) et des filtres par statut, site et étiquette.

## Créer un projet

**Nouveau projet** : **Nom**, **Site** et, si besoin, description, étiquettes et client. Vous en devenez propriétaire, avec
le rôle **Responsable**. Si l'aperçu indique « Rôles en cours de création », l'intranet réessaie tout seul.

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

**Supprimer** demande de saisir le nom du projet ; il est effacé définitivement après 30 jours.

## Onglets

| Onglet | Contenu |
|---|---|
| **Besoins** | matériaux, outils ou produits à réunir : À prévoir, Demandé, Commandé, Disponible |
| **Produits** | pièces à fabriquer, quantité prévue et réalisée |
| **Coûts** | dépenses saisies à la main et sorties de stock du projet ; les achats de Finances ne sont pas encore inclus |
| **Trésorerie** | documents financiers du projet, selon vos droits |
| **Fichiers** | plans, photos, fichiers machine (`projects.file.write` pour envoyer) |
| **Événements** | créneaux liés ; choisissez le projet dans l'éditeur d'événement pour en ajouter |
| **Inventaire** | objets et consommables du projet |
| **Membres et rôles**, **Clés d'API** | voir ci-dessous |

Tout membre du projet peut modifier les besoins et les produits.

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
