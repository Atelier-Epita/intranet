---
title: Membres — tâches courantes
sidebar_label: Tâches courantes
description: Créer, rechercher, modifier, importer, exporter et faire partir des membres.
---

# Membres : tâches courantes

Tout se passe dans le menu **Membres** (`/app/members`). Les boutons n'apparaissent que si vous avez la
permission correspondante (voir [détails](./details.md#permissions)). Les noms d'opérations de
l'[API Members](/dev/api/members) sont indiqués entre parenthèses pour les scripts.

## Créer un membre

Permission : `members.member.create`.

1. Dans **Membres**, cliquez sur **Nouveau membre** (`/app/members/new`).
2. Remplissez au minimum **Prénom** et **Nom** ; éventuellement **Nom d'usage**, **Pronoms**,
   **E-mail personnel**, **Téléphone**, **Date de naissance**, **Langue**, **Statut** (« Par défaut » =
   `active`), **Pôles** et **Sites**.
3. Cliquez sur **Nouveau membre** en bas du formulaire (*createMember*). L'intranet crée l'adresse
   `prenom.nom@<domaine>` (accents retirés ; `prenom.nom2`… si elle existe déjà), le compte Google Workspace,
   puis le compte de connexion (Keycloak) relié à Google.
4. Le message « Membre créé. Adresse Workspace : … » s'affiche avec le lien **Ouvrir la fiche**.
5. Le **Mot de passe Workspace initial** n'est affiché qu'**une seule fois** : cliquez sur **Afficher** ou
   **Copier**, puis transmettez-le au membre ; il devra le changer à sa première connexion.
6. **Créer un autre membre** vide le formulaire.

L'adhésion de l'année scolaire en cours est ouverte automatiquement.

Si Google ou Keycloak ne répond pas, la création est mise en attente (« création en échec ») au lieu d'être
perdue : l'écran indique l'étape en échec et propose **Relancer la création** ; les étapes déjà faites ne sont
pas refaites (*retryProvisioning*).

:::note Bientôt
La liste des créations en échec (pour les relancer plus tard) n'a pas encore d'écran : elle n'est disponible
que via l'API.
:::

## Redemander le formulaire d'accueil

Permission : `members.member.update`. Sur la fiche du membre, onglet **Profil**, cliquez sur
**Redemander le formulaire d'accueil** (*requestOnboarding*). Il s'affichera à sa prochaine visite ; le bouton indique
**Formulaire d'accueil en attente** jusque-là. Les nouveaux membres le reçoivent automatiquement.

## Rechercher et filtrer

La liste (*listMembers*) affiche 25 membres par page (**Page précédente** / **Page suivante**) avec les
colonnes **Nom**, **Adresse Workspace**, **Statut**, **Pôles** et **Sites**.

- **Rechercher un membre** (« Nom ou adresse e-mail… ») : à partir de 2 caractères, début des mots du prénom,
  du nom, du nom d'usage ou de l'adresse Workspace, sans tenir compte des majuscules ni des accents
  (« jean dup » trouve « Jean Dupont »).
- Listes **Statut**, **Pôle** et **Site** (« Tous » par défaut).

Vous ne voyez que les membres que vos permissions vous autorisent à lire.

:::note Bientôt
Les membres en cours de départ n'apparaissent pas dans la liste. Le filtre « membres supprimés » existe dans
l'API (permission `members.member.delete`) mais pas encore à l'écran.
:::

## Consulter une fiche

Cliquez sur le nom d'un membre (`/app/members/<identifiant>`). La fiche affiche le nom, le statut et
cinq onglets : **Profil**, **Historique**, **Mandats**, **Formations**, **Adhésions**. Le lien
**Retour à la liste des membres** ramène à la liste.

Les **Informations privées** (e-mail personnel, téléphone, date de naissance) sont masquées : cliquez sur
**Afficher**. Pour un autre membre que vous, il faut `members.member.read_private` et une
[validation par second facteur](../roles/mode-admin.md#validation-par-second-facteur) récente (bouton
**Valider mon identité** si besoin). Chaque consultation est enregistrée dans le journal d'audit.

## Modifier un profil

Onglet **Profil** → section **Modifier le profil** → **Modifier**, puis **Enregistrer** (*updateMember*).
Seuls les champs modifiés sont envoyés.

- Prénom, nom, pôles et sites : `members.member.update`.
- Nom d'usage, pronoms, langue, e-mail personnel, téléphone, date de naissance : le membre lui-même
  ou `members.member.update`.
- Pour modifier les informations privées, affichez-les d'abord (**Afficher**) ; sinon le formulaire
  ne les propose pas.
- **Statut** : choisissez-le dans la liste puis **Changer le statut** (*setMemberStatus*,
  `members.member.update`).

## Mandats et formations

- **Mandat** (onglet **Mandats**, *createMandate*) : section **Ajouter un mandat**, avec **Poste** (texte
  libre, ex. « Trésorier », 64 caractères max), **Début** et **Fin** (facultative), puis **Ajouter un
  mandat**. Un mandat peut être supprimé (**Supprimer**). Permission `members.member.update`.
- **Valider une formation** (onglet **Formations**, *validateTraining*) : choisissez la **Formation** ; la
  **Date de validation** est aujourd'hui si vide (jamais dans le futur). L'échéance est calculée avec la durée
  de validité du type. Permission `members.training.validate`. Une formation valide peut être révoquée
  (**Révoquer**) ; elle apparaît alors « Expirée ou révoquée ».
- Les types de formation se gèrent dans [Administration → Formations](../administration.md#gérer-les-types-de-formation).

:::note Bientôt
La liste des formations bientôt expirées (*listExpiringTrainings*, 30 jours par défaut) n'a pas encore
d'écran.
:::

## Actions groupées

1. Cochez des membres dans la liste (la case de l'en-tête sélectionne toute la page). La sélection est
   conservée quand vous changez de page, mais vidée si vous modifiez la recherche ou un filtre.
2. Une barre **Actions groupées** apparaît (« N membres sélectionnés ») : choisissez l'**Action** parmi
   **Changer le statut**, **Définir les pôles**, **Définir les sites** (`members.member.update`),
   **Lancer le départ** ou **Restaurer** (`members.member.delete`).
3. Complétez la valeur demandée et cliquez sur **Appliquer** (*bulkMembers*, 200 membres au maximum).

Chaque membre est vérifié et traité séparément : le résultat indique le nombre de membres mis à jour et
la liste des échecs. **Définir les pôles** et **Définir les sites** remplacent les valeurs existantes.

## Importer et exporter (CSV)

- **Import** (*importMembersCSV*, `members.member.create`) : cliquez sur **Importer (CSV)**. Le panneau
  **Import CSV** rappelle le format (**Format attendu du fichier**). Choisissez le **Fichier CSV**
  (1 Mio et 500 lignes max), puis **Vérifier le fichier** : c'est une simulation, rien n'est créé.
  S'il n'y a aucune erreur, cliquez sur **Importer N membres**. Sinon, chaque erreur est listée
  (« Ligne …, colonne … »). Format détaillé : [import CSV](../import-csv.md#membres).
- **Export** (*exportMembersCSV*) : bouton **Exporter (CSV)**, permission sensible `members.member.export`
  (second facteur requis). Le fichier `members.csv` reprend la recherche et les filtres en cours. Chaque export
  est enregistré dans l'audit.

## Faire partir un membre

En bas de la fiche, section **Départ** :

1. **Lancer le départ** puis **Confirmer : Lancer le départ** (*deleteMember*, `members.member.delete`) :
   le compte Google est suspendu, la connexion désactivée et l'effacement programmé dans 15 jours. La fiche
   affiche « Départ en cours : effacement prévu le … ».
2. **Annuler le départ** avant l'échéance (*restoreMember*) : les comptes sont réactivés.
3. **Effacer immédiatement** (option « forcer ») : permission sensible `members.member.force_delete`.
   Il faut saisir le nom du membre pour confirmer ; l'action est irréversible.

Le détail de ce qui est conservé ou effacé est dans [départ et effacement](./details.md#départ-et-effacement).
