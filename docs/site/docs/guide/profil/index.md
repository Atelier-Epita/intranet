---
title: Mon profil
sidebar_label: Aperçu
description: Consulter et modifier son profil, télécharger ses données, gérer ses seconds facteurs, voir son historique de connexion.
---

# Mon profil

Votre profil est créé lors de votre inscription (ou automatiquement à votre première connexion).
Il contient vos informations d'identité, vos coordonnées privées, vos pôles, vos sites et votre statut.

Ouvrez-le depuis le menu utilisateur (votre nom, en haut à droite) → **Mon profil** (`/app/profile`).
La page comporte trois onglets : **Profil** (votre profil et **Mes données**), **Sécurité**
(**Authentification à deux facteurs**, **Mes clés d'API** et **Historique de connexion**) et **Notifications**.

## Première connexion

À votre première connexion, un formulaire d'accueil s'affiche avant l'intranet :

1. Vérifiez **Prénom** et **Nom**, puis indiquez votre **E-mail personnel** et votre **Téléphone** (obligatoires).
2. Ajoutez si vous le souhaitez une **photo de profil** et un **second facteur**, puis cliquez sur **Continuer**.
3. **Liez votre compte Discord**. Cette étape est absente s'il est déjà lié ou si l'intégration est désactivée : le
   bouton précédent s'appelle alors **Terminer**.

Un administrateur peut vous redemander de remplir ce formulaire : il s'affichera à votre prochaine visite.

## Consulter et modifier son profil

La page affiche **Nom**, **Nom d'usage**, **Adresse Workspace**, **Pronoms** et **Langue**. Vos
**Informations privées** (e-mail personnel, téléphone, date de naissance) sont masquées : cliquez sur
**Afficher** pour les voir.

Pour les changer : **Modifier**, corrigez les champs, puis **Enregistrer** (ou **Annuler**).

| Champ | Modifiable par vous |
|---|---|
| Nom d'usage, pronoms, langue | Oui |
| E-mail personnel, téléphone, date de naissance | Oui (données privées, chiffrées) |
| Photo | Dans le formulaire d'accueil |
| Prénom, nom | Dans le formulaire d'accueil, sinon demandez à un administrateur |
| Pôles, sites | Non : demandez à un administrateur |
| Statut, mandats, formations | Non : gérés par les responsables |

La **Langue** du profil est distincte de la langue de l'interface, qui se change dans le menu
utilisateur (voir [démarrage rapide](../demarrage-rapide.md#changer-la-langue-et-le-thème)).

## Mes données

**Télécharger mes données** produit un fichier `my-data.json` avec tout ce qui vous concerne (RGPD).
Voir [mes données personnelles](./donnees-personnelles.md).

## Authentification à deux facteurs

Onglet **Sécurité**. Une **clé d'accès** (passkey) ou une **application TOTP** confirme votre identité avant
les actions sensibles (données privées, finances, audit…), voir la
[validation par second facteur](../roles/mode-admin.md#validation-par-second-facteur). Enregistrez-en au moins
deux (par exemple la clé d'accès de votre ordinateur et une application sur votre téléphone) pour ne pas
être bloqué si vous perdez un appareil ; vous pouvez en avoir 10 au maximum.

**Ajouter une clé d'accès** :

1. Cliquez sur **Ajouter une clé d'accès (passkey)**.
2. Donnez-lui un **Nom** (ex. « Ordinateur portable », 64 caractères max), puis cliquez sur
   **Créer la clé d'accès**.
3. Le navigateur vous demande votre empreinte, votre visage, le code de l'appareil ou votre clé de sécurité.

Le bouton est grisé si le navigateur ne gère pas les clés d'accès : utilisez une version récente de Chrome,
Edge, Firefox ou Brave, ou une application TOTP.

**Ajouter une application TOTP** (Aegis, 2FAS, Google Authenticator, Bitwarden…) :

1. Cliquez sur **Ajouter une application TOTP**, donnez-lui un **Nom** (ex. « Téléphone »), puis
   **Continuer**.
2. Ajoutez le compte à votre application : depuis votre téléphone, touchez
   **Ouvrir dans l'application d'authentification** ; sinon, affichez la **Clé secrète** (**Afficher**, puis
   **Copier**) et saisissez-la dans l'application. Cette clé n'est affichée qu'une seule fois.
3. Saisissez le **Code à 6 chiffres** affiché par l'application, puis cliquez sur **Valider**. Sans code
   valide dans les 15 minutes, l'ajout expire : recommencez.

À partir du deuxième facteur, l'ajout demande d'abord de valider votre identité avec un facteur existant.

Le tableau liste vos facteurs : **Nom**, **Type** (« Clé d'accès » ou « Application TOTP »), **Ajouté le** et
**Dernière utilisation**. Pour en retirer un : menu **Actions** de la ligne → **Supprimer**, confirmez, puis
validez votre identité (une validation récente est toujours exigée).

## Historique de connexion

Le tableau liste vos connexions, de la plus récente à la plus ancienne (20 par page) : **Date**,
**Résultat** (« Réussie » ou « Échouée »), **Adresse IP** et **Navigateur**. Une connexion que vous ne
reconnaissez pas ? Prévenez un administrateur.

## Ce que vous pouvez aussi consulter

- Vos adhésions, mandats et formations : sur votre fiche membre (menu **Membres**, si vous avez accès à la
  liste), onglets **Adhésions**, **Mandats** et **Formations**.

:::note Bientôt
La liste de **vos rôles** et de **vos permissions effectives** (et si le mode administrateur vous est
accessible) n'a pas encore d'écran : elle est disponible via l'API.
:::

## Aller plus loin

- [Notifications](./notifications.md) : choisir ce que vous recevez et où (intranet, e-mail, Discord, webhook).
- [Mes clés d'API](./cles-api.md) : accéder à l'intranet depuis un script ou une machine.
- [Mes données personnelles](./donnees-personnelles.md) : export, durée de conservation, effacement.
