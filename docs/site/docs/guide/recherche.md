---
title: Rechercher
description: Utiliser la barre de recherche principale et la page de résultats.
---

# Rechercher

La **barre de recherche** en haut de l'intranet (« Rechercher (projets, objets, membres…) ») cherche dans tous
les modules à la fois : membres, projets, objets et lieux de l'inventaire, événements, fiches d'emprunt, clients,
fournisseurs, devis, factures et achats.

## Dans la barre

1. Saisissez au moins **2 caractères**. Les résultats apparaissent sous la barre après une courte pause de frappe.
2. Les résultats sont **regroupés par type** (Membres, Projets, Objets…), le groupe le plus pertinent en premier.
3. Cliquez sur un résultat, ou utilisez les flèches **↑** / **↓** puis **Entrée**, pour ouvrir sa page.
   **Échap** ferme la liste.
4. La dernière ligne, **Voir tous les résultats** (ou **Entrée** sans sélection), ouvre la page de résultats.

La recherche tolère les fautes de frappe (« perceuze » trouve « Perceuse »), ignore les accents et les majuscules
(« evenement » trouve « Événement ») et complète le dernier mot (« perc » trouve « Perceuse »). Les codes exacts
sont aussi reconnus : code d'étiquette d'un objet (`A-7K3QZ0MD`), numéro de facture (`F-PAR-2026-0001`).

## Page de résultats

La page **Résultats de recherche** (`/app/search`) affiche jusqu'à 20 résultats par page, du plus pertinent au
moins pertinent, avec **Page précédente** / **Page suivante**. Cochez un ou plusieurs types (par exemple
**Objets** et **Lieux**) puis cliquez sur **Rechercher** pour limiter les résultats.

## Ce que vous voyez

Vous ne voyez que ce que vous avez le droit de consulter :

- **Membres** : tout membre connecté voit les noms d'affichage (aucune autre donnée personnelle n'est cherchable) ;
- **Événements** : les événements publics, et les événements privés auxquels vous êtes invité (directement ou par
  un rôle), que vous avez créés ou que vos permissions vous permettent de voir ;
- **Fiches d'emprunt** : vos propres fiches (emprunteur ou créateur) et celles de votre périmètre. Le nom d'un
  emprunteur externe n'est jamais cherchable : sa fiche apparaît « Sans titre » ;
- **Projets** : les projets dont vous êtes membre et ceux de votre périmètre ;
- **Inventaire** et **Finances** : selon vos permissions de lecture (site, projet). Un client ou fournisseur
  particulier n'est cherchable que par son code comptable.

Une modification apparaît dans la recherche quelques secondes après avoir été enregistrée. Si la barre affiche
« La recherche est indisponible pour le moment. », réessayez plus tard ; les listes de chaque module restent
utilisables.

:::note Administrateurs
Un administrateur (permission `settings.organization.update`) peut demander une reconstruction complète de
l'index de recherche avec `POST /v1/search/reindex`, par exemple après une restauration de données.
:::
