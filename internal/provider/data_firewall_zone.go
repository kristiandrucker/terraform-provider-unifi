package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
)

func dataFirewallZone() *schema.Resource {
	return &schema.Resource{
		Description: "`unifi_firewall_zone` data source can be used to look up a zone of the zone-based firewall " +
			"(built-in or custom) by name.",

		ReadContext: dataFirewallZoneRead,

		Schema: map[string]*schema.Schema{
			"id": {
				Description: "The ID of the firewall zone.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"site": {
				Description: "The name of the site the firewall zone belongs to.",
				Type:        schema.TypeString,
				Computed:    true,
				Optional:    true,
			},
			"name": {
				Description: "The name of the firewall zone, e.g. `Internal`, `External`, `Gateway`, `Vpn`, `Hotspot`, `Dmz`.",
				Type:        schema.TypeString,
				Required:    true,
			},

			// read-only / computed
			"zone_key": {
				Description: "The key of a built-in zone (e.g. `internal`); empty for custom zones.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"default_zone": {
				Description: "Whether the zone is one of the built-in zones.",
				Type:        schema.TypeBool,
				Computed:    true,
			},
			"network_ids": {
				Description: "IDs of the networks that belong to the zone.",
				Type:        schema.TypeSet,
				Computed:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func dataFirewallZoneRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	name := d.Get("name").(string)
	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	zones, err := c.c.ListFirewallZone(ctx, site)
	if err != nil {
		return diag.FromErr(err)
	}

	for _, z := range zones {
		if z.Name != name {
			continue
		}

		d.SetId(z.ID)
		d.Set("site", site)
		d.Set("zone_key", z.ZoneKey)
		d.Set("default_zone", z.DefaultZone)
		d.Set("network_ids", stringSliceToSet(z.NetworkIDs))

		return nil
	}

	return diag.FromErr(fmt.Errorf("firewall zone not found with name %q", name))
}
