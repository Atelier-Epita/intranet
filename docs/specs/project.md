# Atelier Intranet

The goal of this project is to create a new intranet website located under
- atelier-maker.fr
- lemaker.fr

Both domains serve the same website.

Api accessible under
- api.atelier-maker.fr

Other hostnames (given through env vars):
- auth.atelier-maker.fr (Keycloak)
- docs.atelier-maker.fr (Docusaurus)
- mcp.atelier-maker.fr (MCP server for AI assistants)
- sign.atelier-maker.fr (Documenso, electronic signature)

## Specs

- List of technologies to use [HERE](./techno.md)
- Coding Style instruction [HERE](./codingstyle.md)
- Methdologie to follow [HERE](./methodology.md)
- Context of the application [HERE](./context.md)
- The features to build [HERE](./features.md)
- Architecture and services [HERE](./architecture.md)
- Security, permissions and privacy [HERE](./security.md)
- Deployment indications [HERE](./deployment.md)
- Frontend guidelines [HERE](./frontend.md)
- Git guidelines [HERE](./git.md)
- Discord integration (bot, role sync, events, link previews) [HERE](./discord.md)
- Decision records [HERE](./decisions/)

## Delivery order

1. Gateway, authz, members, audit (+ shared libs, local stack, web shell)
2. Inventory, borrowing (+ vision)
3. Events
4. Projects
5. Finance, bank-sync
6. Devices
7. Search, notifications enrichment
8. Sales (catalogue first, then orders and production; see [sales](./sales.md#delivery-order))

## Volumes (sizing reference)

| Metric              | Expected      |
|---------------------|---------------|
| Members             | 50 – 2 000+   |
| Daily active users  | 30 – 500      |
| Tools / items       | 100 000+      |
| Consumables         | 150 000+      |
| Events / month      | 20 – 100      |
| Borrowings / month  | ~200          |
| Invoices / year     | ~200          |
