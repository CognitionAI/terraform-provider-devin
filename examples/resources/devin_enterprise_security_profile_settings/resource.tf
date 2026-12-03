resource "devin_enterprise_security_profile_settings" "default" {
  default = {
    selection  = "profile"
    profile_id = devin_enterprise_security_profile.baseline.profile_id
  }
}
