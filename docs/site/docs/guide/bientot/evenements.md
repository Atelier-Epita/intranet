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

Les événements privés n'y apparaissent pas, sauf ceux marqués « afficher comme réservé » : seul le créneau
apparaît, avec le titre « Réservé », sans description.

## Prévu dans l'intranet

Ces fonctions existent déjà côté serveur mais n'ont pas encore d'écran :

- **Tout membre peut créer un événement**, sans validation (le rôle par défaut *Membre* donne la permission
  `events.event.create`). Les chevauchements sont autorisés (une réunion et une réservation de machine peuvent
  avoir lieu en même temps).
- Un événement a un titre, une description, des dates (ou « toute la journée »), un site, un lieu libre,
  éventuellement des objets de l'inventaire (réservation de machine) et un projet. Réserver une machine ne
  change pas son état dans l'inventaire.
- **Visibilité** : *public* (affiché sur la page d'accueil et la page Événements, sans connexion) ou *privé*.
  Un événement est privé par défaut. Être connecté ne suffit pas pour voir un événement privé : il faut en être
  le créateur, pouvoir le gérer (`events.event.update`, ou `events.event.manage_all` en mode admin) ou être
  **invité**. On peut inviter des membres précis, des rôles (y compris des rôles de projet) ou, en cochant
  l'option correspondante, toutes les personnes ayant `events.event.read_private` sur le site ou le projet.
  Tout créateur d'événement peut chercher les membres à inviter et choisir parmi les rôles, sans droit de
  consultation de l'annuaire ou des rôles : seuls le nom affiché des membres et le nom des rôles sont
  visibles. Les rôles d'un projet ne sont proposés que si vous pouvez consulter ce projet.
- **Afficher comme réservé** : pour un événement privé, les personnes qui ne le voient pas voient tout de même
  le créneau, le lieu et les machines comme « Réservé », sans titre ni description (aussi sur le planning
  public et dans les flux ICS). Sans cette option, l'événement leur est invisible.
- Le créateur peut modifier ou supprimer son événement ; les autres ont besoin des permissions
  `events.event.update` / `events.event.delete`.
- Indicateur « ouvert aux personnes extérieures ». Pas d'inscription ni de jauge ; les invitations ne
  servent qu'à la visibilité (pas de notification ni de réponse).
- **Récurrence** (tous les mardis, etc.) avec exceptions.
- **Calendriers** : calendrier Google public de l'association mis à jour automatiquement, flux ICS public, et
  flux ICS **personnel** (révocable, un seul par personne) incluant les événements privés que vous pouvez voir
  (les invitations par rôle comprises). Les événements « réservés » ne sont pas envoyés au calendrier Google.
  Le lien du flux personnel ne s'affiche qu'une fois, à sa création ; en créer un nouveau désactive l'ancien.

Permissions déjà déclarées : voir `events.*` dans le [catalogue](../roles/details.md#catalogue-des-permissions).
