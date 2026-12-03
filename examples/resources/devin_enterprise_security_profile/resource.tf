resource "devin_enterprise_security_profile" "baseline" {
  name              = "Enterprise Baseline"
  enforcement_level = "mandatory"
  git_access_level  = "read_write"

  net_policy = {
    allow = [
      { hostname = "*.github.com" },
      { hostname = "pypi.org" },
    ]
  }
}
