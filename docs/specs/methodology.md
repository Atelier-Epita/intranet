# Methodology

The following document describe the methodology to use and follow when building an app

The project should follow a CQRS Design,

Every actions should be logged in the immudb as audit logs

Mongodb should be the main database

Redis should mainly be used to make the authentications services faster

The fact that some features or services should not put in jeopardy the whole application
every services should seemlessly integrate with each other (when it makes sens obviously)

As ID you must use keycloak generated id as a primary key, we should be able to change every info about a user without creating inconsistancies in the DB (except it's ID)
Keycloak is the source of thruth for a user and you should use the most features keycloak enable to integrate directly to the platform

you must implement pagination for requests and be able to bulk manage most type of data, including mass edition, deletion creation and export in spreadsheets or other appropriated formats

More module should be easy to integrate with the rest of the application

## Security

You must follow best practicies in terms of security and minimize failure points especially private data exposure
you should run standard automated tests for common security flaws

## Reglementation

The project must follow GDPR and other European regulation in place
You must follow current best practicies for development
Although under GDPR a user has a right to remove it's account we still need to save the audit logs of a user
