---
title: Ventes
sidebar_label: Ventes
description: Tenir le catalogue des produits vendus par L'Atelier, les promotions, saisir les commandes des clients et générer leurs devis et factures.
---

# Ventes

Le menu **Ventes** (`/app/sales`) rassemble ce que L'Atelier vend : vêtements brodés ou floqués, pièces imprimées en
3D, découpes, prestations… Cette version couvre le **catalogue**, les **promotions**, les **commandes** (avec leurs devis et leurs factures
générés dans Finances) et la **production** : le projet d'une commande, une fiche par pièce à fabriquer, leurs tâches, leurs codes-barres et leurs étiquettes. Les **échecs et reprises**, les **designs en lot** et le **suivi des achats avec la marge** sont décrits plus bas ; le **tableau de bord** du responsable et la **réservation du stock** sont décrits plus bas. Les boutons n'apparaissent que si vous avez le droit
correspondant. Les noms d'opérations de l'[API Sales](/dev/api/sales) sont indiqués entre parenthèses.

Le module a jusqu'à six onglets : **Commandes**, **Production**, **Tableau de bord** (réservé aux gestionnaires), **Produits**, **Catégories** et **Promotions**.

## Aperçu

- Un **produit** est ce qui figurera sur une commande : un **article** (objet vendu tel quel ou fabriqué), une
  **prestation** (travail facturé à l'unité ou à l'heure) ou une **création** (fichier ou motif réalisé pour le
  client). Il a un prix de vente HT, un taux de TVA et, en option, une référence (SKU), un coût de revient, une
  unité et une description reprise sur les devis.
- Une **catégorie** (Textile, Impression 3D…) définit les **attributs** de ses produits : taille, couleur,
  matière, dimensions… Un attribut a un type (texte, nombre, liste de choix, oui / non, date) et peut être
  obligatoire.
- Une **variante** est une combinaison vendue d'un produit, par exemple un t-shirt en taille M et en noir. Elle a
  sa propre référence, un écart de prix éventuel et peut être liée à un article de stock.
- Un **lot** regroupe d'autres produits vendus ensemble (un coffret, un kit), avec leurs quantités.
- Des **fichiers** (motifs de broderie, modèles 3D, textes pour le devis, références visuelles) peuvent être joints
  à un produit.

## Commandes

L'onglet **Commandes** (`/app/sales/orders`) liste les commandes des sites dont vous avez la lecture
(*listOrders*) : numéro, client, objet, statut, montant TTC et date. Les filtres **Site**, **Statut** et la
recherche (numéro, objet, client) se combinent. Chaque commande porte un numéro du type `C-PARIS-2026-0001`
(site, année, ordre).

### Saisir une commande

**Nouvelle commande** (permission `sales.order.create` sur le site) ouvre l'éditeur (*createOrder*) :

1. choisissez le **Site** (il ne pourra plus changer), le **Client** (créé dans Finances), l'**Objet**, une
   **Date de livraison** souhaitée et des notes ;
2. **Ajouter une ligne** : cherchez un produit du catalogue, choisissez sa variante et la quantité. Le prix, la
   TVA et la description viennent du catalogue et peuvent être modifiés ligne par ligne ; **Ligne libre** permet
   de saisir une prestation hors catalogue. Une **remise** en pourcentage peut être appliquée à une ligne ;
3. choisissez la **provenance** de chaque ligne : **Revendu** (L'Atelier fournit l'article), **Fourni par le
   client** (le client apporte la pièce : le prix de l'article est à 0, seul le travail est facturé) ou
   **Prestation seule** ;
4. les **attributs** obligatoires de la catégorie doivent être renseignés sur chaque ligne ;
5. **Enregistrer** : la commande est créée en **Brouillon** et les totaux (HT, TVA par taux, TTC) sont calculés.

Un **lot** ajouté à la commande apparaît comme une ligne d'en-tête suivie des lignes de ses composants, au prix de
0 : seul le prix du lot est facturé. Une commande brouillon peut être modifiée librement ou **supprimée**.

### Stock réservé

Une ligne **revendue** (`Revendu`) dont le produit est lié à un **article de stock** de l'inventaire (un
consommable : sweats blancs, fil, boutons…) réserve ce stock dès que la commande est **confirmée**, pour que les mêmes
pièces ne soient pas promises deux fois. La section **Stock réservé** de la fiche de commande montre, pour chaque
ligne concernée, le besoin, la quantité **réservée** et la quantité **manquante** :

