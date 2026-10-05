# Features

The intranet requires the following features

## Main page
When not logged in it must show the mainpage of the associations

## Event managment
The associations often hosts events inside an we need a place to make reservations of the makerspace
Every member of the association can create an event
It should show a planning on the main page of the following events for the next 5 days (including today) with possibility to look further
we should be able to get a ics and for that ics to be constantly updated
It should also well integrate with google calendar

## Members managment
The intranet should have a members managment system that can be managed by the association administratives
This should serve as a frontend for the keycloak and google workspace accounts
Simplifying the users account creation
It should be able to manage user permissions
It must have a way to generate and manage individual api keys on the intranet
It must be able to manage user history inside of the association and their formations for tools usage

## Authentication managment
We must be able to create new roles and have a wide list of individual permissions to choose from and be able to restrict each permission to ressources (a bit like aws iam role managment)
Every api keys action should be logged just like a user, we should be able to create multiple different api keys for a user/project and give them different restrictions
And api keys should be able to be secured for exemple using ip restrictions
User logging history must be stored
We should be able to differenciate easly between project and global permissions, projects can not access things like the treasury module or member managment as an exemple

## Project managment
Most of interections is oriented around projects
For example if i get an order, i can create a project around that order that would centralize everything to accomplish that order
need for new materials, need for new tools, consumables and list of product to make
Projects should be able to manage it's own permissions creating project roles and API Keys for the project
And in the same philosopy we should be able to integrate the project with the event module for exemple

## Integration with machines
I want to be able to integrate this tools with multiple machines
like the embrodery machine, cricut
a label maker
raspberry pis for random integration
an integration with the mainsail platform ?

## Inventory managment
We need to be able to keep track of our tools and consomables usage and usage permissions like formations for some tools
Label maker integration
Location informations
Borrowing automation, members can create borrowing sheets to keep track of tools location
it should also store borrow and maintenance history and other issues

## Borrowing sheet
A thing we need to do a lot is create borrowing sheet for people to borrow our tools
we are trying to move this feature outside of pen and paper,
People who borrow are not necessarely members of the associations
as such if they are not members identity papers should be stored (securely)

when borrowing tools the process should be to take photos

identity cards might be official french id cards or students cards,
you should automatically extracts the informations from either (Born date), First name and last name and auto complete the borrowing form

## Money

This application shoud automate facture and devis creation integrated with the project feature
you will have to implement a plaid automation for automatic readonly sync of the bank account movements
that can be used for automatic payment completion
This service is intended to replace the app "Abby"

## Notifications

Web notifications maybe utilized but if the user refuse it should not cause issues down the line
We should be able to integrate mail / discord notifications with other modules as well as generic webhook
