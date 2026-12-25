# Deployment

Follow best practices for scaling and deployment, especially database read / write nodes over a cluster
(MongoDB replica set: queries use `secondaryPreferred` except read-after-write paths).

## Local testing

- A `docker-compose.yml` at the project root runs the app locally.
- No clusters locally: single node for every component (MongoDB single-node replica set, Kafka KRaft single node, ...).
- Garage as local S3.
- Keycloak is optional locally: in dev mode a local login box (e.g. `admin` / `admin`) is available.
  The dev login must be impossible to enable in production.
- Ports are published on 127.0.0.1 only, since the passwords are public; `DEV_BIND` is the explicit opt-in to more.
- Compose profiles to keep it light (core / full / monitoring).

## Production

Production deployment is outside the scope but should be easily customised.
It will happen over Kubernetes and every service must be able to scale horizontally (stateless pods).

- Helm chart: `deploy/helm/intranet` (see its README). Secure by default: authenticated and encrypted Kafka, Valkey and
  Permify, network policies, one signing key per service; it refuses to render unsafe values without an explicit opt-out.
- Third-party applications (Documenso) never share the credentials of the core services.
- Heavy usage of env vars for configuration.
- No data on pod local volumes (only databases and S3). Backups are handled by Ceph.
- Availability target 90–95%, no involuntary data loss.
- CI/CD: Forgejo Actions on git.lemaker.fr, images and Helm chart published to its package registry on release tags (see `docs/dev/ci.md`).

## Docker images

Base images are pinned by digest next to their tag (see `docs/dev/ci.md`).

Each service is built with its own Docker image; images must be lightweight and optimised
(multi-stage builds, distroless / scratch for Go).
Go release builds use `CGO_ENABLED=0` and `-tags nodynamic`: the HEIC/WebP libraries otherwise
introduce a dynamic loader dependency through purego, which is incompatible with the static runtime image.