- **Réservé** : tout le besoin est tenu en réserve. Dans l'inventaire, l'article affiche alors la quantité
  **réservée** et la quantité **disponible** (stock moins réservations) ; une sortie manuelle ne peut pas entamer ce
  qui est réservé (message « Le stock restant est réservé pour des commandes »).
- **Partiel** : le stock ne suffit pas. Ce qui existe est réservé et la quantité manquante devient un **besoin
  d'achat** du projet de la commande (type consommable), ouvert dès que le projet existe et rattaché à la ligne dans
  la trace des achats. Quand le stock arrive, **Actualiser le stock** réserve le reste ; le besoin déjà ouvert
  n'est pas modifié.
- **Consommé** : à la **livraison** de la commande, la quantité réservée sort du stock (un mouvement de sortie
  portant la référence de la réservation). **Libéré** : une annulation, ou une ligne retirée ou changée par un
  avenant, rend le stock.
- **À réessayer** : l'inventaire n'a pas pu être joint ou a refusé (droit manquant, article qui n'est pas un
  consommable) ; la cause est affichée et **Actualiser le stock** (ou le prochain changement de la commande) réessaie.
  La commande, elle, est bien confirmée.

Les droits : la réservation est faite avec vos droits, il faut donc `inventory.stock.reserve` (Bureau, Trésorier et Lab
Manager) ; **Actualiser le stock** demande `sales.order.update`. Une quantité vendue est comptée en unité de l'article
de stock (1 pièce vendue = 1 unité). Les lignes d'un brouillon ne réservent rien.

## Tableau de bord

L'onglet **Tableau de bord** (`/app/sales/dashboard`, permission `sales.dashboard.read`, Bureau et Trésorier) donne
la vue du responsable sur les commandes **en cours** (confirmées, en production ou prêtes) des sites que votre
permission couvre. Il se met à jour toutes les minutes.

- Les **tuiles** résument : commandes en cours, avancement global, commandes **en retard** (date de livraison
  passée et production non terminée), pièces **bloquées** (pièce ouverte dont une tâche a échoué), pièces en échec
  avec le **taux de reprise**, tâches à faire, terminées et en échec.
- Le tableau **Commandes en cours** liste, les plus urgentes d'abord (retards, puis date de livraison), le statut, la
  livraison, l'avancement, les échecs et pièces bloquées et la **marge** (chiffre d'affaires moins achats liés).
  Le numéro de commande ouvre la page Production filtrée sur cette commande, d'où l'on corrige : ajouter ou
  remplacer une pièce, la déclarer en échec ou réassigner une tâche.
- **Charge par personne** compte les tâches à faire et en cours de chaque personne (les tâches sans responsable
  sont regroupées) ; **Activité récente** affiche les derniers événements (qui a fait quoi, quand).

## Promotions sur une commande

**Appliquer une promotion** propose les promotions actives, ou accepte un **code**. Les remises s'affichent par
promotion et sont réparties sur les lignes concernées. Une promotion exclusive ne se cumule avec aucune autre ;
la date de validité et le montant minimum de commande sont vérifiés. La commande garde une copie de la
promotion appliquée : la modifier ou la supprimer plus tard ne change pas les commandes existantes.

### Suivre une commande

Une commande passe par les statuts **Brouillon**, **Confirmée**, **En production**, **Prête**, **Livrée** puis
**Clôturée** ; elle peut être **Annulée** avant la livraison. Le bouton principal de la fiche propose l'étape
suivante :

- **Confirmer** (permission `sales.order.confirm`) valide la commande ; elle n'est plus supprimable ;
- **Annuler la commande** (permission `sales.order.cancel`) l'arrête ; une commande annulée ou clôturée est
  verrouillée ;
