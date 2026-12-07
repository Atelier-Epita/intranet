---
title: Journal d'audit
description: Ce qui est enregistré dans le journal d'audit, qui peut le consulter et comment.
---

# Journal d'audit

## Aperçu

Le journal d'audit garde une trace **infalsifiable** des actions effectuées dans l'intranet. Il est stocké
dans une base immuable (immudb) : une entrée ne peut être ni modifiée ni supprimée, et chaque entrée peut être
vérifiée cryptographiquement.

Sont enregistrés :

- toutes les **modifications** (création, mise à jour, suppression) ;
- les **lectures sensibles** (données privées des membres, exports, et plus tard pièces d'identité et finances) ;
- **tous les appels faits avec une clé d'API**, y compris les tentatives refusées ;
- les **connexions**, échecs de connexion et déconnexions.

Une entrée ne contient **que des identifiants** : qui (identifiant de l'utilisateur ou de la clé), quoi
(action, ex. `members.member.update`), sur quoi ([ARN](./roles/arn.md) de la ressource), quand, depuis quelle
adresse IP, avec quel résultat (succès, refusé, échec) et si le mode administrateur était actif.
Jamais de nom, d'e-mail ni de texte libre : le journal est donc conservé même après l'effacement d'un membre.

## Consulter le journal

Permission : `audit.record.read` (**sensible** : validation par second facteur requise). Ouvrez
**Administration** → **Journal d'audit** (`/app/admin/audit-log`). Si la validation est demandée,
cliquez sur **Valider mon identité** et confirmez avec votre clé d'accès ou votre code TOTP : le journal
se recharge ensuite.

- **Rechercher** (*listAuditRecords*, du plus récent au plus ancien) : remplissez un ou plusieurs filtres,
  **Acteur** (identifiant de l'utilisateur ou de la clé), **Ressource** (ARN exact), **Action**,
  **Du** et **Au**, puis cliquez sur **Filtrer**.
- Le tableau affiche **Date**, **Action**, **Résultat** (« Succès », « Refusé », « Échec »), **Acteur**
  (type, identifiant et badge **Mode admin** si le mode administrateur était actif) et **Ressource**.
- **Vérifier une entrée** (*getAuditRecord*) : cliquez sur **Détails**. L'entrée est relue et vérifiée
  contre l'état scellé de la base : le badge **Vérifié** le confirme. En cas d'incohérence, l'écran affiche
  **Non vérifié** et « L'enregistrement ne correspond pas à l'état scellé du journal. » (erreur 409 dans
  l'API).

## Exemples de questions

| Question | Filtres à remplir |
|---|---|
| Qui a modifié ce membre ? | **Ressource** : `atl:members:*:member/<id>` |
| Qu'a fait cette clé d'API ? | **Acteur** : identifiant de la clé |
| Qui a exporté la liste des membres ce mois-ci ? | **Action** : `members.member.export`, **Du** et **Au** |
