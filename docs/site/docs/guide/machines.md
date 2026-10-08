---
title: Machines
sidebar_label: Machines
description: Enregistrer les machines, connecter un agent, imprimer des étiquettes, suivre les impressions 3D et tenir le journal des découpes et broderies.
---

# Machines

Le menu **Machines** (`/app/devices`) regroupe les appareils de chaque site : étiqueteuses, imprimantes 3D,
découpeuses (Cricut), brodeuses, Raspberry Pi et autres. Les boutons n'apparaissent que si vous avez le droit
correspondant. Les noms d'opérations de l'[API Devices](/dev/api/devices) sont indiqués entre parenthèses.

## Liste des machines

La liste affiche les machines des sites que vous pouvez voir (*listDevices*), filtrables par **site**, **type** et
**état** :

- **En ligne** : l'appareil (ou son agent) a donné signe de vie il y a moins de 2 minutes ;
- **Hors ligne** : aucun contact récent ;
- **Erreur** : l'agent ou l'imprimante signale une erreur ;
- **Désactivée** : mise hors service par un responsable ; son agent est refusé.

## Enregistrer une machine

**Nouvelle machine** (permission `devices.device.create` sur le site) : type, nom, site, emplacement et modèle
(*registerDevice*). Une **clé d'API de l'appareil** s'affiche **une seule fois** : copiez-la aussitôt. Elle ne
sert qu'à l'agent de la machine (elle est refusée partout ailleurs) et n'a aucun autre droit.

Sur la fiche, **Régénérer la clé** en crée une nouvelle (l'ancienne cesse de fonctionner) et **Supprimer** révoque
toutes les clés et annule les travaux en attente.

## Connecter un agent (Raspberry Pi, étiqueteuse)

Les étiqueteuses, Raspberry Pi et autres appareils exécutent un petit programme, l'agent `devices-agent`, qui
contacte l'intranet toutes les 30 secondes et récupère ses travaux. L'écran d'enregistrement rappelle les variables
à renseigner (`DEVICES_API_URL`, `DEVICES_API_KEY`…) ; l'installation détaillée (service systemd) est décrite dans
la [documentation développeur](/dev/services/devices#raspberry-pi-agent). Le pilote d'impression est pour l'instant
**simulé** : il écrit les travaux dans un fichier au lieu d'imprimer.

## Étiquettes

Le bouton **Imprimer l'étiquette** d'un objet d'inventaire crée un travail d'impression envoyé à une étiqueteuse en
ligne du site (à tour de rôle). Si aucune n'est en ligne, le travail attend. La page **File d'impression**
(`/app/devices/labels`) affiche les travaux, permet d'**annuler** ceux en attente et de **relancer** ceux en échec
(*cancelJob*, *retryJob*).

## Imprimantes 3D

Renseignez les **réglages Moonraker** (adresse de Mainsail/Moonraker, clé d'API Moonraker, bobine de filament de
l'inventaire et poids au mètre). La clé Moonraker n'est jamais réaffichée : laissez le champ vide pour la conserver.
L'intranet interroge l'imprimante toutes les 30 secondes (état, températures, progression, historique) ;
**Synchroniser** le fait immédiatement.

Mainsail ne sait pas qui imprime : chaque impression s'**attribue** à une personne et/ou un projet
(*attributePrint*, permission `devices.job.submit`). Cochez **Déstocker le filament** pour retirer de l'inventaire
la longueur consommée (convertie en grammes si la bobine est suivie au poids). Le déstockage n'a lieu qu'une fois ;
s'il échoue (droit `inventory.stock.adjust` manquant, stock insuffisant), **Relancer le déstockage** le refait.

## Découpeuses et brodeuses

La fiche affiche la **bibliothèque de fichiers** de la machine (SVG, DST, PES…) et ceux du projet choisi. Après une
découpe ou une broderie, **Consigner un travail** enregistre le projet, le fichier, des notes et les consommables
utilisés (vinyle, fil…), qui sont déstockés de l'inventaire (*logJob*).

La connexion directe de la brodeuse à l'intranet (bibliothèque limitée aux motifs du projet en cours) est à l'étude.

## Raspberry Pi

Un Raspberry Pi peut recevoir des **travaux génériques** (un contenu JSON libre) que son agent exécute
(*submitJob*). Aucun usage précis n'est encore défini.