- les autres étapes (**Passer en production**, **Prête**, **Livrée**, **Clôturer**) demandent la permission de
  modification.

Une commande confirmée peut encore être **modifiée** : l'éditeur demande alors un **Motif**, la commande passe à
la révision suivante et l'onglet **Révisions** conserve l'état précédent, avec son motif, son auteur et sa date.

### Devis et factures

Depuis une commande, **Générer un devis** (*createOrderQuote*) crée un **brouillon de devis** dans
[Finances](./finances.md), à compléter et à envoyer depuis ce module. **Générer une facture** (*createOrderInvoice*)
crée un **brouillon de facture** ; trois modes sont proposés :

- **Totale** : tout ce qui n'a pas encore été facturé ;
- **Acompte** : un pourcentage du montant HT (30 %, par exemple), possible seulement avant toute autre facture,
  dans la limite de 100 % au total ;
- **Livraison** : seules les quantités choisies, pour livrer et facturer en plusieurs fois.

Les remises sont réparties au prorata de ce qui est facturé et les acomptes déjà facturés sont déduits (en
totalité sur la dernière facture). Les quantités facturées sont réservées dès la génération : si Finances refuse
le document, elles sont libérées et le message de Finances s'affiche ; si le brouillon de facture est supprimé
dans Finances, elles le sont aussi. Il faut aussi avoir le droit de créer des devis ou des factures dans
Finances. Si un devis est converti en facture depuis Finances, la commande le sait et ne facture que le reste.

L'encadré **Documents** de la commande liste devis, factures et avoirs avec leur numéro, leur statut et les
paiements reçus, tenus à jour automatiquement ; un lien ouvre le document dans Finances. Inversement, les devis
et factures issus d'une commande affichent un lien vers elle.

### Réception des pièces du client

Pour une ligne **Fournie par le client**, **Réception** enregistre la quantité réellement reçue, des notes
(« deux pièces rayées ») et des photos, avant de lancer la fabrication.

## Production

### Produire une commande

Quand une commande est **Confirmée**, le bouton **Créer le projet** de sa fiche (*createOrderProject*, permission de
modification de la commande, plus le droit de créer un projet) fait deux choses :

- il crée dans **Projets** un projet « Commande C-PARIS-2026-0001 — … » dont vous êtes le propriétaire ; la fiche du
  projet renvoie vers la commande, et la fiche de la commande vers le projet ;
- il crée une **fiche de production par unité vendue** : une ligne de 20 sweats donne 20 fiches, qui reprennent les
  attributs de la ligne (taille, couleur…). Les lignes de pure prestation et les lignes libres ne donnent pas de
  fiche ; pour un lot, ce sont ses composants qui sont produits.

La commande passe alors **En production**. Une commande ne peut avoir qu'un projet. Au plus 1000 unités par ligne et
5000 fiches par commande.

Les modèles de tâches du produit sont recopiés dans les fiches : une tâche **par unité** pour chaque fiche, et une
seule tâche **pour la commande** (par exemple « Numériser le dessin du dos ») qui apparaît en tête de la page
Production. Vous pouvez ajouter d'autres tâches à une fiche (*addItemTask*).

Si vous modifiez ensuite la commande (quantité, ligne ajoutée), **Synchroniser la production**
(*syncOrderProduction*) crée les fiches des unités ajoutées et annule les unités en trop dont personne n'a commencé
le travail ; celles déjà commencées restent, le message l'indique.

### La page Production

L'onglet **Production** (`/app/sales/production`, permission `sales.item.read`) liste les fiches. Il s'ouvre depuis la
fiche d'une commande (**Ouvrir la production**) ou depuis le projet, ou directement :

- le champ **Scanner ou saisir un code** retrouve une fiche à partir du code lu par une douchette USB ou saisi à la
  main (`P-7K3QZ0MD`, majuscules ou minuscules) ;
