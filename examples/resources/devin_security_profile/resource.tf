resource "devin_security_profile" "restricted" {
  org_id                  = devin_organization.engineering.org_id
  name                    = "Restricted Egress"
  enforcement_level       = "mandatory"
  git_access_level        = "read_only"
  devin_mcp_read_only     = true
  remove_github_cli_token = true

  net_policy = {
    allow = [
      { hostname = "*.github.com" },
      { hostname = "registry.npmjs.org" },
      { ipv4 = "203.0.113.0/24" },
    ]
  }

  mcp_config = {
    servers = ["github", "linear"]
  }

  slack_channel_access = {
    mode = "specific"
    channels = [
      {
        team_id    = "T0123456789"
        channel_id = "C0123456789"
      },
    ]
  }
  slack_dm_scope = "org_members"
}
