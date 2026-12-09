---
title: Glossaire
description: Définitions des termes utilisés dans l'intranet.
---

# Glossaire

- **Adhésion** : Période d'appartenance à l'association, une par année scolaire (septembre à août par défaut). Voir [membres](./membres/details.md#adhésions).
- **ARN** : Identifiant d'une ressource, de la forme `atl:<module>:<site>:<type>/<id>`. Voir [les ARN](./roles/arn.md).
- **Attribution** : Lien entre un rôle et une personne ou une clé d'API. Origine « manuelle » ou « keycloak ».
- **Audit (journal d')** : Registre infalsifiable de toutes les actions. Voir [audit](./audit.md).
- **Autorisation (grant)** : Une permission donnée sur un ensemble de ressources, au sein d'un rôle.
- **Catégorie (ventes)** : Groupe de produits qui définit leurs attributs (taille, couleur…). Voir [ventes](./ventes.md#catégories).
- **Clé d'API** : Secret `atl_<préfixe>_<secret>` permettant à un programme d'agir au nom d'une personne ou d'un projet. Voir [clés d'API](./profil/cles-api.md).
- **Création en échec (provisioning)** : Création de membre interrompue par une erreur de Google ou Keycloak, à relancer.
- **Effacement** : Suppression définitive des données d'identité d'un membre, avec destruction de sa clé de chiffrement.
- **Keycloak** : Serveur d'authentification de l'association ; la connexion passe par Google.
- **Lot** : Produit composé d'autres produits vendus ensemble. Voir [ventes](./ventes.md#lots).
- **Mandat** : Poste au bureau occupé par un membre pendant une période.
- **Mode administrateur** : Interrupteur activant les permissions élevées. Voir [mode administrateur](./roles/mode-admin.md).
- **Passkey (clé d'accès)** : Second facteur WebAuthn (empreinte, visage, code de l'appareil, clé de sécurité) enregistré dans votre profil. Voir [authentification à deux facteurs](./profil/index.md#authentification-à-deux-facteurs).
- **Permission** : Action élémentaire nommée `<module>.<objet>.<action>`. **Élevée** : seulement en mode administrateur. **Sensible** : validation récente par second facteur requise.
- **Pôle** : Étiquette thématique d'un membre (Tech, Vélo, Textile, Mécanique, Impression 3D, Communication). Ne donne aucun droit.
- **Rôle** : Ensemble nommé d'autorisations, global ou de projet.
- **Second facteur** : Clé d'accès ou application TOTP qui confirme votre identité avant une action sensible (validation valable 15 minutes). Voir [validation par second facteur](./roles/mode-admin.md#validation-par-second-facteur).
- **Site** : Lieu de l'association (`paris`, `strasbourg`) ; presque toutes les données y sont rattachées.
- **SKU** : Référence unique d'un produit ou d'une variante dans le catalogue des ventes.
- **Statut** : État d'un membre (actif, bureau, alumni…), personnalisable.
- **TOTP** : Code à 6 chiffres renouvelé toutes les 30 secondes par une application d'authentification (Aegis, 2FAS, Google Authenticator…), utilisable comme second facteur.
- **Variante** : Déclinaison vendue d'un produit (taille, couleur…), avec sa propre référence. Voir [ventes](./ventes.md#attributs-et-variantes).
- **Workspace** : Google Workspace de l'association ; chaque membre y a un compte `prenom.nom@…`.
