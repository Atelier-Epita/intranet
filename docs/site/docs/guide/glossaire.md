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
- **Clé d'API** : Secret `atl_<préfixe>_<secret>` permettant à un programme d'agir au nom d'une personne ou d'un projet. Voir [clés d'API](./profil/cles-api.md).
- **Création en échec (provisioning)** : Création de membre interrompue par une erreur de Google ou Keycloak, à relancer.
- **Effacement** : Suppression définitive des données d'identité d'un membre, avec destruction de sa clé de chiffrement.
- **Keycloak** : Serveur d'authentification de l'association ; la connexion passe par Google.
- **Mandat** : Poste au bureau occupé par un membre pendant une période.
- **Mode administrateur** : Interrupteur activant les permissions élevées. Voir [mode administrateur](./roles/mode-admin.md).
- **Passkey** : Clé d'accès WebAuthn (empreinte, code de l'appareil, clé de sécurité) utilisée pour la validation renforcée.
- **Permission** : Action élémentaire nommée `<module>.<objet>.<action>`. **Élevée** : seulement en mode administrateur. **Sensible** : passkey récente requise.
- **Pôle** : Étiquette thématique d'un membre (Tech, Vélo, Textile, Mécanique, Impression 3D, Communication). Ne donne aucun droit.
- **Rôle** : Ensemble nommé d'autorisations, global ou de projet.
- **Site** : Lieu de l'association (`paris`, `strasbourg`) ; presque toutes les données y sont rattachées.
- **Statut** : État d'un membre (actif, bureau, alumni…), personnalisable.
- **Workspace** : Google Workspace de l'association ; chaque membre y a un compte `prenom.nom@…`.