- les filtres **Commande**, **Statut** et **Lots et pièces seules** (cache les pièces rangées dans un lot) ;
- pour chaque fiche : le **code**, la pièce et son rang (« Sweat 3/20 »), ses attributs, son **statut**, son
  avancement (tâches terminées sur total) et son éventuel lot ;
- en haut, une barre d'**avancement** de la commande (pourcentage de pièces terminées) et le décompte des tâches par
  statut, puis les **tâches de la commande**.

Un clic sur une fiche ouvre son panneau : détails et **Notes** (par exemple le texte du devis personnalisé), tâches,
pièces du lot, **Historique**.

### Tâches et statuts

Chaque tâche a un statut : **À faire**, **En cours**, **Terminée** ou **Passée** (*setTaskStatus*, permission
`sales.item.update_task`). Les boutons du panneau permettent de **Démarrer**, **Terminer**, **Passer** ou **Rouvrir**.
Une tâche porte aussi un **responsable** (**M'assigner**), un **texte** libre (la consigne ou le texte du devis) et
des fichiers liés (*updateProductionTask*).

Le statut d'une fiche suit ses tâches : elle est **En cours** dès qu'une tâche a démarré et **Terminée** quand toutes
ses tâches sont terminées ou passées ; rouvrir une tâche rouvre la fiche. Une fiche sans tâche se marque à la main
(**Marquer terminée**). Une commande annulée ou clôturée ne reçoit plus de travail.

### Lots et codes-barres

Chaque fiche a un **code** court (`P-` suivi de huit caractères) qui s'imprime en QR code sur une étiquette. Scanner
le QR code avec le téléphone ouvre l'intranet sur la fiche.

Pour ne pas coller 20 étiquettes, sélectionnez des fiches dans la liste puis **Regrouper dans un lot**
(*createItemGroup*, permission `sales.item.update`) : le lot a son propre code et ses propres tâches (« Emballer le
carton »). En scannant le lot, on voit toutes ses pièces et on peut agir sur **toutes** à la fois en cochant
**Appliquer aux pièces du lot** avant de changer le statut d'une tâche du lot (les tâches de même nom des pièces
suivent), ou sur **une seule** en ouvrant sa fiche. Une pièce peut quitter son lot (**Retirer du lot**) et
**Dissoudre le lot** libère toutes ses pièces ; les fiches et leur historique sont conservés. Une pièce d'un lot
peut toujours recevoir sa propre étiquette.

### Étiquettes

