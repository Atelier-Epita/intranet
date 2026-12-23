---
title: Administration
description: Sites, statuts, formations, clés d'API, journal d'audit, notifications et Discord.
---

# Administration

Le menu **Administration** n'affiche que les onglets auxquels vous avez droit.

| Onglet | Permission |
|---|---|
| **Rôles**, **Attributions** | `authz.role.read` ; voir [rôles et permissions](./roles/index.md) |
| **Clés d'API** | `authz.apikey.read`, en [mode administrateur](./roles/index.md#mode-administrateur) |
| **Organisation** | `settings.organization.update` ou `settings.site.manage` |
| **Statuts** | `members.status.manage` |
| **Formations** | `members.training.manage` |
| **Documents à signer** | `members.document.manage` |
| **Journal d'audit** | `audit.record.read` |
| **Notifications** | `notifications.webhook.manage` ou `notifications.broadcast.send` |
| **Discord** | `discord.guild.read` ou `discord.guild.authorize` |

## Organisation et sites

Toute modification demande le [second facteur](./roles/index.md#second-facteur).

- **Mentions légales** → **Modifier** : raison sociale, RNA, SIRET, adresse, hébergeur… Ces informations alimentent le
  site public et les factures.
- **Sites** : **Ajouter un site**, **Modifier**, **Supprimer**. L'identifiant (`paris`, `strasbourg`) est définitif.

Presque toutes les données sont rattachées à un site, et une permission peut être limitée à un site.

:::warning
Supprimer un site ne vérifie pas s'il est encore utilisé.
:::

## Statuts

**Nouveau statut** : clé (définitive), libellés, ordre et renouvellement automatique de l'adhésion. Un statut encore
utilisé ne peut pas être supprimé.

| Statut par défaut | Clé | Renouvellement automatique |
|---|---|---|
| Actif | `active` | oui |
| Bureau | `board` | oui |
| Membre honoraire | `honorary` | oui |
| Alumni | `alumni` | non |
| Inactif | `inactive` | non |

Les **pôles** (Tech, Vélo, Textile, Mécanique, Impression 3D, Communication) sont fixes et ne donnent aucun droit.

## Formations

**Nouvelle formation** : nom, validité en jours (0 = sans expiration), site et description. Supprimer un type conserve les
validations déjà enregistrées.

## Documents à signer

Charte du membre, règlement du lieu… Chaque membre signe en ligne, à son nom.

1. **Nouveau document** : titre, et **Signature obligatoire** ou non. Un document obligatoire se signe avant d'accéder à
   l'intranet, y compris à l'arrivée d'un membre ; sinon, un rappel s'affiche sur le tableau de bord.
2. Ouvrez-le, puis **Publier une version** : un PDF de 8 Mo au maximum. L'intranet ajoute la page de signature.
3. Pour le modifier, publiez une nouvelle version et indiquez ce qui change. Désactivez **Demander une nouvelle signature à
   tous** pour une simple correction : les signatures existantes restent valables.

La fiche montre qui a signé, qui doit encore signer et les exemplaires signés. **Archiver** arrête les signatures sans
effacer celles qui existent.

## Clés d'API

Liste toutes les clés, avec filtres par type de propriétaire et par propriétaire. **Révoquer**
(`authz.apikey.revoke`) désactive une clé définitivement.

## Journal d'audit

Registre infalsifiable : modifications, lectures sensibles, connexions et appels par clé d'API. Il ne contient que des
identifiants, jamais de nom, et reste donc conservé après l'effacement d'un membre.

- Filtrez par **Acteur**, **Période**, **Ressource** ([ARN](./roles/index.md#ressources-arn)) ou **Action** (par exemple
  `members.member.export`).
- **Détails** relit l'entrée et contrôle son intégrité : **Vérifié** ou **Non vérifié**.
- Le badge **Mode admin** signale une action faite en mode administrateur.

## Notifications

**Webhooks de l'organisation** : diffusent les notifications sans donnée personnelle vers un salon Discord ou un service.
Dans **Nouveau webhook**, **Types diffusés** limite l'envoi à certains types ; aucun type coché = tous. Les actions sont
celles des [webhooks personnels](./profil/notifications.md#webhooks-personnels).

**Annonces** → **Nouvelle annonce** : **Titre**, **Message** et **Lien** facultatif (chemin commençant par `/`, comme
`/app/events`). **Envoyer l'annonce** l'adresse à tous les membres actifs, selon leurs préférences.

## Discord

Le bot synchronise les rôles et publie les événements publics sur les serveurs Discord de l'association.

### Autoriser un serveur

1. **Ajouter à Discord**, puis choisissez le serveur dans Discord. Il apparaît dans **En attente d'autorisation** ; le
   bot n'y fait rien.
2. **Autoriser** (`discord.guild.authorize`, second facteur).

**Révoquer** retire les rôles et événements créés par le bot. Une option lui fait aussi quitter le serveur.

### Régler un serveur

Ouvrez un serveur autorisé (`discord.guild.update` pour modifier) :

| Onglet | Contenu |
|---|---|
| **Paramètres** | **Synchronisation des événements** : publie les événements publics des 15 prochains jours. **Resynchroniser** lance la mise à jour, sinon faite toutes les 15 minutes |
| **Correspondance des rôles** | rôles Discord donnés aux titulaires de chaque rôle de l'intranet |
| **Salons**, **Membres**, **Événements** | consultation ; le badge **Lié** signale un compte lié à l'intranet |

Seuls les membres qui ont [lié leur compte](./profil/index.md#lier-son-compte-discord) reçoivent les rôles. Le bot ne
retire que les rôles qu'il a donnés. Un rôle Discord grisé ne peut pas être choisi : il est au-dessus de celui du bot,
géré par une intégration, ou donne des droits de modération.
