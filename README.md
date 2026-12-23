# Terraform Provider for Devin

Manage Devin resources (organizations, git permissions, playbooks, knowledge notes, secrets, schedules, IP access lists, IdP group role mappings) via the [Devin v3 API](https://docs.devin.ai/api-reference/overview).

Authenticates with enterprise or organization-level service user tokens (`cog_` prefix).

## Usage

```hcl
terraform {
  required_providers {
    devin = {
      source = "registry.terraform.io/cognitionai/devin"
    }
  }
}

provider "devin" {
  # Token is read from the DEVIN_TOKEN environment variable by default.
  # See "Authentication" below.
}

data "devin_roles" "all" {}

resource "devin_organization" "team" {
  name                  = "My Team"
  max_session_acu_limit = 200
}

resource "devin_git_permission" "repos" {
  org_id            = devin_organization.team.org_id
  git_connection_id = "gc-abc123"
  group_prefix      = "mycompany/team"
}

resource "devin_playbook" "standards" {
  org_id = devin_organization.team.org_id
  title  = "Coding Standards"
  body   = file("playbooks/standards.md")
}

resource "devin_knowledge_note" "conventions" {
  org_id  = devin_organization.team.org_id
  name    = "API Conventions"
  body    = file("knowledge/api-conventions.md")
  trigger = "When working on API endpoints"
}

resource "devin_secret" "npm_token" {
  org_id = devin_organization.team.org_id
  key    = "NPM_TOKEN"
  value  = var.npm_token
}

resource "devin_schedule" "nightly_triage" {
  org_id    = devin_organization.team.org_id
  name      = "Nightly issue triage"
  prompt    = "Triage new GitHub issues and propose fixes for the easy ones."
  frequency = "0 6 * * *"
}

resource "devin_ip_access_list" "office" {
  ip_ranges = ["203.0.113.0/24"]
}

resource "devin_idp_group" "engineering" {
  name = "engineering"
}

resource "devin_org_idp_group_role" "engineering_member" {
  org_id         = devin_organization.team.org_id
  idp_group_name = devin_idp_group.engineering.name
  role_id        = [for r in data.devin_roles.all.roles : r.role_id if r.role_type == "org"][0]
}
```

## Resources

| Resource                             | Description                                                  |
| ------------------------------------ | ------------------------------------------------------------ |
| `devin_organization`                 | Enterprise organization                                      |
| `devin_git_permission`               | Git repository access for an org                             |
| `devin_playbook`                     | Playbook within an org                                       |
| `devin_knowledge_note`               | Knowledge note within an org                                 |
| `devin_enterprise_playbook`          | Enterprise-level playbook shared across orgs                 |
| `devin_enterprise_knowledge_note`    | Enterprise-level knowledge note shared across orgs           |
| `devin_secret`                       | Org-level secret for Devin sessions                          |
| `devin_schedule`                     | Recurring or one-time session schedule                       |
| `devin_ip_access_list`               | Enterprise IP access list (singleton)                        |
| `devin_webhook_ip_access_list`       | Enterprise webhook-only IP access list (singleton)           |
| `devin_org_group_limits`             | Enterprise org-group ACU limits (singleton, feature-flagged) |
| `devin_org_tags`                     | Org allowed session tags + default tag (singleton)           |
| `devin_idp_group`                    | Registers an IdP group name                                  |
| `devin_enterprise_idp_group_role`    | Maps an IdP group to an enterprise-wide role                 |
| `devin_org_idp_group_role`           | Maps an IdP group to an org-scoped role                      |
| `devin_enterprise_service_user_role` | Enterprise role for an existing service user                 |
| `devin_org_service_user_role`        | Org role for an existing service user                        |
| `devin_org_user_role`                | Org role for an existing enterprise user                     |
| `devin_repository_indexing`          | Indexing (search and wiki) for a connected repo and branches |
| `devin_blueprint`                    | Org-wide or repository snapshot setup blueprint              |
| `devin_enterprise_blueprint`         | Enterprise-wide snapshot setup blueprint (singleton)         |
| `devin_blueprint_file`               | File attached to a snapshot setup blueprint                  |

## Data sources

| Data source             | Description                                      |
| ----------------------- | ------------------------------------------------ |
| `devin_organizations`   | Organizations in the enterprise                  |
| `devin_git_connections` | Git connections available to the enterprise      |
| `devin_roles`           | Roles available for membership and service users |
| `devin_users`           | Users in the enterprise                          |
| `devin_service_users`   | Active service users in the enterprise           |
| `devin_idp_groups`      | IdP groups registered with the enterprise        |
| `devin_repositories`    | Repositories connected to an organization        |

## List resources (Terraform 1.14+)

Resources whose APIs expose list endpoints also support Terraform's `list` blocks (`terraform query`), so existing infrastructure can be discovered and imported by identity: `devin_organization`, `devin_playbook`, `devin_enterprise_playbook`, `devin_knowledge_note`, `devin_enterprise_knowledge_note`, `devin_schedule`, `devin_idp_group`, and `devin_git_permission`. `devin_secret` is also listable for discovery and inventory, but secrets cannot be imported: the API never returns secret values, so an import could not populate the required `value` attribute.

```hcl
# discover.tfquery.hcl
list "devin_playbook" "all" {
  provider = devin

  config {
    org_id = "org-e2a868a8a12a4c53809dea41fbf7ee99"
  }
}
```

## Advanced examples

### Loading every playbook in a folder

Keep playbook bodies as Markdown files in your repository and let Terraform
manage one `devin_playbook` per file. `fileset` discovers the files and
`for_each` creates a resource for each, so adding or removing a `.md` file is
the only change needed to add or remove a playbook.

```hcl
locals {
  playbook_dir = "${path.module}/playbooks"
}

resource "devin_playbook" "from_folder" {
  for_each = fileset(local.playbook_dir, "*.md")

  org_id = devin_organization.team.org_id
  title  = trimsuffix(each.value, ".md")
  body   = file("${local.playbook_dir}/${each.value}")
}
```

Each resource is keyed by its filename (e.g. `devin_playbook.from_folder["coding-standards.md"]`), so renaming a file replaces only that playbook.

## Authentication

The provider authenticates with a service user credential (`cog_` prefix),
provisioned via the Devin settings UI or the v3 API (see the
[authentication docs](https://docs.devin.ai/api-reference/authentication)).
Provide it through the `DEVIN_TOKEN` environment variable:

```bash
export DEVIN_TOKEN=cog_...
# Optional; defaults to https://api.devin.ai
export DEVIN_API_URL=https://api.devin.ai
```

Or pass it as a `sensitive` variable:

```hcl
variable "devin_token" {
  type      = string
  sensitive = true
}

provider "devin" {
  token = var.devin_token
}
```

### OIDC (no stored token)

A workload that has an OIDC identity token, such as an HCP Terraform or
Terraform Enterprise run, can sign in without a stored token. The provider
exchanges the workload's token for a short-lived service user token and renews
it before it expires.

An enterprise admin first sets up the trust in Devin: the OIDC identity
provider (its issuer URL and the audience the tokens carry) and a federated
credential that attaches the workload's token subject to a service user. Then
set the service user's ID. On HCP Terraform and Terraform Enterprise, give the
workspace the environment variable `TFC_WORKLOAD_IDENTITY_AUDIENCE_DEVIN` with
that audience: each run then gets its token in
`TFC_WORKLOAD_IDENTITY_TOKEN_DEVIN`, which the provider reads. The untagged
`TFC_WORKLOAD_IDENTITY_TOKEN` is not read:

```hcl
provider "devin" {
  service_user_id = "service-user-..."
}
```

Elsewhere, pass the token with `oidc_token` (`DEVIN_OIDC_TOKEN`).
`service_user_id` can also come from `DEVIN_SERVICE_USER_ID`. A `token` and a
`service_user_id` cannot both be set.

An HCP Terraform or Terraform Enterprise plan runs the code of a change before
it is approved. To give plans fewer permissions than applies, create two
service users, one that can only read what the configuration manages and one
that can change it, and attach the plan subject (ending in `run_phase:plan`)
to the first and the apply subject (ending in `run_phase:apply`) to the
second. Keep the apply service user in `service_user_id` and add the plan one
as `plan_service_user_id`. The provider signs in as the plan service user when
the `terraform_run_phase` claim of the run's token is `plan`, and as
`service_user_id` otherwise:

```hcl
provider "devin" {
  service_user_id      = "service-user-..."
  plan_service_user_id = "service-user-..."
}
```

The separation is enforced by the federated credentials, not by the provider:
Devin refuses to exchange a plan token for the apply service user.
`plan_service_user_id` can also come from `DEVIN_PLAN_SERVICE_USER_ID`.

For enterprise operations (creating orgs, managing git permissions across orgs, listing git connections and roles), the service user needs enterprise-level permissions. For org-scoped operations (playbooks, knowledge, secrets, schedules), org-level permissions suffice.

## Development

```bash
# Build
make build

# Run unit tests
make test

# Install locally for manual testing
make install

# Regenerate registry documentation (docs/)
make docs
```

Resource schemas and CRUD are hand-written. The API request/response models in `internal/api/models.gen.go` are generated from the Devin v3 OpenAPI spec with [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) as part of the provider's release pipeline.

### Documentation

The Terraform Registry documentation under `docs/` is generated with [tfplugindocs](https://github.com/hashicorp/terraform-plugin-docs) from the schema `Description` fields in `internal/provider/` and the configuration examples under `examples/` (`examples/provider/provider.tf` plus `examples/resources/<resource>/resource.tf` and `import.sh`, and `examples/data-sources/<data source>/data-source.tf`). After changing a schema or an example, run `make docs` and commit the result — CI fails if `docs/` is stale. Custom page layouts can be added as templates under `templates/` if the defaults ever stop being enough.

### Acceptance tests

Acceptance tests (`internal/provider/*_acc_test.go`) run real Terraform plans and applies against a live Devin API and are gated behind `TF_ACC=1`:

```bash
export DEVIN_API_URL=...    # must point at a local instance (localhost)
export DEVIN_TOKEN=cog_...  # enterprise service user token
# Optional, enables the org-scoped token tests:
export DEVIN_ORG_TOKEN=cog_...
export DEVIN_ORG_TOKEN_ORG_ID=org-...
# Optional, enables the git permission CRUD tests:
export DEVIN_GIT_CONNECTION_ID=git-connection-...
# Optional, enables the org tags tests (enterprise with required_tags_enabled):
export DEVIN_TAGS_TOKEN=cog_...
# Optional, enables the enterprise service user role tests (service user
# without an account-level role):
export DEVIN_ROLE_SU_ID=su-...
TF_ACC=1 go test ./... -v -timeout 30m
```

The tests create and delete organizations, git permissions, playbooks, knowledge notes, secrets, and schedules; the precheck refuses to run against anything other than a localhost API.
