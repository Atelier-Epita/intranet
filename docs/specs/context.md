# Context

The association "L'Atelier" manages a makerspace with 6 poles.
The association is french and as such the default language must be french and everything can be translated in english.

This project is an intranet that will be used as the association ERP platform.

We manage a lot of tools and projects and need to keep track of them, we have tight finances.

## Poles

Poles are **labels only** (they are not a permission scope).

- Tech (Manages the association IT infrastructure, including individual account creation and hosting)
- Velo (Does bike maintenance and repair, including scooter and electric variants)
- Textile (Works on different pieces of clothing, mainly doing embroidery and flocking)
  The most time consuming task is embroidery we design it on hatch 2 and then upload to a Maison Broderie MIRROR machine
  For the flocking we use a cricut to cut the heat transfer sheet
- Mecanique (We have many tools ranging from woodcutting to cnc and laser cuter) that we need to keep track of
- 3d printing
  We host a mainsail web interface at "https://farmlab.lemaker.fr" to manage our 3d printers
- Communication
  For external communication of the association like promotion for recruitement of new members

The physical zones of the makerspace (kiosques) are not modelled as such; physical places are
handled by the customisable inventory location tree.

## Goals

The goal of the intranet is to reduce the loss of our items and products
and manage everything in a single space especially the administrative management of the association.

We often get people who borrow tools from us and we need to keep track of them.

We use google workspace for non profits for our mails and we host our own servers for hosting.

## Sites

We have two locations, one near paris (epita kremlin-bicetre) and one on epita strasbourg campus,
both are pretty autonomous from each other.

- A single deployment serves any number of sites.
- Nearly every resource carries a `site_id` (inventory, events, projects, bank accounts, ...).
- Access per site is restricted with resource identifiers (see [security](./security.md)).
- Association administrators see every site. Sites may have their own bank accounts and some financial autonomy.

## Volunteers

The association has no employees, only volunteers (bénévoles). No HR / payroll / URSSAF features.

## French ai resume of the association

L'Atelier est l'association étudiante de l'EPITA qui gère et anime le Maker Space (ou FabLab) de l'école, inauguré en 2022 en collaboration avec la direction.
Statut et Informations Clés
• Statut de l'association : Association étudiante active de type Loi 1901 au sein de l'EPITA, dédiée à la culture maker et à l'expérimentation technologique.
• Implantation : Présent sur les différents campus de l'EPITA.
• Rôle principal : Offrir un lieu de fabrication, d'innovation collaborative et de prototypage.