**Imprimer les étiquettes** envoie les étiquettes à l'imprimante de l'atelier (permission `sales.item.print`) : par
défaut les lots et les pièces qui ne sont dans aucun lot, ou les fiches sélectionnées. Choisissez le **Format**
(mini, petit, moyen, grand, comme dans l'inventaire) et le **Nombre d'exemplaires**. **Voir l'étiquette** affiche
l'étiquette à l'écran (*getItemLabel*) ; un format trop petit pour le QR code est refusé.

### Échec et reprise

Une pièce abîmée (tache, trou, broderie ratée) se déclare depuis sa fiche avec **Signaler un échec**
(*reportItemFailure*, permission `sales.item.report_failure`) : indiquez le **motif** (obligatoire) et, si vous le
savez, la **tâche** qui a échoué.

- La fiche passe en **Échec** et garde tout son historique ; elle n'accepte plus de travail.
- Par défaut une **pièce de remplacement** est ouverte dans la même ligne et dans le même lot, avec ses propres
  tâches remises à zéro, un nouveau code et un lien « remplace » vers la pièce échouée. La quantité vendue ne
  change pas : le bouton **Synchroniser la production** n'ajoute rien pour une pièce remplacée.
- Cochez **Racheter la pièce** pour ajouter un besoin « Pièce de remplacement : Sweat 2/20 (M) » au projet, qui
  alimente la demande d'achat. Si le projet refuse le besoin, l'échec est quand même enregistré et un message vous
  invite à ajouter le besoin à la main.
- Décochez **Ouvrir une pièce de remplacement** quand la pièce ne sera pas refaite (le client en a moins).

Un lot ne peut pas échouer : déclarez l'échec sur la pièce concernée. Une pièce échouée d'un lot y reste pour
l'historique mais ne compte plus dans son avancement.

### Designs en lot

Sur la page **Production** filtrée sur une commande, le bouton **Designs** ouvre un panneau qui attache un fichier de design à plusieurs fiches à la fois (*attachDesigns*,
permission `sales.item.update`) :

- **Toute la commande** : un design global (le dessin commun du dos, par exemple) ;
- **Une ligne** : toutes les pièces d'une ligne de commande ;
- **Une sélection** de fiches ;
- **Un fichier par pièce** : collez une liste `code;nom du fichier`, une ligne par pièce ; le nom doit être celui
  d'un fichier des produits de la commande, et les lignes illisibles sont signalées ; chaque pièce reçoit son fichier, et les pièces qui partagent un fichier forment un seul design.

Plusieurs designs différents peuvent coexister dans une commande. Un design se **promeut** en design global ou se
**restreint** à une ligne ou une sélection (*rescopeDesign*) ; une pièce ne perd un fichier que si plus aucun design
ne la concerne. Les pièces ajoutées plus tard par une synchronisation reçoivent les designs globaux et ceux de leur
ligne, et une pièce de remplacement reprend ceux de la pièce échouée. Chaque changement est audité et inscrit à
l'historique des fiches.

### Achats, trace et marge

Pour savoir ce que coûte une commande, rattachez-y ses achats (permission `sales.order.update`) depuis le bouton
**Achats et marge** de la page Production (filtrée sur la commande) : **Lier un achat** accepte une demande d'achat de Finances (le tissu du fournisseur, les
blancs de remplacement) ou un besoin de projet, et peut cibler la commande entière, une ligne ou une pièce. Le
montant HT, le statut et le titre sont lus dans Finances (**Actualiser** relit l'achat une fois facturé) ; un même
achat ne se lie qu'une fois par cible. Les demandes refusées ou annulées ne comptent pas comme un coût.

Avec la permission `sales.dashboard.read` (Trésorier), le même panneau montre :

- la **trace** : pour chaque ligne vendue, les pièces (remplacements et échecs avec leur motif), les achats liés et
  les factures de la commande ;
- la **marge** : chiffre d'affaires HT, achats, marge en euros et en pourcentage, nombre de pièces échouées et
  **taux de reprise**. Les matières prises en stock ne sont pas valorisées dans cette version.

### Historique

L'onglet **Historique** d'une fiche conserve, sans modification possible, qui a fait quoi et quand : création,
changement de statut d'une tâche, responsable, notes, regroupement, annulation.

## Promotions

L'onglet **Promotions** (`/app/sales/promotions`, permission `sales.promotion.read`) liste les règles de remise
(*listPromotions*). **Nouvelle promotion** (permission `sales.promotion.create`, *createPromotion*) demande :

1. un **Nom** et un **Code** facultatif (majuscules, unique ; les vendeurs le saisissent sur la commande) ;
2. le **Type** : **Pourcentage** ou **Montant fixe** ;
3. la **Portée** : toute la commande, une ligne choisie, des produits ou des catégories ;
4. la **période** de validité, le **montant minimum** de commande et le **cumul** (cumulable ou exclusive) ;
5. la case **Active** pour la proposer aux vendeurs.

Une promotion supprimée (permission `sales.promotion.delete`) libère son code et reste 30 jours dans la
**Corbeille**, d'où elle peut être restaurée si son code n'a pas été repris.

## Produits

### Rechercher et filtrer

La liste affiche les produits du catalogue (*listCatalogProducts*) avec leur prix HT, leur type, leur catégorie et leur
état (**Actif** ou **Inactif**). La recherche porte sur le nom, la référence, la référence fournisseur et les
références des variantes (deux caractères au moins). Les filtres **Type**, **Catégorie** et **En vente** se
combinent ; **Corbeille** (droit de suppression) affiche les produits supprimés.

Un produit **inactif** reste dans le catalogue mais ne pourra plus être ajouté à une commande : c'est la façon de
retirer un produit de la vente sans perdre son historique.

### Créer ou modifier un produit

**Nouveau produit** (permission `sales.product.create`) ouvre le formulaire (*createCatalogProduct*) ; un clic sur une
ligne ouvre le produit (*updateCatalogProduct*, permission `sales.product.update`, sinon la fiche est en lecture seule).

1. Renseignez au moins le **Nom** et le **Prix de vente HT** (par exemple `12,50`). La **TVA** est à 20 % par
   défaut ; les taux 10 %, 5,5 %, 2,1 % et 0 % sont proposés.
2. La **Référence (SKU)** est facultative ; elle est passée en majuscules et doit être unique dans tout le catalogue,
   variantes comprises (lettres, chiffres, `.`, `_`, `-`, 40 caractères au plus).
3. Choisissez une **Catégorie** pour faire apparaître ses attributs. Changer de catégorie retire les variantes.
4. Dans **Approvisionnement**, vous pouvez lier un **Fournisseur** (droit de lecture des fournisseurs) et sa
   référence, ainsi qu'un **Article de stock** de l'inventaire pour un article vendu tel quel.
5. **Enregistrer**. Les erreurs s'affichent sous les champs concernés.

### Attributs et variantes

Dans **Attributs**, les valeurs saisies s'appliquent au produit entier. Pour vendre plusieurs déclinaisons,
cochez jusqu'à trois **axes de variantes** (par exemple Taille et Couleur) : ces attributs disparaissent des
valeurs par défaut et se renseignent variante par variante.

Dans **Variantes**, **Ajouter une variante** crée une ligne avec :

- sa **référence**, préremplie avec celle du produit suivie d'un tiret ;
- une valeur pour chaque axe (chaque combinaison n'apparaît qu'une fois) ;
- un **écart de prix HT**, positif ou négatif (`-1,50`), ajouté au prix du produit ;
- un **article de stock** éventuel et une case **Actif**.

Un attribut obligatoire doit être renseigné sur le produit ou, s'il s'agit d'un axe, sur chaque variante.

### Lots

Dans **Contenu du lot**, **Ajouter un produit au lot** permet de chercher un produit, d'indiquer une variante (par
sa référence) et une **Quantité** (de 1 à 1000). Un lot ne peut pas avoir de variantes, ne peut pas contenir un
autre lot ni se contenir lui-même. Un produit qui entre dans un lot ne peut pas être supprimé tant qu'il n'en est
pas retiré.

