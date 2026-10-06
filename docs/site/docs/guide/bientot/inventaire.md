---
title: Inventaire
sidebar_label: Inventaire
description: "Module inventaire : service disponible, écrans à venir."
---

# Inventaire

:::info Écrans à venir
Le service inventaire est en place : toutes les fonctions ci-dessous existent déjà côté serveur. Les écrans de
l'intranet ne sont pas encore réalisés ; la page **Inventaire** affiche pour l'instant « Bientôt disponible ».
Cette page sera complétée à leur sortie.
:::

## Prévu (déjà disponible côté serveur)

- **Objets** de trois sortes : outils, consommables, machines ; avec catégorie, marque/modèle, numéro de série,
  photos, informations d'achat, étiquettes, champs personnalisés et site.
- **États** d'un objet : disponible, emprunté, en maintenance, hors service, perdu. L'état « emprunté » est mis
  à jour automatiquement par le module [Emprunts](./emprunts.md).
- **Emplacements** : arbre personnalisable par site (par défaut site → salle → meuble → étagère → bac) ;
  un objet peut être rangé à n'importe quel niveau.
- **Consommables** : quantité et unité (pièce, m, g, kg, ml, l, feuille), mouvements de stock
  (entrée, sortie, ajustement), coût unitaire pour calculer le coût d'un projet. Alertes de stock bas
  **désactivées par défaut**.
- **Maintenance** : plans périodiques (tous les N jours ou N utilisations) et **signalements** de problème par
  n'importe quel membre, avec photos. Le traitement d'un signalement demande la permission
  `inventory.issue.handle`, donnée par défaut au rôle **Lab Manager** (et au **Bureau**).
- **Étiquettes QR** : code court par objet (`A-…`) ; scanner l'étiquette ouvrira la fiche de l'objet (avec les
  écrans).
- **Formations conseillées** pour un objet : indicatives uniquement, aucun blocage.
- Import/export CSV des objets, des consommables et des emplacements, et actions groupées (modifier, déplacer,
  changer l'état, supprimer ou restaurer jusqu'à 500 objets à la fois).

Permissions déjà déclarées : voir `inventory.*` dans le [catalogue](../roles/details.md#catalogue-des-permissions).
