---
title: Mes clés d'API
description: Créer, utiliser, renouveler et révoquer une clé d'API personnelle ou de projet.
---

# Mes clés d'API

Une **clé d'API** permet à un script, un Raspberry Pi ou une machine d'appeler l'API de l'intranet
**en votre nom**, sans navigateur. Chaque appel fait avec une clé est enregistré dans le
[journal d'audit](../audit.md).

## Aperçu

- Une clé appartient à **une personne** ou à **un projet** ; on peut en avoir plusieurs.
- Une clé a ses propres **autorisations** (des [permissions sur des ressources](../roles/arn.md)).
  Une clé personnelle ne peut **jamais** faire plus que son propriétaire : ses droits effectifs sont
  *autorisations de la clé* **∩** *permissions du propriétaire*. Si vous perdez un droit, vos clés le perdent aussi.
- Une clé de projet ne peut recevoir que des permissions de projet, sur ce projet uniquement.
- Options : **date d'expiration**, **liste d'adresses IP autorisées** (notation CIDR, ex. `192.0.2.0/24`).
- Une clé ne peut pas utiliser les permissions *sensibles* (elles exigent une validation par second
  facteur, impossible sans navigateur).

## Créer une clé

Page **Mon profil**, section **Mes clés d'API** :

1. Cliquez sur **Nouvelle clé**.
2. Donnez-lui un **Nom** (ex. « Imprimante étiquettes salle 2 », 100 caractères max).
3. Facultatif : une date d'**Expiration** (vide : pas d'expiration ; elle doit être dans le futur) et des
   **Adresses IP autorisées**, une plage CIDR par ligne (50 max ; vide : toutes les adresses).
4. Dans **Permissions**, ajoutez les autorisations strictement nécessaires (principe du moindre privilège) :
   cochez les **Permissions** (seules les vôtres sont proposées ; **Maj** + clic pour une plage), choisissez
   leur **Portée** commune (**Toute l'organisation**, **Un site** ou **Une ressource**, voir
   [les ARN](../roles/arn.md#portée-dans-les-formulaires)), puis **Ajouter**. Pour en retirer plusieurs d'un
   coup, cochez-les dans la liste (**Maj** + clic pour une plage) puis **Retirer la sélection (N)**.
   Sans permission, la clé ne donne accès à rien.
5. Cliquez sur **Créer la clé**.
6. La clé complète, de la forme `atl_<préfixe>_<secret>`, s'affiche **une seule fois** : **Afficher**,
   **Copier**, puis **J'ai copié la clé**. Rangez-la dans un gestionnaire de secrets : l'intranet n'en garde
   qu'une empreinte et le préfixe.

Le tableau des clés affiche **Nom**, **Préfixe**, **Permissions**, **Adresses IP autorisées**,
**Expiration**, **Dernière utilisation** et **État** (« Active », « Révoquée » ou « Expirée »).

## Utiliser une clé

Envoyez-la dans l'en-tête HTTP `Authorization` :

```bash
curl -H "Authorization: Bearer atl_XXXXXXXX_YYYYYYYY…" https://api.atelier-maker.fr/v1/members/me
```

Les requêtes faites avec une clé ne sont pas soumises à la vérification d'origine du navigateur.

Une clé peut aussi connecter un [assistant IA](./assistants-ia.md) (Claude, ChatGPT) à l'intranet.

## Renouveler ou révoquer

Les boutons apparaissent sur les clés actives ; chaque action demande une confirmation
(**Confirmer : …** ou **Annuler**).

- **Renouveler** (rotation) : génère un nouveau secret pour la même clé (mêmes autorisations), affiché une
  seule fois ; l'ancien cesse de fonctionner. Impossible sur une clé révoquée ou expirée.
- **Révoquer** : la clé est désactivée définitivement.
- La colonne **Dernière utilisation** permet de repérer les clés inutilisées.

Les administrateurs peuvent lister et révoquer toutes les clés dans
[Administration → Clés d'API](../administration.md#voir-et-révoquer-toutes-les-clés)
(`authz.apikey.read` et `authz.apikey.revoke`, en [mode administrateur](../roles/mode-admin.md)).
Les clés de projet sont gérées avec la permission `projects.apikey.manage` sur le projet ; elles n'ont pas
encore d'écran (le module Projets arrive bientôt).

:::warning
Une clé est un mot de passe. Ne la publiez jamais (dépôt Git, capture d'écran, message). En cas de doute,
révoquez-la et créez-en une nouvelle.
:::
