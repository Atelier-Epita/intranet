---
title: Événements (en cours)
sidebar_label: Événements
description: Module événements et réservations — service en place, écrans internes en cours de développement.
---

# Événements

:::caution En cours de développement
Le service des événements est en place, mais l'intranet n'a pas encore d'écran pour créer ou gérer des
événements : le menu **Événements** de l'intranet affiche « Bientôt disponible ». Seules les pages publiques
fonctionnent déjà.
:::

## Disponible aujourd'hui

- **Page d'accueil** (sans connexion) : section « Prochains événements » avec les événements publics des
  5 prochains jours (aujourd'hui compris) et un lien « Voir plus d'événements ».
- **Page « Événements publics »** du site (menu « Événements », sans connexion) : les événements publics par
  semaine (7 jours), avec les boutons « Semaine précédente » / « Semaine suivante ». Chaque événement affiche
  ses horaires (ou « Toute la journée »), son lieu et, le cas échéant, le badge « Ouvert aux personnes
  extérieures ».

Les événements privés n'apparaissent jamais sur ces pages.

## Prévu dans l'intranet

Ces fonctions existent déjà côté serveur mais n'ont pas encore d'écran :

- **Tout membre peut créer un événement**, sans validation (le rôle par défaut *Membre* donne la permission
  `events.event.create`). Les chevauchements sont autorisés (une réunion et une réservation de machine peuvent
  avoir lieu en même temps).
- Un événement a un titre, une description, des dates (ou « toute la journée »), un site, un lieu libre,
  éventuellement des objets de l'inventaire (réservation de machine) et un projet. Réserver une machine ne
  change pas son état dans l'inventaire.
- **Visibilité** : *public* (affiché sur la page d'accueil et la page Événements, sans connexion) ou *privé*
  (visible par son créateur et par les personnes ayant la permission `events.event.read_private`). Un
  événement est privé par défaut.
- Le créateur peut modifier ou supprimer son événement ; les autres ont besoin des permissions
  `events.event.update` / `events.event.delete`.
- Indicateur « ouvert aux personnes extérieures ». Pas d'inscription, de jauge ni d'invitation.
- **Récurrence** (tous les mardis, etc.) avec exceptions.
- **Calendriers** : calendrier Google public de l'association mis à jour automatiquement, flux ICS public, et
  flux ICS **personnel** (révocable, un seul par personne) incluant les événements privés que vous pouvez voir.
  Le lien du flux personnel ne s'affiche qu'une fois, à sa création ; en créer un nouveau désactive l'ancien.

Permissions déjà déclarées : voir `events.*` dans le [catalogue](../roles/details.md#catalogue-des-permissions).
