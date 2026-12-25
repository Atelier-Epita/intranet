---
title: Internal RPC (authz)
sidebar_label: Internal RPC
description: Methods and messages of authz.v1.AuthzService, who may call them, and the Go client.
---

# Internal RPC (authz)

`authz.v1.AuthzService` (`proto/authz/v1/authz.proto`) is served by [authz](../services/authz.md) over ConnectRPC, on
the port of its REST API: `POST /authz.v1.AuthzService/<Method>`. The gateway never routes it.

Every message carries `principal_token`, the signed [principal token](../architecture/identity.md#principal-token)
of the caller, except `AuthenticateAPIKey`. There is no other authentication between services.

## Methods

| Method | Answers | Callers | Caller must be |
|---|---|---|---|
| `Check` | May the caller use a permission on a resource? | every service with permissions | anyone |
| `CheckMany` | The same, up to 100 checks | finance | anyone |
| `LookupResources` | Where does the caller hold a permission? | services with filtered lists | anyone |
| `EffectivePermissions` | Every permission of the caller | gateway (`/v1/auth/me`) | anyone |
| `SubjectRoles` | Roles of the caller | events, search | anyone |
| `LookupSubjects` | Users holding a permission on a resource | notifications | `notifications` |
| `UserRoles` | Global roles of up to 100 users | discord | `discord` |
| `AuthenticateAPIKey` | Is this key valid, and whose is it? | gateway | – |
| `StepUpChallenge` | Second factors of a user | gateway | `gateway` |
| `StepUpVerify` | Is this code or assertion valid? | gateway | `gateway` |

A denial is an answer, not an error. The errors are:

| Code | Cause |
|---|---|
| `unauthenticated` | Bad token, or unusable API key |
| `permission_denied` | The method is reserved to another service |
| `invalid_argument` | Too many items, unknown permission or target, missing user |
| `resource_exhausted` | `StepUpVerify`: 5 failures in 5 minutes |
| `failed_precondition` | `StepUpVerify`: the user has no factor |
| `unavailable` | MongoDB or Permify is down |

## Messages

`Resource` holds `arn` and `parents`, the ARNs of its site and project:
`atl:settings:<site>:site/<site>` and `atl:projects:<site>:project/<id>`.

| Request | Fields | Response |
|---|---|---|
| `CheckRequest` | `permission`, `resource` | `allowed`, `reason` |
| `CheckManyRequest` | `items[]`: `permission`, `resource` | `results[]`, same order |
| `LookupResourcesRequest` | `permission` | `all`, or `sites[]`, `projects[]`, `ids[]` |
| `EffectivePermissionsRequest` | – | `permissions[]`, `can_admin_mode` |
| `SubjectRolesRequest` | – | `role_ids[]`, `project_role_ids[]` |
| `LookupSubjectsRequest` | `permission`, `resource` | `user_ids[]`, `default_role` |
| `UserRolesRequest` | `user_ids[]` | `users[]`: `user_id`, `role_ids[]` |
| `AuthenticateAPIKeyRequest` | `key` | `key_id`, `owner_kind`, `owner_id`, `allowed_cidrs[]`, `expires_at` (0: never) |
| `StepUpChallengeRequest` | `user_id` | `has_factors`, `totp`, `webauthn_challenge_id`, `webauthn_options_json` |
| `StepUpVerifyRequest` | `user_id`, `kind` (`totp` or `webauthn`), `code`, or `challenge_id` and `credential_json` | `ok` |

| `Reason` | Meaning |
|---|---|
| `REASON_ALLOWED` | Allowed |
| `REASON_DENIED` | No grant, anonymous caller, or target that does not fit the permission |
| `REASON_STEP_UP_REQUIRED` | Sensitive permission without a recent step-up |
| `REASON_ADMIN_MODE_REQUIRED` | Elevated permission without admin mode |
| `REASON_UNKNOWN_PERMISSION` | Not in the catalogue |

- `LookupResources` is empty when the permission needs an admin mode or a step-up the caller does not have. For a
  user's API key, it is what the key and its owner both hold.
- `SubjectRoles` of an API key only lists the roles of the key itself.
- `LookupSubjects` ignores admin mode and step-up, and never lists API keys. When the default role grants the
  permission, `default_role` is true and the holders are not all listed.
- `AuthenticateAPIKey` updates `last_used_at` at most once a minute. The gateway checks expiry and networks.
- A service only holds the permissions of the calls it makes on its own behalf, on every resource. They are listed in
  `services/authz/internal/authorizer/services.go`; a new call between services needs its permission there.
- A `delegated` principal (the feed of an absent user) only gets the `SubjectRoles` of the user and the
  `LookupResources` of `events.event.read_private` and `events.event.update`.

## Client

Services use `pkg/authzclient`, with a 5 s timeout:

| Function | Use |
|---|---|
| `Check` | `nil` when allowed, otherwise a 401, 403 or 503 problem |
| `Allowed`, `Denied` | The same as a boolean; whether an error is a denial |
| `CheckMany` | Batches of 100 |
| `Lookup` | `Scope`, with `Empty` and `Union` |
| `Roles`, `Subjects`, `UserRoles` | Wrap `SubjectRoles`, `LookupSubjects`, `UserRoles` |
| `RPC` | The generated client, for the gateway |

Handlers depend on the `Authorizer` interface; tests use the fake of `pkg/testkit`.

## Changing the RPC

Edit the proto file, run `make generate` and commit `pkg/gen`.
