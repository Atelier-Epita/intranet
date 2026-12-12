---
title: Rôles — détails
sidebar_label: Détails et rôles par défaut
description: Rôles par défaut, rôle implicite, catalogue complet des permissions et règles de décision.
---

# Rôles : détails

## Rôles par défaut

Créés au premier démarrage (puis jamais écrasés), ils ne peuvent pas être supprimés. Leurs autorisations
s'appliquent à toute l'association (tous les sites).

| Rôle | Rôle Keycloak | Contenu |
|---|---|---|
| **Bureau** | `intranet-admin` | Toutes les permissions sauf `finance.account.manage` et `finance.export.run` |
| **Trésorier** | `intranet-treasurer` | Toutes les permissions `finance.*`, plus `members.member.read` et `projects.project.read` |
| **Coordinateur** | — | Événements (lecture, privés, création, modification, suppression, `manage_all`, calendrier), projets (lecture, modification, `read_all`), lecture des membres, de l'inventaire et des emprunts, envoi d'annonces |
| **Lab Manager** | — | Toutes les permissions `inventory.*` et `devices.*`, les permissions `borrowing.*` non sensibles, lecture des membres, validation des formations |
| **Membre** | — | Lire et créer des événements (y compris privés), lire et créer des projets, créer une fiche d'emprunt, lire l'inventaire et les emplacements, signaler un problème, soumettre une note de frais, demander un achat, lire les membres, lire les machines, soumettre un travail machine |
| **Invité** | — | Lire les événements (hors événements privés), l'inventaire et les emplacements |

## Rôle implicite

L'intranet peut être configuré pour que **tout utilisateur connecté** détienne implicitement un rôle
(variable `DEFAULT_ROLE_FOR_USERS`, par exemple `Membre` dans l'environnement local). Ce rôle n'apparaît pas
dans les attributions : il s'ajoute automatiquement aux rôles de chacun.

## Comment une décision est prise

1. La permission doit exister dans le catalogue, sinon la demande est refusée.
2. L'intranet cherche une autorisation couvrant la ressource (ou l'un de ses parents : site, projet).
3. Pour une **clé d'API personnelle**, la clé **et** son propriétaire doivent tous deux avoir le droit.
4. Si la permission est **élevée**, le mode administrateur doit être actif (`admin_mode_required`).
5. Si elle est **sensible**, une validation par second facteur de moins de 15 minutes est nécessaire
   (`step_up_required`).

Tout ce qui n'est pas explicitement autorisé est refusé.

## Catalogue des permissions

Portée *projet* : la permission peut aussi être donnée par un rôle de projet, sur son projet.
Les permissions des modules dont les écrans ne sont pas encore disponibles (inventaire, emprunts, événements,
projets, finances, machines, notifications) sont déjà déclarées ; celles de l'inventaire et des événements sont
déjà appliquées par l'API.

