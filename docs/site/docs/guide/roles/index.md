---
title: Rôles et permissions — aperçu
sidebar_label: Aperçu
description: Comment l'intranet décide qui peut faire quoi, sur quelles ressources.
---

# Rôles et permissions : aperçu

L'intranet suit un modèle proche de celui des grands fournisseurs cloud (« IAM ») : **tout est interdit par
défaut**, et chaque droit est donné explicitement.

## Les quatre notions

```mermaid
flowchart LR
  P[Permission<br/>ex. inventory.item.update] --> G[Autorisation<br/>permission + ressources]
  R[Ressources<br/>ex. tout l'inventaire de Paris] --> G
  G --> Ro[Rôle<br/>ex. Lab Manager]
  Ro --> U[Personnes et clés d'API]
```

1. **Permission** : une action précise, nommée `<module>.<objet>.<action>`, par exemple
   `inventory.item.update` (modifier un objet de l'inventaire). La liste est fixe : c'est le
   [catalogue des permissions](./details.md#catalogue-des-permissions).
2. **Ressources** : *sur quoi* s'applique la permission, décrit par un identifiant de ressource
   ([ARN](./arn.md)) : toute l'association, un site, un projet ou un seul objet.
3. **Rôle** : un ensemble nommé d'autorisations (permission + ressources). Les rôles sont créés librement.
4. **Attribution** : un rôle est attribué à des personnes ou à des [clés d'API](../profil/cles-api.md).

Une personne peut avoir plusieurs rôles : ses droits sont la **somme** de ses rôles. Il n'existe pas
d'interdiction explicite (« deny ») : pour retirer un droit, on retire l'autorisation ou le rôle.

## Hiérarchie : un droit « descend »

```mermaid
flowchart TD
  O[Association] --> S1[Site Paris]
  O --> S2[Site Strasbourg]
  S1 --> C1[Inventaire de Paris]
  C1 --> I1[Perceuse 01J…]
  S1 --> PR[Projet 01J…]
  PR --> PRR[Ressources du projet]
```

Un droit donné sur un nœud vaut pour tout ce qui est en dessous : un droit sur le site Paris couvre tous les
objets de Paris ; un droit sur un projet couvre les ressources de ce projet.

## Rôles globaux et rôles de projet

- **Rôles globaux** : définis pour l'association (ou un site). Ils peuvent être reliés à un rôle Keycloak.
- **Rôles de projet** : créés par les responsables d'un projet, ils ne peuvent contenir que des permissions
  « de projet » et uniquement sur **ce** projet. Un projet ne peut jamais obtenir de droit global
  (trésorerie, membres, rôles…).

## Deux protections supplémentaires

- Certaines permissions sont **élevées** : elles ne s'appliquent qu'en [mode administrateur](./mode-admin.md).
- Certaines permissions sont **sensibles** : elles exigent une [validation récente par second facteur](./mode-admin.md#validation-par-second-facteur).

## Pour aller plus loin

- [Tâches courantes](./taches.md) · [Les ARN expliqués simplement](./arn.md) ·
  [Mode administrateur et second facteur](./mode-admin.md) · [Détails et rôles par défaut](./details.md)
