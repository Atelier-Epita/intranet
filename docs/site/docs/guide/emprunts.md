---
title: Emprunts
sidebar_label: Emprunts
description: Créer, signer, valider et rendre une fiche d'emprunt.
---

# Emprunts

## Emprunter

1. **Nouvel emprunt** → **Emprunteur** : vous-même, un autre membre ou une personne externe.
2. **Objets** : cherchez-les ou scannez leur QR code. Ils doivent être disponibles et sur le même site.
3. **Retour** : date prévue (un an au plus), motif et projet ; puis **Créer la fiche**.
4. Ajoutez des photos de sortie ; les QR codes visibles proposent les objets manquants.
5. **Faire signer la fiche** : l'emprunteur signe le PDF dans Documenso, **Sur cet appareil** ou **Sur son téléphone**
   (QR code), sans créer de compte. Si vous créez la fiche d'un autre membre, il signe depuis son propre compte, ou au
   comptoir avec une personne qui gère les emprunts (`borrowing.sheet.update`). **Modifier la fiche** annule la demande de signature.
6. Une personne autorisée clique sur **Valider la sortie** (`borrowing.sheet.approve`). Un membre valide lui-même sa
   propre fiche. Les objets passent à « Emprunté ».

Statuts : Brouillon → En attente de signature → En attente de validation → En cours → Partiellement rendu → Rendu. Une
fiche peut être annulée tant que la sortie n'est pas validée ; elle l'est automatiquement après 14 jours sans
modification.

Une photo ne peut être supprimée que par la personne qui l'a ajoutée, tant que la fiche est un brouillon. La fiche signée
et son certificat ne peuvent pas être supprimés.

## Rendre

**Retour des objets** : cochez ou scannez les objets, ajoutez photos et état. Le retour peut être partiel. Un rappel part
un jour avant la date prévue, puis en cas de retard. La fiche signée et son certificat sont dans l'historique.

## Personnes externes

**Personnes externes** (`borrowing.person.manage`). Une photo de pièce d'identité et le consentement sont obligatoires.
L'identité est lue automatiquement sur la CNI récente et la carte étudiante EPITA ; vérifiez-la.

- Lire l'identité ou la photo demande `borrowing.identity.read` et un
  [second facteur](./roles/index.md#second-facteur) récent ; chaque consultation est auditée.
- La photo et les coordonnées sont supprimées 1 jour après le retour complet ; le nom et la date de naissance sont
  archivés 5 ans.

La **fiche signée** et son certificat sont la preuve du prêt : l'association les conserve 5 ans après le retour complet,
même si le compte de l'emprunteur est effacé, puis ils sont supprimés. Après l'effacement, seules les personnes qui ont
`borrowing.identity.read` peuvent les ouvrir.
