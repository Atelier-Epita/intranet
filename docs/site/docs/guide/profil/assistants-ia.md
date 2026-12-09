---
title: Assistants IA (Claude, ChatGPT)
description: Connecter Claude, ChatGPT ou un autre assistant compatible MCP à l'intranet.
---

# Assistants IA (Claude, ChatGPT)

L'intranet peut être utilisé depuis un assistant IA comme **Claude** ou **ChatGPT** : « quelles perceuses
sont disponibles à Paris ? », « liste mes emprunts en retard », « crée un événement samedi à 14 h »…
L'assistant agit **en votre nom, avec vos droits** : il ne voit et ne fait que ce que vous pourriez voir et
faire dans l'intranet, et chacune de ses actions est enregistrée dans le [journal d'audit](../audit.md).

L'adresse du connecteur (serveur MCP) est :

```text
https://mcp.atelier-maker.fr/mcp
```

## Connecter Claude

Claude (web, Desktop, mobile) : **Paramètres → Connecteurs → Ajouter un connecteur personnalisé**.

1. **Nom** : « Intranet Atelier » ; **URL** : l'adresse ci-dessus. Laissez les champs OAuth vides.
2. Cliquez sur **Connecter** : la page de connexion de l'Atelier s'ouvre (compte Google de l'association).
3. Acceptez l'accès demandé (« Utiliser l'intranet depuis un assistant IA »).

Claude Code : `claude mcp add --transport http intranet https://mcp.atelier-maker.fr/mcp`, puis `/mcp` pour
vous connecter.

## Connecter ChatGPT

ChatGPT : **Paramètres → Applications et connecteurs → Paramètres avancés → Mode développeur**, puis
**Créer** un connecteur :

1. **Nom** : « Intranet Atelier » ; **URL du serveur MCP** : l'adresse ci-dessus ;
   **Authentification** : OAuth.
2. Validez, puis cliquez sur **Se connecter** et suivez la connexion de l'Atelier.

## Avec une clé d'API

Si votre assistant ne gère pas OAuth, ou pour un script, utilisez une [clé d'API](./cles-api.md) envoyée
dans l'en-tête `Authorization: Bearer atl_…` (dans Claude : connecteur personnalisé, **En-têtes de
requête**). Donnez à la clé uniquement les permissions nécessaires : l'assistant pourra tout faire dans
cette limite.

## Ce que l'assistant peut faire

- Rechercher dans tout l'intranet, consulter les membres, l'inventaire, les emprunts et les événements.
- Utiliser **toutes les fonctions de l'API** : il cherche lui-même l'opération adaptée.
- Créer, modifier ou supprimer : votre assistant vous demande alors une **confirmation** avant d'agir.
  Relisez-la : l'action est faite en votre nom.

Ce qu'il **ne peut pas** faire :

- Les opérations qui exigent une validation par **second facteur** : finances (paiements, factures,
  budgets…), comptes bancaires, pièces d'identité, exports de données personnelles, gestion de vos
  seconds facteurs. L'assistant vous indique alors de passer par l'intranet.
- Envoyer des fichiers (photos, imports CSV) : utilisez l'intranet.

## Déconnecter

Supprimez le connecteur dans votre assistant. Pour une clé d'API, révoquez-la dans
[Mes clés d'API](./cles-api.md#renouveler-ou-révoquer).

:::warning
N'utilisez que des assistants de confiance, et jamais sur des données que vous n'avez pas le droit de
partager : ce que l'assistant lit est transmis à son éditeur (Anthropic, OpenAI…).
:::
