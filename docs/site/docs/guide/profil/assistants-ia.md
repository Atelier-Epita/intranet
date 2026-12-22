---
title: Assistants IA (Claude, ChatGPT)
description: Connecter Claude, ChatGPT ou un autre assistant compatible MCP à l'intranet.
---

# Assistants IA (Claude, ChatGPT)

Un assistant IA connecté à l'intranet agit **en votre nom, avec vos droits**. Adresse du connecteur (serveur MCP) :

```text
https://mcp.atelier-maker.fr/mcp
```

## Connecter l'assistant

- **Claude** : **Paramètres → Connecteurs → Ajouter un connecteur personnalisé**. Collez l'adresse, laissez les champs
  OAuth vides, puis connectez-vous avec votre compte de l'association.
- **Claude Code** : `claude mcp add --transport http intranet https://mcp.atelier-maker.fr/mcp`, puis `/mcp`.
- **ChatGPT** : activez le **Mode développeur** dans les paramètres avancés des connecteurs, créez un connecteur avec
  l'adresse et l'authentification **OAuth**, puis connectez-vous.
- **Sans OAuth** : envoyez une [clé d'API](./cles-api.md) dans l'en-tête `Authorization: Bearer atl_…`.

## Limites

L'assistant peut chercher, consulter, créer et modifier. Il doit vous demander confirmation avant d'écrire : relisez-la.
Il ne peut pas :

- faire ce qui exige un [second facteur](../roles/index.md#second-facteur) : gérer les rôles, créer, faire partir ou
  exporter des membres, modifier l'organisation et les sites, gérer les connexions bancaires, autoriser un serveur
  Discord, lire une pièce d'identité, gérer vos seconds facteurs ;
- envoyer des fichiers.

Pour le déconnecter, supprimez le connecteur dans l'assistant ou révoquez la clé d'API.

:::warning
Ce que l'assistant lit est transmis à son éditeur. N'utilisez que des assistants de confiance.
:::
