---
title: Mes clés d'API
description: Créer, utiliser, renouveler et révoquer une clé d'API personnelle.
---

# Mes clés d'API

Une clé d'API permet à un script ou à un appareil d'appeler l'[API de l'intranet](/dev/api) en votre nom. Ses droits sont
ceux que vous lui donnez, **dans la limite des vôtres**. Elle ne peut jamais utiliser une permission sensible, et tous
ses appels sont audités.

## Créer une clé

**Mon profil** → **Sécurité** → **Mes clés d'API** → **Nouvelle clé** :

1. **Nom** (100 caractères au plus).
2. Facultatif : **Expiration** et **Adresses IP autorisées** (une plage CIDR par ligne, 50 au plus).
3. **Permissions** : cochez le strict nécessaire, choisissez la [portée](../roles/index.md#ressources-arn), puis
   **Ajouter**. Sans permission, la clé n'ouvre aucun accès.
4. **Créer la clé**, puis copiez-la : elle n'est affichée **qu'une seule fois**.

## Utiliser une clé

Envoyez-la dans l'en-tête HTTP `Authorization` :

```text
Authorization: Bearer atl_<préfixe>_<secret>
```

## Renouveler ou révoquer

- **Renouveler** : nouveau secret, mêmes permissions ; l'ancien cesse de fonctionner.
- **Révoquer** : la clé est désactivée définitivement.
- La colonne **Dernière utilisation** aide à repérer les clés inutiles.

Les clés d'un projet se gèrent dans [l'onglet **Clés d'API** du projet](../projets.md#clés-dapi-du-projet).

:::warning
Une clé est un mot de passe : ne la publiez jamais. En cas de doute, révoquez-la.
:::
