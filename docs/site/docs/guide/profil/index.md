---
title: Mon profil
sidebar_label: Aperçu
description: Modifier son profil, lier Discord, gérer ses seconds facteurs, exporter ses données.
---

# Mon profil

Menu utilisateur → **Mon profil**. Trois onglets : **Profil**, **Sécurité** et **Notifications**.

## Première connexion

Le formulaire « Bienvenue à l'Atelier » s'affiche avant l'intranet :

1. Vérifiez **Prénom** et **Nom**, indiquez votre **E-mail personnel** et votre **Téléphone** (obligatoires).
2. Ajoutez si vous le souhaitez une photo et un second facteur, puis **Continuer**.
3. Liez votre compte Discord. Cette étape est absente si le compte est déjà lié ou si Discord est désactivé.
4. Signez les documents obligatoires de l'association, par exemple la charte du membre.

## Mes documents

Menu utilisateur → **Mes documents** : les documents à signer et vos exemplaires signés. Quand un document change, il peut
être à signer de nouveau.

## Onglet Profil

- **Identité** → **Modifier** : nom d'usage, pronoms, langue et informations privées. Pour le prénom, le nom, les
  pôles, les sites ou le statut, demandez à un responsable.
- **Mon agenda personnel** : flux à ajouter à votre calendrier, voir
  [événements](../evenements.md#agenda-personnel).
- **Comptes liés** : voir ci-dessous.
- **Mes données** : voir [données personnelles](#données-personnelles).

### Lier son compte Discord

1. **Lier mon compte Discord**, puis acceptez l'accès sur la page de Discord.
2. Sur les serveurs autorisés par l'association, vous recevez les rôles Discord correspondant à vos rôles.

L'intranet ne conserve que votre identifiant Discord. **Délier** retire les rôles que le bot vous avait donnés.

## Authentification à deux facteurs

Onglet **Sécurité**. Un second facteur confirme votre identité avant les
[actions sensibles](../roles/index.md#second-facteur). Enregistrez-en au moins deux, sur deux appareils (10 au maximum).

- **Ajouter une clé d'accès (passkey)** : donnez un nom, puis utilisez l'empreinte, le visage, le code de l'appareil
  ou une clé de sécurité.
- **Ajouter une application TOTP** (Aegis, 2FAS, Google Authenticator…) : donnez un nom, ajoutez la clé secrète à
  l'application, puis saisissez le code à 6 chiffres dans les 15 minutes.

Ajouter un facteur supplémentaire ou en supprimer un demande de valider votre identité avec un facteur existant.

L'onglet contient aussi [Mes clés d'API](./cles-api.md) et **Historique de connexion** : prévenez un administrateur si
vous ne reconnaissez pas une connexion.

## Données personnelles

- **Télécharger mes données** produit `my-data.json` : profil, adhésions, mandats, formations, historique, documents signés,
  et ce que d'autres services savent de vous : connexions, rôles, clés d'API, emprunts, notes de frais, demandes d'achat,
  événements et invitations, projets et tâches, commandes créées, activité dans l'inventaire, impressions 3D, fiche client,
  fichiers envoyés, notifications, compte Discord, journal d'audit de vos actions. Une partie marquée `partial` ou `unavailable` n'a pas pu être lue
  en entier : recommencez plus tard. `not_included` liste ce qui n'y figure pas encore.
- Vos coordonnées privées sont chiffrées avec une clé qui vous est propre.
- Le journal d'audit ne contient que des identifiants, jamais votre nom.
- Les seuls cookies sont nécessaires au service : session, langue, thème.
- Après un départ, vos données d'identité sont effacées ; voir
  [départ et effacement](../membres/index.md#départ-et-effacement).
