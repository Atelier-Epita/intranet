---
title: Mode administrateur et validation par second facteur
sidebar_label: Mode admin et second facteur
description: Permissions élevées, mode administrateur et validation renforcée par clé d'accès ou application TOTP.
---

# Mode administrateur et validation par second facteur

## Mode administrateur

Les comptes administrateurs servent aussi au quotidien, comme des comptes normaux. Pour éviter de noyer
un administrateur sous des centaines de projets qui ne le concernent pas, certaines permissions sont
**élevées** : elles ne comptent que lorsque le **mode administrateur** est activé.

- L'interrupteur **Mode administrateur** est dans le menu utilisateur ; il n'apparaît que si vous détenez au
  moins une permission élevée. Activé, un bandeau **Mode administrateur activé** s'affiche en haut de page et
  les listes affichées sont rechargées.
- Il est mémorisé pour l'onglet du navigateur seulement : fermer l'onglet ou se déconnecter le désactive.
- Le mode administrateur **ne donne aucun droit supplémentaire** : il active seulement les permissions élevées
  que vos rôles vous donnent déjà.
- Les menus d'administration (gestion des membres, rôles, statuts…) n'en ont pas besoin : ils utilisent des
  permissions normales. Seule la section **Administration** → **Clés d'API** l'exige.
- Une action refusée faute de mode administrateur affiche « Cette action nécessite le mode administrateur. »
  avec le bouton **Activer le mode administrateur** (code `admin_mode_required` dans l'API).

Permissions élevées actuelles : `authz.apikey.read`, `authz.apikey.revoke`, `inventory.item.read_all`,
`borrowing.sheet.read_all`, `events.event.manage_all`, `projects.project.read_all`.

## Validation par second facteur

Les données les plus sensibles (pièces d'identité, finances, données privées des membres, exports, audit)
exigent une **validation récente par second facteur** : une **clé d'accès** (passkey WebAuthn : empreinte,
visage, code de l'appareil ou clé de sécurité) ou le code d'une **application TOTP** (Aegis, 2FAS, Google
Authenticator, Bitwarden…). Vos seconds facteurs sont enregistrés dans l'intranet : ajoutez-les depuis
[Mon profil → Sécurité](../profil/index.md#authentification-à-deux-facteurs).

- Lorsqu'une action le demande (code `step_up_required`), la fenêtre **Valider votre identité** s'ouvre.
  Cliquez sur **Utiliser ma clé d'accès** et suivez les instructions du navigateur, ou saisissez les
  6 chiffres affichés par votre application TOTP, puis **Valider le code**.
- Dans les fenêtres de confirmation (décisions et actions des finances, ajout ou suppression d'un second
  facteur), cette fenêtre s'ouvre d'elle-même et l'action reprend dès que votre identité est validée.
- Ailleurs, l'intranet affiche « Cette action porte sur des données sensibles : validez votre identité avec
  votre second facteur. » avec le bouton **Valider mon identité**. Une fois l'identité validée, les listes
  se rechargent et le message devient « Identité validée : vous pouvez relancer l'action. », avec le bouton
  **Réessayer** quand l'action peut être relancée directement.
- Sans second facteur enregistré, la fenêtre l'explique et propose **Ajouter un second facteur**, qui ouvre
  l'onglet **Sécurité** de votre profil.
- La validation reste valable **15 minutes** (valeur par défaut). Après trop d'échecs, elle est bloquée
  pendant quelques minutes.
- Les [clés d'API](../profil/cles-api.md) ne peuvent jamais utiliser une permission sensible.

Permissions sensibles actuelles : `authz.login.read`, `audit.record.read`, `members.member.read_private`,
`members.member.export`, `members.member.force_delete`, `borrowing.identity.read`, `finance.invoice.issue`,
`finance.payment.record`, `finance.payment.confirm`, `finance.purchase.approve`, `finance.expense.approve`, `finance.budget.manage`, `finance.account.read`,
`finance.account.manage`, `finance.export.run`.
