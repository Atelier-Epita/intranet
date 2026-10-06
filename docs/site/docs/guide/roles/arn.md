---
title: Les ARN expliqués simplement
sidebar_label: ARN (identifiants de ressources)
description: Comprendre et écrire un identifiant de ressource (ARN) pour limiter une autorisation.
---

# Les ARN expliqués simplement

Un **ARN** est l'« adresse » d'une ressource de l'intranet, comme une adresse postale :
du plus large au plus précis.

```
atl : inventory : paris : item/01JABCDXYZ
 │       │         │        └── type et identifiant de la ressource
 │       │         └── site (ou * pour tous les sites)
 │       └── module (service)
 └── préfixe fixe
```

## Lire un ARN

| ARN | Se lit |
|---|---|
| `atl:inventory:paris:item/01JABCDXYZ` | l'objet 01JABCDXYZ de l'inventaire de Paris |
| `atl:inventory:paris:item/*` | **tous** les objets de l'inventaire de Paris |
| `atl:inventory:*:item/*` | tous les objets de l'inventaire, sur tous les sites |
| `atl:projects:paris:project/01JPROJET/*` | tout ce qui appartient au projet 01JPROJET |
| `atl:members:*:member/*` | tous les membres |

Le caractère `*` signifie « n'importe lequel ». Il n'est permis qu'à la place du site, ou à la fin.

## Écrire une autorisation

Une autorisation associe une permission à un ARN. Sauf au niveau projet, le module et le type de l'ARN
doivent correspondre à ceux de la permission (`inventory.item.*` → `atl:inventory:…:item/…`).
Quatre niveaux sont possibles :

| Niveau | Forme de l'ARN | Exemple |
|---|---|---|
| Association | `atl:<module>:*:<type>/*` | `inventory.item.read` sur `atl:inventory:*:item/*` |
| Site | `atl:<module>:<site>:<type>/*` | `inventory.item.update` sur `atl:inventory:strasbourg:item/*` |
| Projet | `atl:projects:<site>:project/<id>/*` | `inventory.item.update` sur `atl:projects:paris:project/01JPROJET/*` |
| Une ressource | `atl:<module>:<site>:<type>/<id>` | `events.event.update` sur `atl:events:paris:event/01JEVENT` |

Le niveau projet n'accepte que les permissions de projet. Une autorisation invalide est refusée à
l'enregistrement (`invalid_pattern`, `unknown_permission`, `project_permission_required`).

## Portée dans les formulaires

Dans l'intranet, vous n'avez pas à écrire l'ARN : l'éditeur de permissions (rôles, clés d'API) le construit
pour vous. Choisissez la **Permission**, puis la **Portée** :

| Portée | Champs à remplir | ARN produit |
|---|---|---|
| **Toute l'organisation** | — | `atl:<module>:*:<type>/*` |
| **Un site** | **Site** | `atl:<module>:<site>:<type>/*` |
| **Une ressource** | **Site** (ou **Tous les sites**) et **Identifiant de la ressource** | `atl:<module>:<site ou *>:<type>/<id>` |

L'ARN obtenu s'affiche sous le formulaire avant que vous cliquiez sur **Ajouter**. Dans la liste, chaque
permission indique sa portée (« Toute l'organisation », « site paris », « ressource 01J… ») et les badges
**Mode admin** (permission élevée) ou **Sensible**.

:::note Bientôt
Le niveau **projet** (`atl:projects:<site>:project/<id>/*`) ne se choisit pas encore à l'écran : il
arrivera avec le module Projets. Il reste disponible via l'API.
:::

## Exemples

- *« Les responsables de Strasbourg gèrent l'inventaire de Strasbourg »* :
  `inventory.item.update` sur `atl:inventory:strasbourg:item/*`.
- *« L'équipe du projet peut modifier les événements du projet »* :
  `events.event.update` sur `atl:projects:paris:project/01JPROJET/*`.
- *« Tout le monde peut lire les membres »* : `members.member.read` sur `atl:members:*:member/*`.
