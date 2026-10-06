---
title: Organisation de l'association
description: Sites, pôles, statuts et rôles tels qu'ils apparaissent dans l'intranet.
---

# Organisation de l'association

## Sites

L'association a plusieurs sites, quasi autonomes. Un seul intranet les sert tous.

| Identifiant | Nom |
|---|---|
| `paris` | Paris (Kremlin-Bicêtre) |
| `strasbourg` | Strasbourg |

Presque toutes les données (inventaire, événements, projets, comptes bancaires…) sont rattachées à un site.
Les permissions peuvent être limitées à un site : un responsable de Strasbourg peut gérer l'inventaire de
Strasbourg sans voir celui de Paris. Les administrateurs de l'association voient tous les sites.
Les sites sont gérés par les personnes ayant la permission `settings.site.manage`, dans
[Administration → Organisation](./administration.md#gérer-les-sites).

## Pôles

Les six pôles sont de simples **étiquettes** sur les membres : ils ne donnent aucun droit.

| Clé | Pôle |
|---|---|
| `tech` | Tech (infrastructure informatique, comptes, hébergement) |
| `velo` | Vélo (vélos et trottinettes) |
| `textile` | Textile (broderie, flocage) |
| `mecanique` | Mécanique (bois, CNC, découpe laser) |
| `impression_3d` | Impression 3D |
| `communication` | Communication |

## Statuts de membre

Les statuts sont personnalisables dans [Administration → Statuts](./administration.md#gérer-les-statuts)
(permission `members.status.manage`). Statuts créés par défaut :

| Clé | Libellé | Renouvellement automatique de l'adhésion |
|---|---|---|
| `actif` | Actif (statut par défaut) | Oui |
| `bureau` | Bureau | Oui |
| `honoraire` | Membre honoraire | Oui |
| `alumni` | Alumni | Non |
| `inactif` | Inactif | Non |

## Rôles par défaut

Les droits sont donnés par des **rôles** (voir [rôles et permissions](./roles/index.md)).
Rôles créés par défaut : Bureau, Trésorier, Coordinateur, Lab Manager, Membre, Invité
(détail dans [rôles : détails](./roles/details.md)).

## Informations légales

Le nom de l'association, son RNA, son SIRET, son adresse, le directeur de la publication et l'hébergeur
sont des paramètres de l'intranet, modifiables dans
[Administration → Organisation](./administration.md#modifier-les-informations-légales) (permission
`settings.organization.update`). Ils alimentent les mentions légales et le pied de page du site public.
