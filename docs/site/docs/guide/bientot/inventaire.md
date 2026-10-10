---
title: Inventaire
sidebar_label: Inventaire
description: "Objets, emplacements, stock et étiquettes QR."
---

# Inventaire

La page **Inventaire** rassemble les outils, consommables et machines. Ouvrez un objet pour consulter sa
fiche, son historique et ses étiquettes.

## Fonctions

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
- **Étiquettes QR** : code court par objet (`A-…`) ; scanner l'étiquette ouvre la fiche de l'objet.
- **Formations conseillées** pour un objet : indicatives uniquement, aucun blocage.
- Import/export CSV des objets, des consommables et des emplacements, et actions groupées (modifier, déplacer,
  changer l'état, supprimer ou restaurer jusqu'à 500 objets à la fois).

Permissions déjà déclarées : voir `inventory.*` dans le [catalogue](../roles/details.md#catalogue-des-permissions).

## Choisir et imprimer une étiquette

Dans la fiche de l'objet, ouvrez l'onglet **Étiquette**, puis choisissez le format correspondant à votre support.

| Format | Dimensions | Contenu |
|---|---|---|
| Mini | 20 × 20 mm | QR et code complet ; très petits outils ou étiquette attachée |
| Petit outil | 40 × 20 mm | QR, code, nom et logo de L'Atelier |
| Outil moyen | 62 × 29 mm | QR, code, logo, nom, site et emplacement |
| Grand outil / machine | 90 × 50 mm | Les mêmes informations, plus catégorie, marque/modèle et numéro de série si renseignés |

L'aperçu suit le format choisi. **Télécharger le SVG** permet d'imprimer avec votre logiciel habituel ;
utilisez une échelle de **100 %**. Avec la permission d'impression, choisissez le nombre d'exemplaires puis
**Imprimer l'étiquette** : le même format est envoyé à la file des imprimantes.

Le code court reste toujours entier. Les noms longs passent sur plusieurs lignes et peuvent être abrégés
selon l'espace disponible. Tous les formats sont en noir et blanc et conservent une marge blanche autour
du QR. Si l'adresse du QR est trop longue pour le format choisi, sélectionnez un format plus grand.
