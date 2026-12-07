---
title: Emprunts (en cours)
sidebar_label: Emprunts
description: Module des fiches d'emprunt, en cours de développement.
---

# Emprunts

:::caution En cours de développement
Le service des emprunts est en cours d'écriture, mais il n'est pas encore disponible dans l'intranet : l'entrée
**Emprunts** du menu affiche seulement « bientôt disponible ». Cette page décrit ce qui est prévu ; la plupart de
ces règles sont déjà programmées côté serveur.
:::

## Le déroulé d'un emprunt

La fiche d'emprunt papier devient numérique :

1. **Créer une fiche** (brouillon) : l'emprunteur, le site, les objets et la date de retour (un an maximum).
   Seuls les objets **disponibles** du site peuvent être choisis.
2. **Photos au départ** : les QR codes visibles sur les photos proposent automatiquement les objets
   correspondants. Ces propositions restent toujours modifiables.
3. **Signature** de l'emprunteur à l'écran : la fiche passe « en attente de validation ».
4. **Validation** par un membre autorisé (un membre qui emprunte peut valider sa propre fiche). Les objets passent
   alors à l'état « emprunté » dans l'[inventaire](./inventaire.md).
5. **Rappels automatiques** un jour avant la date de retour puis en cas de retard (délais réglables), si l'emprunteur a un moyen de
   contact.
6. **Retour**, éventuellement partiel, avec photos et remarque sur l'état. Les objets rendus redeviennent
   disponibles ; quand tout est rendu, la fiche est « rendue ».

Une fiche peut être annulée tant qu'elle n'est pas validée.

## Les emprunteurs

- **Membres** : leur profil est réutilisé, aucune pièce d'identité n'est demandée.
- **Non-membres** (étudiants et personnel de l'EPITA, personnes extérieures) : une photo de pièce d'identité
  est obligatoire avant la signature. Le nom, le prénom et la date de naissance sont lus automatiquement sur la
  **CNI française (modèle 2021+)** et la **carte étudiante EPITA** ; les autres documents sont acceptés en photo
  avec saisie manuelle. Les champs lus restent toujours modifiables.
- Pas de caution.

## Protection des données

- Les données d'identité des non-membres et la photo de la pièce sont **chiffrées**, séparément du reste de
  l'intranet.
- Consulter une pièce d'identité demande une permission particulière et une **validation récente par second facteur** ;
  chaque consultation est enregistrée dans le journal d'audit.
- La photo de la pièce et les coordonnées sont supprimées **1 jour après le dernier retour** (ou l'annulation) ;
  le nom et la date de naissance sont archivés **5 ans** par défaut, puis effacés définitivement.
- Tant qu'un objet n'est pas rendu, l'identité de l'emprunteur est conservée.
