# Coding Style

This project will follow's Google Coding Style guidelines

Documentation is located in the "docs/" folder

Code and it's documentation must be in english

## User documentation

You must generate a documentation that explain how to use each module with multiple
levels of depth, all the functionalites and their link with each other must be documented

But you should also include a quick start guide, examples and a lower depth documentation that can be
more easly understood by the final user and help him understand the structure and how to's of the app

The README should be kept short, mostly use as a quickstart guide to run the app

## Development documentation

The docusaurus must contain a developper how to guide for development,
it should contains but not limited to, the following
- Quick start development guide
- Technologies list
- API (Making disctinction between unsecured/authenticated/admin apis)
- Project Structure (including Services individual services and dependancies between each services)
- Per service
  - Service role and limits within the project
  - Dependancies with libs and other services
  - Service IO (Kafka messages or API)
  - Database structure

## Code documentation

For the documentation directly inside the code, it should be kept to the strict necessary,
Doxygen format should be used, avoid bloating the documentation, keep it consice

## Bloating

Like the documentation, the code should not be bloated and kept short,
Files must be under 600 lines and should be kept under 300 lines
