---
title: Événements
sidebar_label: Événements
description: Planning, éditeur d'événement, visibilité, récurrence et agenda personnel.
---

# Événements

Le **Planning** s'affiche par mois, semaine, jour ou liste, avec les filtres **Site**, **Projet** et **Mes événements**.

## Créer un événement

Cliquez sur **Nouvel événement** ou sur un créneau du calendrier, puis renseignez :

| Champ | À savoir |
|---|---|
| **Début**, **Fin**, **Toute la journée** | 92 jours au plus ; les chevauchements sont autorisés |
| **Site**, **Lieu**, **Projet** | facultatifs |
| **Objets et machines réservés** | indicatif : le statut des objets ne change pas |
| **Ouvert aux personnes extérieures** | simple indication ; il n'y a pas d'inscription |
| **Récurrence** | jour, semaine, mois ou règle personnalisée, avec fin et exceptions |
| **Visibilité** | voir ci-dessous |

Aucune validation n'est nécessaire. Le créateur modifie ou supprime son événement ; les autres ont besoin de
`events.event.update` ou `.delete`. Pour une série, choisissez **Supprimer cette occurrence** ou **Supprimer la série**.

## Visibilité

- **Public** : visible sans connexion sur le site, dans le calendrier Google de l'association et sur les serveurs Discord
  synchronisés.
- **Privé** : visible par vous, les gestionnaires et les personnes invitées (membres, rôles, rôles du projet, ou tous les
  détenteurs de la lecture privée). Une invitation n'envoie pas de notification.
- **Afficher comme réservé** : les autres voient le créneau « Réservé », avec le lieu mais sans titre ni description.

## Agenda personnel

**Mon agenda (ICS)**, ou **Mon profil** → **Mon agenda personnel**, crée une adresse à ajouter à Google Agenda, Apple
Calendrier ou Thunderbird. Elle contient tous les événements que vous pouvez voir.

1. **Créer mon flux**, puis copiez l'adresse : elle n'est affichée **qu'une seule fois**.
2. Suivez **Comment s'abonner ?** pour votre application.

Ne partagez pas cette adresse. **Régénérer l'adresse** remplace l'ancienne ; **Révoquer** la désactive.

Pour les seuls événements publics, utilisez **S'abonner au calendrier** sur la page publique **Événements**.
