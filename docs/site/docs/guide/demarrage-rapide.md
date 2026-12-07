---
title: Démarrage rapide
description: Se connecter, naviguer, changer de langue et de thème, activer le mode administrateur.
---

# Démarrage rapide

## Se connecter

1. Cliquez sur **Se connecter** en haut des pages publiques (ou ouvrez `/login`).
   La page **Connexion à l'intranet** s'affiche.
2. Cliquez sur **Se connecter avec Google** et choisissez votre compte de l'association
   (`prenom.nom@…`, créé lors de votre inscription).
3. Vous arrivez dans l'intranet (`/app`), sur le **Tableau de bord**, qui affiche « Bonjour … ! ».

Si vous ouvrez directement une page de l'intranet sans être connecté, vous êtes envoyé sur la page de
connexion, puis ramené sur la page demandée.

La connexion passe par le serveur d'authentification de l'association (Keycloak), qui n'accepte que les comptes
Google de l'association. Votre session reste ouverte **2 heures sans activité** et au maximum **12 heures**
(valeurs par défaut) ; ensuite il faut vous reconnecter.

Les actions sensibles demandent en plus un second facteur : enregistrez dès maintenant une clé d'accès ou
une application TOTP dans **Mon profil** → **Sécurité** (voir
[authentification à deux facteurs](./profil/index.md#authentification-à-deux-facteurs)).

:::note Environnement de développement
En local, un encadré **Connexion de développement** (champs **Identifiant** et **Mot de passe**) permet de se
connecter avec `admin` / `admin`. Il n'existe que dans l'environnement de développement et ne peut pas être
activé en production.
:::

## Se repérer

- **Menu latéral** (« Modules ») : **Tableau de bord**, **Événements**, **Projets**, **Inventaire**,
  **Emprunts**, **Membres**, **Finances**, **Machines**, **Administration**. Un module n'apparaît que si vous
  avez la permission de le consulter ; **Administration** apparaît si vous avez accès à au moins une de ses
  sections. Sur téléphone, le menu s'ouvre avec le bouton ☰.
- **Barre de recherche** (en haut, « Rechercher (projets, objets, membres…) ») : recherche à partir de
  2 caractères dans tout ce que vous avez le droit de voir (voir [Rechercher](./recherche.md)).
- **Cloche** : centre de notifications. Il affiche pour l'instant « Aucune notification » (bientôt).
- **Menu utilisateur** (votre nom, en haut à droite) : **Mon profil**, langue, thème, mode administrateur,
  déconnexion.

:::info
Le **Tableau de bord** et les modules Événements, Projets, Inventaire, Emprunts, Finances et Machines
affichent encore « Bientôt disponible ».
:::

## Changer la langue et le thème

Dans le menu utilisateur (ou en haut des pages publiques) :

- **Langue** : liste **Français** (par défaut) ou **English**.
- **Thème sombre** : bouton ☀ / ☾ qui bascule entre le thème clair (par défaut) et le thème sombre.

Ces deux préférences sont mémorisées pendant un an dans deux cookies strictement nécessaires, `lang` et
`theme` (aucun traceur). Elles s'appliquent aussi aux pages publiques.

## Le mode administrateur

Si votre rôle vous donne des permissions dites *élevées*, le menu utilisateur affiche un interrupteur
**Mode administrateur**. Activé, il vous permet de voir et gérer des ressources qui ne vous concernent pas
directement (par exemple toutes les clés d'API). Un bandeau **Mode administrateur activé** s'affiche alors
sous la barre du haut. Désactivé, l'intranet vous montre uniquement votre périmètre habituel.

Le mode administrateur est mémorisé pour l'onglet du navigateur uniquement : il est désactivé quand vous
fermez l'onglet ou vous déconnectez. Voir [mode administrateur et validation par second facteur](./roles/mode-admin.md).

:::tip
Laissez le mode administrateur désactivé au quotidien : vos listes restent courtes et vous évitez
les fausses manipulations.
:::

## Se déconnecter

Menu utilisateur → **Se déconnecter**. La session est supprimée côté serveur, le mode administrateur est
désactivé et vous revenez à la page d'accueil publique.

## Et ensuite ?

- Compléter [votre profil](./profil/index.md).
- Comprendre [les rôles et permissions](./roles/index.md).
- Pour les responsables : [gérer les membres](./membres/taches.md) et
  [l'administration](./administration.md).
