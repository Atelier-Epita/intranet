---
title: Formats d'import CSV
description: Format des fichiers CSV acceptés par l'intranet, module par module.
---

# Formats d'import CSV

## Règles communes

- Encodage **UTF-8** (un BOM est accepté : les fichiers enregistrés par Excel ou LibreOffice conviennent).
- Séparateur **virgule `,` ou point-virgule `;`** (détecté automatiquement).
- **Ligne d'en-tête obligatoire** ; l'ordre des colonnes est libre et les noms de colonnes ne tiennent pas
  compte des majuscules.
- Les valeurs multiples d'une cellule sont séparées par une **barre verticale** `|`.
- Le fichier est **entièrement vérifié avant toute création** : s'il contient une erreur, rien n'est importé
  et chaque erreur est indiquée avec son numéro de ligne et sa colonne.
- Utilisez le mode **simulation** pour vérifier un fichier sans rien créer (bouton **Vérifier le fichier**
  à l'écran).

Dans les exports, les cellules qui commencent par `=`, `+`, `-` ou `@` sont préfixées d'une apostrophe
pour éviter l'exécution de formules dans les tableurs.

## Membres

Fichier de **1 Mio** et **500 lignes** au maximum. Permission `members.member.create`.
À l'écran : **Membres** → **Importer (CSV)** → **Fichier CSV** → **Vérifier le fichier**, puis
**Importer N membres** (voir [tâches courantes](./membres/taches.md#importer-et-exporter-csv)).
Le bouton **Format attendu du fichier** du panneau rappelle le tableau ci-dessous.

| Colonne | Obligatoire | Format |
|---|---|---|
| `first_name` | oui | texte, 64 caractères max |
| `last_name` | oui | texte, 64 caractères max |
| `personal_email` | non | adresse e-mail |
| `phone` | non | chiffres, espaces et `+ . - ( )`, 6 à 24 caractères |
| `poles` | non | liste séparée par `\|` parmi `tech`, `velo`, `textile`, `mecanique`, `impression_3d`, `communication` |
| `site` | non | identifiant de site (minuscules, chiffres, `-`, `_`) |
| `status` | non | clé d'un statut existant (par défaut `actif`) |

Exemple (séparateur `;`) :

```csv
first_name;last_name;personal_email;phone;poles;site;status
Ada;Lovelace;ada@example.org;+33 6 12 34 56 78;tech|impression_3d;paris;actif
Jean;Dupont;;;velo;strasbourg;
```

Chaque ligne valide est ensuite traitée comme une [création de membre](./membres/taches.md#créer-un-membre) :
le rapport indique pour chaque ligne l'identifiant du membre créé, ou l'identifiant de la création en échec à
relancer, avec le code d'erreur. À l'écran, vous voyez le nombre de membres importés et les lignes en échec
(« Ligne … : échec (…) »).

:::note Export
L'export CSV des membres (bouton **Exporter (CSV)**, fichier `membres.csv`) contient les colonnes `id`, `first_name`, `last_name`, `display_name`,
`workspace_email`, `personal_email`, `phone`, `poles`, `site`, `status`, séparées par des virgules.
:::

## Autres modules

Le module inventaire (objets, consommables, emplacements) aura lui aussi un import et un export CSV. Il est
encore en développement : ses formats provisoires sont décrits (en anglais) dans la
[référence des formats CSV](../dev/csv-formats.md#inventory) et seront repris ici à la sortie du module.
