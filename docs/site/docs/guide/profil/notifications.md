---
title: Notifications
description: Lire ses notifications, choisir les canaux et gérer ses webhooks personnels.
---

# Notifications

L'intranet vous prévient de ce qui vous concerne : emprunt à rendre, demande à approuver, décision sur un achat ou une
note de frais, formation bientôt expirée, ajout à un projet, annonce… Il n'utilise jamais les notifications du
navigateur et ne vous prévient pas de vos propres actions.

## Lire ses notifications

La **cloche** affiche le nombre de notifications non lues et les dernières reçues. **Voir toutes les notifications**
ouvre la liste complète, avec le filtre **Non lues uniquement**. Un clic ouvre l'élément concerné.

## Choisir ce que vous recevez

**Mon profil** → **Notifications** → **Modifier les préférences** : cochez les canaux de chaque type, puis
**Enregistrer les préférences**. **Valeurs par défaut** rétablit les réglages d'origine.

| Canal | Où arrive la notification |
|---|---|
| Intranet | cloche et liste des notifications |
| E-mail | adresse de l'association, dans la langue du profil |
| Discord, Webhook | vos webhooks personnels |

Un type **sur inscription** (« Nouvel événement public ») n'est envoyé que si vous cochez un canal.

## Webhooks personnels

1. **Nouveau webhook**, puis le **Type** : *Discord* (adresse créée dans les paramètres d'un salon → Intégrations →
   Webhooks) ou *Webhook signé* (votre service, en HTTPS).
2. Pour un webhook signé, copiez le secret : il n'est affiché **qu'une fois**.

Chaque webhook propose **Tester**, **Activer** / **Désactiver**, **Historique des envois**, **Nouveau secret** (signé) et
**Supprimer**. Un envoi en échec est retenté plusieurs fois.

Un webhook signé reçoit un CloudEvent JSON. Vérifiez l'en-tête `X-Atl-Signature` : `sha256=` suivi du HMAC-SHA256 du
corps, calculé avec le secret.
