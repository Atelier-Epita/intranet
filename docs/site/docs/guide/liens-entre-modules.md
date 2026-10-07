---
title: Liens entre les modules
description: Comment les modules de l'intranet s'articulent entre eux.
---

# Liens entre les modules

```mermaid
flowchart LR
  M[Membres] -- identité, sites --> R[Rôles et permissions]
  R -- contrôle chaque action --> ALL((Tous les modules))
  ALL -- chaque modification --> A[Journal d'audit]
  M -- formations conseillées --> I[Inventaire]
  I -- objets empruntés --> E[Emprunts]
  E -- état « emprunté » --> I
  I -- réservation de machine --> Ev[Événements]
  P[Projets] --> Ev
  P --> I
  P --> F[Finances]
  F -- achats reçus --> I
  D[Machines] -- clés d'API --> R
```

| De | Vers | Lien |
|---|---|---|
| Membres | Rôles | Les rôles sont attribués aux membres ; un rôle global peut suivre un rôle Keycloak. Les attributions apparaissent dans l'historique du membre. |
| Membres | Rôles | Quand un membre est effacé, ses clés d'API sont révoquées, ses rôles retirés et son historique de connexion supprimé. |
| Rôles | Tous | Chaque action est vérifiée : permission + ressource ([ARN](./roles/arn.md)) + site/projet parent. |
| Tous | Audit | Chaque modification, lecture sensible et appel par clé d'API est enregistré. |
| Membres | Inventaire, Emprunts | Les formations validées sont comparées aux formations conseillées d'un objet (avertissement seulement). *(à venir)* |
| Emprunts | Inventaire | Sortie et retour d'un emprunt changent l'état des objets. *(à venir)* |
| Inventaire | Événements | Un événement peut réserver des objets (machines). *(à venir)* |
| Projets | Inventaire, Événements, Finances | Un projet regroupe ses objets, consommables (coûts), événements, devis, factures et achats (finances : *à venir*). |
| Machines | Rôles | Les appareils utilisent des clés d'API personnelles ou de projet. *(à venir)* |
