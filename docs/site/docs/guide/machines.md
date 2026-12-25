---
title: Machines
sidebar_label: Machines
description: Enregistrer les machines, suivre les impressions 3D, imprimer des étiquettes et saisir les travaux.
---

# Machines

Menu **Machines** : étiqueteuses, imprimantes 3D, découpeuses, brodeuses et Raspberry Pi de chaque site.

| Statut | Signification |
|---|---|
| **En ligne** | contact il y a moins de 2 minutes |
| **Hors ligne** | aucun contact récent |
| **En erreur** | l'agent ou l'imprimante signale une erreur |
| **Désactivée** | mise hors service ; son agent est refusé |

## Enregistrer une machine

1. **Enregistrer une machine** (`devices.device.create`) : type, nom, site, emplacement, modèle.
2. Copiez la clé d'API affichée **une seule fois** : elle ne sert qu'à l'agent de la machine.
3. Installez l'agent sur le Raspberry Pi : voir la [documentation technique](/dev/services/devices#raspberry-pi-agent).

**Renouveler la clé** remplace la clé ; **Supprimer** révoque la machine et annule ses tâches.

## Imprimantes 3D

- **Réglages** Moonraker : adresse, clé, bobine de l'inventaire et poids au mètre. L'état est relu toutes les
  30 secondes, ou avec **Synchroniser**.
- Onglet **Impressions** → **Attribuer** : indiquez la personne ou le projet (`devices.job.submit`). Cochez le
  déstockage du filament pour le retirer de l'inventaire. S'il échoue, **Relancer le déstockage** : il faut pouvoir
  modifier le stock. Changer l'attribution faite à une autre personne demande `devices.device.update`.

## Découpeuses et brodeuses

L'onglet **Bibliothèque** contient les motifs de la machine. Après usage, **Saisir un travail** : projet, fichier, notes et
consommables, qui sont retirés du stock.

## File d'étiquettes

Une étiquette demandée depuis l'inventaire ou la production d'un projet part vers une étiqueteuse en ligne du site, ou attend.
**File d'étiquettes** permet d'annuler une impression en attente et de relancer un échec.

:::note
Le pilote d'impression de l'agent est encore simulé : il écrit l'étiquette dans un fichier. En attendant, utilisez
**Télécharger le SVG** sur la fiche de l'objet.
:::
