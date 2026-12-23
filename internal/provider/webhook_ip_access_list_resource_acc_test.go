package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func webhookIPAccessListConfig(ranges string) string {
	return fmt.Sprintf(`%s
resource "devin_webhook_ip_access_list" "test" {
  ip_ranges = %s
}
`, providerConfig, ranges)
}

func checkWebhookIPAccessList(t *testing.T, want []string) resource.TestCheckFunc {
	return checkIPRangesAt(t, enterpriseWebhookIPAccessListPath, want)
}

// Create the webhook list, update it, and confirm the API reflects each
// change, that the enterprise IP access list is left alone, and that destroy
// clears the webhook list (the endpoint treats an omitted ip_ranges as "leave
// unchanged", so destroy must send an explicit empty list).
func TestAccWebhookIPAccessListResource_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             func(_ *terraform.State) error { return checkWebhookIPAccessList(t, nil)(nil) },
		Steps: []resource.TestStep{
			{
				Config: webhookIPAccessListConfig(`["192.0.2.10/32", "203.0.113.0/24"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("devin_webhook_ip_access_list.test", "ip_ranges.#", "2"),
					checkWebhookIPAccessList(t, []string{"192.0.2.10/32", "203.0.113.0/24"}),
					checkIPAccessList(t, nil),
				),
			},
			{
				Config: webhookIPAccessListConfig(`["198.51.100.0/24"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("devin_webhook_ip_access_list.test", "ip_ranges.#", "1"),
					checkWebhookIPAccessList(t, []string{"198.51.100.0/24"}),
				),
			},
		},
	})
}
