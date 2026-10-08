---
title: Notifications
description: Lire ses notifications, choisir les canaux (intranet, e-mail, Discord, webhook), gérer ses webhooks ; webhooks de l'organisation et annonces.
---

# Notifications

L'intranet vous prévient des événements qui vous concernent : emprunt à rendre, demande à approuver, problème
signalé, formation qui expire… Il n'utilise **jamais** les notifications du navigateur : refuser celles-ci ne
change rien.

## Lire ses notifications

- La **cloche** en haut à droite affiche le nombre de notifications non lues (mis à jour régulièrement et quand vous
  revenez sur l'onglet). Cliquez dessus pour voir les dernières et **Tout marquer comme lu**.
- **Voir toutes les notifications** ouvre le centre de notifications (`/app/notifications`) : liste complète,
  filtre **Non lues uniquement**, **Marquer comme lu** pour chaque notification.
- Cliquer sur le titre d'une notification ouvre l'élément concerné et la marque comme lue.

## Choisir ce que vous recevez

Page **Mon profil**, section **Notifications** (lien direct : `/app/profile#notifications`).

Le tableau croise chaque **type de notification** avec quatre **canaux** :

| Canal | Où arrive la notification |
|---|---|
| Intranet | dans la cloche et le centre de notifications |
| E-mail | à votre adresse de l'association, en français ou en anglais selon la langue de votre profil |
| Discord | sur vos webhooks Discord personnels (voir ci-dessous) |
| Webhook | sur vos webhooks signés personnels (voir ci-dessous) |

Cochez les canaux voulus puis **Enregistrer les préférences**. **Valeurs par défaut** rétablit les réglages
d'origine. Certains types sont **sur inscription** (par exemple « Nouvel événement public ») : vous ne les recevez
que si vous cochez au moins un canal.

Vous ne recevez jamais de notification pour une action que vous avez faite vous-même.

## Webhooks personnels

Toujours dans la section **Notifications** du profil, **Webhooks personnels** → **Nouveau webhook** :

1. **Type** : *Discord* (adresse `https://discord.com/api/webhooks/…`, créée dans les paramètres d'un salon
   Discord → Intégrations → Webhooks) ou *Webhook signé* (votre propre service, adresse HTTPS).
2. **Nom**, **Adresse**, **Langue des messages**.
3. **Créer le webhook**. Pour un webhook signé, le **secret de signature** n'est affiché **qu'une fois** : copiez-le.

Chaque webhook propose :

- **Tester** : envoie tout de suite une notification de test et affiche le résultat ;
- **Activer** / **Désactiver** ;
- **Historique des envois** : date, notification, état (*Envoyé*, *En attente*, *Échec* avec la cause) et nombre
  de tentatives. Un envoi en échec est retenté plusieurs fois, de plus en plus espacé ;
- **Nouveau secret** (webhook signé) : l'ancien secret cesse d'être accepté ;
- **Supprimer**.

Un webhook signé reçoit un *CloudEvent* JSON ; l'en-tête `X-Atl-Signature` vaut `sha256=` suivi du HMAC-SHA256 du
corps de la requête calculé avec le secret. Vérifiez-le avant de traiter le message.

## Administration : webhooks de l'organisation et annonces

**Administration → Notifications**, visible avec les permissions correspondantes :

- **Webhooks de l'organisation** (`notifications.webhook.manage`) : diffusent vers un salon Discord ou un service
  les notifications sans donnée personnelle (stock bas, problèmes, maintenance, demandes à approuver, accès
  bancaire, nouvel événement public, alertes, annonces). **Types diffusés** permet de n'en garder que certains ;
  aucun type coché = tous.
- **Annonces** (`notifications.broadcast.send`) : envoie un **Titre**, un **Message** et un **Lien** facultatif
  (chemin de l'intranet commençant par `/`) à tous les membres actifs, selon leurs préférences. La liste des
  annonces envoyées est affichée en dessous.

Les alertes de supervision sont envoyées aux personnes qui peuvent faire des annonces et à la liste de diffusion
d'alerte configurée par l'équipe technique.