### Tâches de production

**Tâches de production** décrit le travail à faire pour chaque vente : par exemple « Préparer le fichier » **une
fois par commande** et « Broder » **une fois par unité**, avec des instructions. Ces modèles sont recopiés dans les
fiches de production quand on [crée le projet d'une commande](#produire-une-commande).

### Fichiers du produit

La section **Fichiers** d'un produit existant liste ses fichiers (*listProductAssets*, permission
`sales.asset.read`). Pour en joindre un (permissions `sales.asset.create` et `sales.product.update`) :

1. choisissez son **Usage** : fichier de fabrication, texte pour le devis, référence visuelle ou autre ;
2. choisissez sa **Portée** : toute la commande, une ligne de commande ou chaque unité ;
3. déposez le fichier dans **Joindre un fichier**.

Sont acceptés : PDF, images (converties en webp), SVG, texte, broderie (`dst`, `pes`, `jef`, `exp`) et modèles 3D
(`stl`, `obj`, `3mf`, `step`). Un produit a au plus 100 fichiers. Le menu de chaque ligne permet d'**Ouvrir** le
fichier (lien temporaire), de le **Modifier** (nom, usage, portée, notes) ou de le **Supprimer**.

### Actions groupées

Cochez des produits pour **Mettre en vente**, **Retirer de la vente**, **Changer de catégorie** ou **Supprimer**
(*bulkCatalogProducts*, 200 produits au plus). Dans la corbeille, l'action est **Restaurer**. Chaque produit est traité
séparément : la fenêtre liste ceux qui ont échoué et pourquoi (par exemple un produit qui entre dans un lot).

