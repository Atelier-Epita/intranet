---
title: Rôles par défaut et permissions
sidebar_label: Rôles par défaut et permissions
description: Contenu des rôles par défaut et catalogue complet des permissions.
---

# Rôles par défaut et permissions

## Rôles par défaut

Créés à l'installation pour toute l'association, puis modifiables. Ils ne peuvent pas être supprimés.

| Rôle | Rôle Keycloak | Contenu |
|---|---|---|
| **Super-administrateur** | `intranet-superadmin` | tout (`*`), y compris les permissions à venir ; seul à pouvoir gérer tous les rôles |
| **Bureau** | `intranet-admin` | tout, sauf `finance.account.manage`, `finance.export.run` et `finance.journal.close` |
| **Trésorier** | `intranet-treasurer` | tout `finance.*` et `sales.*`, production, réservation de stock, lecture de l'inventaire avec ses coûts, des membres et des projets |
| **Coordinateur** | — | événements (gestion complète), projets (lecture, modification, `read_all`), annonces ; lecture des membres, de l'inventaire, des emprunts, des ventes et de la production |
| **Lab Manager** | — | tout `inventory.*` et `devices.*` ; `borrowing.*` sauf `borrowing.identity.read` ; validation des formations ; lecture des membres et du catalogue ; production (tâches, étiquettes, échecs) |
| **Membre** | — | créer événements, projets et fiches d'emprunt ; lire membres, inventaire et machines ; signaler et traiter un incident ; demander un achat ; soumettre une note de frais ; envoyer une tâche à une machine |
| **Invité** | — | lire les événements publics, l'inventaire et les emplacements |

L'intranet peut aussi donner un rôle par défaut à toute personne connectée. Ce rôle n'apparaît pas dans les
attributions.

Chaque projet reçoit deux rôles : **Responsable** (toutes les permissions de projet) et **Participant**
([détail](../projets.md#membres-et-rôles)).

Une mise à jour de l'intranet ne change pas le contenu des rôles existants : une nouvelle permission, comme
`projects.preset.manage`, est à leur ajouter à la main par un super-administrateur, qui la reçoit automatiquement.

## Catalogue des permissions

- **P** : permission de projet, qui peut aussi être donnée par un rôle de projet.
- **É** : élevée, active seulement en [mode administrateur](./index.md#mode-administrateur).
- **S** : sensible, avec [second facteur](./index.md#second-facteur).

### Rôles, membres et organisation

| Permission | Type |
|---|---|
| `authz.role.read` | |
| `authz.role.create`, `.update`, `.delete`, `.assign` | S |
| `authz.apikey.read`, `.revoke` | É |
| `authz.login.read` | |
| `members.member.read`, `.update`, `.read_private` | |
| `members.member.create`, `.delete`, `.export`, `.force_delete` | S |
| `members.status.manage` | |
| `members.training.manage`, `.validate` | |
| `members.document.manage` | |
| `settings.organization.update`, `settings.site.manage` | S |
| `audit.record.read` | |

### Inventaire et emprunts

| Permission | Type |
|---|---|
| `inventory.item.read`, `.read_cost`, `.create`, `.update`, `.delete` | P |
| `inventory.item.read_all` | É |
| `inventory.location.read`, `.create`, `.update`, `.delete` | |
| `inventory.stock.adjust`, `.reserve` | P |
| `inventory.maintenance.manage` | |
| `inventory.issue.report` | P |
| `inventory.issue.handle` | |
| `inventory.label.print` | P |
| `borrowing.sheet.read`, `.create`, `.update`, `.delete`, `.approve` | |
| `borrowing.sheet.read_all` | É |
| `borrowing.person.manage` | |
| `borrowing.identity.read` | second facteur exigé à la lecture |

### Événements et projets

| Permission | Type |
|---|---|
| `events.event.read`, `.create`, `.update`, `.delete`, `.read_private` | P |
| `events.event.manage_all` | É |
| `events.calendar.manage` | |
| `projects.project.read`, `.create`, `.update`, `.delete`, `.manage_roles` | P |
| `projects.project.read_all` | É |
| `projects.apikey.manage`, `projects.file.read`, `projects.file.write` | P |
| `projects.item.read`, `.update`, `.update_task`, `.report_failure`, `.print` | P |
| `projects.preset.manage` | |

### Finances et ventes

| Permission | Type |
|---|---|
| `finance.customer.*`, `finance.supplier.*` (`read`, `create`, `update`, `delete`) | |
| `finance.quote.read`, `.create`, `.update`, `.delete` | P |
| `finance.invoice.read`, `.create`, `.update`, `.delete` | P |
| `finance.invoice.issue` | |
| `finance.invoice.import`, `finance.payment.import` | É |
| `finance.payment.read` | P |
| `finance.payment.record`, `.confirm` | |
| `finance.purchase.request`, `.read` | P |
| `finance.purchase.approve` | |
| `finance.received_invoice.read`, `.process` | |
| `finance.expense.submit`, `.approve` | |
| `finance.budget.manage`, `finance.account.read`, `finance.export.run` | |
| `finance.account.manage`, `finance.journal.close`, `finance.template.manage` | S |
| `sales.product.*`, `sales.asset.*`, `sales.promotion.*` (`read`, `create`, `update`, `delete`) | |
| `sales.order.read`, `.create`, `.update`, `.delete`, `.confirm`, `.cancel` | |
| `sales.dashboard.read` | |

### Machines, notifications et Discord

| Permission | Type |
|---|---|
| `devices.device.read`, `.create`, `.update`, `.delete` | |
| `devices.job.submit`, `devices.file.manage` | P |
| `notifications.webhook.manage`, `notifications.broadcast.send` | |
| `discord.guild.read`, `.update` | |
| `discord.guild.authorize` | S |

Pour confier un seul serveur Discord, donnez `discord.guild.read` et `.update` sur `atl:discord:*:guild/<identifiant>`.
