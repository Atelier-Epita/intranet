# Giving rights and super administrator (2026-12-25)

The security audit (F-03) showed that `Bureau`, without the treasury permissions, could give them to itself.

- **Rule**: nobody gives more than they have, as in Kubernetes RBAC. It covers every change of a role and of its
  members, and the API keys of a project (their secret goes to whoever creates or rotates them).
- **No bypass permission** (such as `escalate` in Kubernetes): holding `*` is enough and is easier to review.
- **Wildcards** are stored as written and expanded by authz, so a super administrator also holds later permissions.
- **Giving a wildcard needs a wildcard**: holding every permission of today, as somebody with both `Bureau` and
  `Trésorier` does, is not enough, since `*` also gives the later ones.
- **Removing** a role follows the same rule: otherwise `Bureau` could remove the treasurer or the super administrators.
- **First super administrator**: appointed in Keycloak (`intranet-superadmin`). The intranet promotes nobody by itself.
- The seed adds the role to existing deployments without changing the other roles.