### Supprimer et restaurer

**Supprimer** (permission `sales.product.delete`) place le produit dans la corbeille : sa référence redevient
libre et il peut être **restauré** pendant 30 jours, tant que sa référence n'a pas été reprise. Passé ce délai, le
produit et ses fichiers sont supprimés définitivement.

### Import et export CSV

**Exporter (CSV)** télécharge `produits.csv` avec tous les produits du catalogue (*exportCatalogProducts*). **Importer**
(permissions de création et de modification) vérifie d'abord le fichier (**Vérifier**), affiche les erreurs ligne
par ligne, puis **Importer** crée les nouveaux produits et met à jour ceux dont la référence existe déjà. Les
colonnes sont décrites dans les [formats d'import CSV](./import-csv.md#produits-ventes).

## Catégories

L'onglet **Catégories** liste les catégories et leurs attributs (*listCategories*). **Nouvelle catégorie**
(permission `sales.product.create`) ouvre le formulaire :

1. donnez un **Nom** (unique) et une description ;
2. **Ajouter un attribut** : saisissez son **libellé** (« Taille du col ») ; la **clé** technique est proposée
   automatiquement (`taille_du_col`) et sert dans l'import CSV ;
3. choisissez le **Type** ; pour une **Liste de choix**, saisissez un choix par ligne ;
4. cochez **Obligatoire** si chaque produit doit renseigner cet attribut.

La clé d'un attribut existant ne peut plus changer. Une modification qui rendrait des produits existants invalides
(choix retiré alors qu'il est utilisé, attribut rendu obligatoire mais non renseigné…) est refusée : corrigez
d'abord les produits concernés. Une catégorie ne peut être supprimée que si aucun produit ne l'utilise ; elle reste
30 jours dans la corbeille.

## Permissions

| Permission | Permet |
|---|---|
| `sales.product.read` | voir le module, les produits et les catégories |
| `sales.product.create` | créer des produits et des catégories |
| `sales.product.update` | modifier produits et catégories, actions groupées, joindre des fichiers (avec `sales.asset.create`) |
| `sales.product.delete` | supprimer et restaurer, voir la corbeille |
| `sales.asset.read` / `create` / `update` / `delete` | voir, joindre, modifier et retirer les fichiers des produits |
| `sales.promotion.read` / `create` / `update` / `delete` | voir, créer, modifier et supprimer (ou restaurer) les promotions |
| `sales.order.read` | voir les commandes (accordée globalement ou par site) |
| `sales.order.create` / `update` / `delete` | créer, modifier et faire avancer, supprimer un brouillon ; générer devis et factures |
| `sales.order.confirm` / `cancel` | confirmer, annuler une commande |
| `sales.item.read` | voir la page Production : fiches, tâches, historique, étiquettes (droit de projet) |
| `sales.item.update` | notes des fiches, lots, statut d'une fiche sans tâche |
| `sales.item.update_task` | changer le statut, le responsable et le texte des tâches, ajouter une tâche |
| `sales.item.print` | imprimer les étiquettes |
| `sales.item.report_failure` | signaler un échec et ouvrir une pièce de remplacement |
| `inventory.stock.reserve` | réserver, libérer et consommer le stock d'un consommable pour une commande (droit de projet) |
| `sales.dashboard.read` | voir le tableau de bord, les achats liés, la trace et la marge d'une commande (droit global) |

À l'installation, les rôles **Bureau** et **Trésorier** reçoivent toutes ces permissions ; **Coordinateur** peut
consulter le catalogue, les promotions, les commandes et la production, **Lab Manager** le catalogue, ses fichiers et la production (tâches, étiquettes et échecs). Les
permissions de commande peuvent être limitées à un site. Les permissions `sales.item.*` sont des **permissions de projet** :
les rôles **Responsable** et **Participant** d'un projet les donnent aux membres sur ce projet (le Participant peut voir, faire
avancer les tâches et imprimer). Sur une installation existante, ces permissions sont à ajouter aux
rôles depuis **Administration** → **Rôles**.
