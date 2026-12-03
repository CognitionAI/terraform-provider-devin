resource "devin_security_profile_settings" "engineering" {
  org_id = devin_organization.engineering.org_id

  default = {
    selection  = "profile"
    profile_id = devin_security_profile.restricted.profile_id
  }

  automations_default = {
    selection = "inherit"
  }
}
