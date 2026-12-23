# Allow a webhook sender that is not on the enterprise IP access list to call
# automation webhooks, without letting it reach anything else. This is an
# enterprise singleton: declare at most one, and applying it replaces the
# whole list.
resource "devin_webhook_ip_access_list" "senders" {
  ip_ranges = ["192.0.2.10/32", "198.51.100.0/24"]
}