| Permission | Portée | Élevée | Sensible |
|---|---|---|---|
| `authz.role.read` | globale |  |  |
| `authz.role.create` | globale |  |  |
| `authz.role.update` | globale |  |  |
| `authz.role.delete` | globale |  |  |
| `authz.role.assign` | globale |  |  |
| `authz.apikey.read` | globale | oui |  |
| `authz.apikey.revoke` | globale | oui |  |
| `authz.login.read` | globale |  | oui |
| `members.member.read` | globale |  |  |
| `members.member.create` | globale |  |  |
| `members.member.update` | globale |  |  |
| `members.member.delete` | globale |  |  |
| `members.member.read_private` | globale |  | oui |
| `members.member.export` | globale |  | oui |
| `members.member.force_delete` | globale |  | oui |
| `members.status.manage` | globale |  |  |
| `members.training.manage` | globale |  |  |
| `members.training.validate` | globale |  |  |
| `audit.record.read` | globale |  | oui |
| `settings.organization.update` | globale |  |  |
| `settings.site.manage` | globale |  |  |
| `inventory.item.read` | projet |  |  |
| `inventory.item.create` | projet |  |  |
| `inventory.item.update` | projet |  |  |
| `inventory.item.delete` | projet |  |  |
| `inventory.location.read` | globale |  |  |
| `inventory.location.create` | globale |  |  |
| `inventory.location.update` | globale |  |  |
| `inventory.location.delete` | globale |  |  |
| `inventory.item.read_all` | globale | oui |  |
| `inventory.stock.adjust` | projet |  |  |
| `inventory.stock.reserve` | projet |  |  |
| `inventory.maintenance.manage` | globale |  |  |
| `inventory.issue.report` | projet |  |  |
| `inventory.issue.handle` | globale |  |  |
| `inventory.label.print` | projet |  |  |
| `borrowing.sheet.read` | globale |  |  |
| `borrowing.sheet.create` | globale |  |  |
| `borrowing.sheet.update` | globale |  |  |
| `borrowing.sheet.delete` | globale |  |  |
| `borrowing.sheet.approve` | globale |  |  |
| `borrowing.sheet.read_all` | globale | oui |  |
| `borrowing.identity.read` | globale |  | oui |
| `borrowing.person.manage` | globale |  |  |
| `events.event.read` | projet |  |  |
| `events.event.create` | projet |  |  |
| `events.event.update` | projet |  |  |
| `events.event.delete` | projet |  |  |
| `events.event.read_private` | projet |  |  |
| `events.event.manage_all` | globale | oui |  |
| `events.calendar.manage` | globale |  |  |
| `projects.project.read` | projet |  |  |
| `projects.project.create` | projet |  |  |
| `projects.project.update` | projet |  |  |
| `projects.project.delete` | projet |  |  |
| `projects.project.read_all` | globale | oui |  |
| `projects.project.manage_roles` | projet |  |  |
| `projects.apikey.manage` | projet |  |  |
| `projects.file.read` | projet |  |  |
| `projects.file.write` | projet |  |  |
| `finance.customer.read` | globale |  |  |
| `finance.customer.create` | globale |  |  |
| `finance.customer.update` | globale |  |  |
| `finance.customer.delete` | globale |  |  |
| `finance.supplier.read` | globale |  |  |
| `finance.supplier.create` | globale |  |  |
| `finance.supplier.update` | globale |  |  |
| `finance.supplier.delete` | globale |  |  |
| `finance.quote.read` | projet |  |  |
| `finance.quote.create` | projet |  |  |
| `finance.quote.update` | projet |  |  |
| `finance.quote.delete` | projet |  |  |
| `finance.invoice.read` | projet |  |  |
| `finance.invoice.create` | projet |  |  |
| `finance.invoice.update` | projet |  |  |
| `finance.invoice.delete` | projet |  |  |
| `finance.invoice.issue` | globale |  | oui |
| `finance.invoice.import` | globale | oui |  |
| `finance.payment.read` | projet |  |  |
| `finance.payment.record` | globale |  | oui |
| `finance.payment.import` | globale | oui |  |
| `finance.payment.confirm` | globale |  | oui |
| `finance.purchase.request` | projet |  |  |
| `finance.purchase.read` | projet |  |  |
| `finance.purchase.approve` | globale |  | oui |
| `finance.expense.submit` | globale |  |  |
| `finance.expense.approve` | globale |  | oui |
| `finance.budget.manage` | globale |  | oui |
| `finance.account.read` | globale |  | oui |
| `finance.account.manage` | globale |  | oui |
| `finance.export.run` | globale |  | oui |
| `devices.device.read` | globale |  |  |
| `devices.device.create` | globale |  |  |
| `devices.device.update` | globale |  |  |
| `devices.device.delete` | globale |  |  |
| `devices.job.submit` | projet |  |  |
| `devices.file.manage` | projet |  |  |
| `notifications.webhook.manage` | globale |  |  |
| `notifications.broadcast.send` | globale |  |  |
