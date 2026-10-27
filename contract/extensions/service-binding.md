# Service binding extension

Status: extension outside the `0.1.0-draft.3` draft. It adds no field, family,
event type or requirement to the draft, and an application that does not serve
it remains conformant. The draft's `provisioning` runner does not exercise it.

A service binding tells a consumer application where a tenant reaches a
provider application, and which audience the provider expects in the tokens it
accepts. The control plane decides placement and writes the binding into the
consumer. The binding is a link, never a credential.

The [schema](service-binding.schema.json) defines the structural constraints.
Unless stated otherwise below, the draft's [protocol](../protocol.md) and
[synchronization](../synchronization.md) rules apply unchanged: discovery and
mTLS, request IDs, rate limiting, strict bodies, complete writes, ETags and
preconditions, errors, lists and atomic publication.

## Resource and key

| Resource | Unit path | Immutable key | PUT fields |
| --- | --- | --- | --- |
| Service binding | `/tenants/{tenantID}/service-bindings/{serviceID}` | `tenant_id`, `service_id` | `endpoint`, `audience`, `status` |

- `tenant_id` is the tenant's canonical UUID, as in the draft.
- `service_id` is the provider's application ID: 1-16 ASCII characters, a
  lowercase letter followed by lowercase letters or digits
  (`^[a-z][a-z0-9]{0,15}$`). A tenant has at most one binding per provider.
- The collection path is `/tenants/{tenantID}/service-bindings`. It requires an
  existing tenant and sorts by `service_id`, compared bytewise.
- A missing or foreign tenant on PUT returns `404 parent_not_found`. An invalid
  `service_id` in the path returns `404 not_found`.

## Fields

No field is normalized: the stored value is the value sent, and an invalid
value returns `400 invalid_representation`. Every field is required.

| Field | Validation |
| --- | --- |
| `endpoint` | Absolute URL with a host and an optional path; at most 2048 bytes; no userinfo, query or fragment; scheme `https` |
| `audience` | 1-255 UTF-8 bytes; no U+0000-U+001F or U+007F |
| `status` | Exactly `active` or `suspended` |

- `endpoint` is the URL the consumer calls for this tenant: the provider's
  tenant host followed by its API path. The control plane derives it from a
  domain it declared in the provider, never from a hostname pattern computed
  by the consumer (see the routing rule of R-03). A provider running in a
  development mode MAY also accept the `http` scheme; it MUST refuse it
  otherwise.
- `audience` is the value the provider requires in the `aud` claim of the
  tokens it accepts. The consumer obtains such a token from its identity
  provider; the binding never says how.
- A binding never carries a credential: no token, secret, key, password or
  certificate, in any field or extension of the representation.

## Status

`status` revokes the link only. A `suspended` binding stops the consumer from
calling the provider for that tenant, without a fallback. It grants nothing
when `active`: the provider still enforces its own tenant, domain, member and
account statuses, and refuses a suspended tenant whatever the binding says.
The control plane SHOULD suspend a binding when the tenant or the provider
domain behind its endpoint is suspended, so that the consumer can explain the
refusal before calling.

## Ownership and events

The binding is written by the control plane: its ownership is `control_plane`
in a managed instance. A standalone instance with no control plane MAY expose
it as `local` and read-only.

Every effective write, including the first, publishes one
`service_binding.updated.v1` event in the same transaction, following the
draft's event profile. Its `data` contains only `resource_type`
(`service_binding`), `key` (`tenant_id`, `service_id`) and `etag`; the endpoint
and audience never appear in an event. An identical PUT publishes nothing.

## Discovery

The minimal manifest never advertises this extension. An application that
serves it lists a `service_binding` resource, with its paths, keys, ownership
and event type, in the `resources` array of its application-specific manifest
profile (for example, `GET /manifest?profile=chat-v1`).

A control plane MAY instead enable bindings for an application by
configuration. An application that does not serve the extension answers
`404 not_found` on its paths; the control plane reports that rejection like
any other and does not retry it as a transient failure.

## Versions

The extension follows the draft it extends and introduces no version
negotiation. A breaking change to this resource needs a new resource type or
event type version; see [evolution](../evolution.md).
