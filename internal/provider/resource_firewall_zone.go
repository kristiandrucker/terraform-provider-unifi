package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/kristiandrucker/go-unifi/unifi"
)

func resourceFirewallZone() *schema.Resource {
	return &schema.Resource{
		Description: "`unifi_firewall_zone` manages a custom zone of the zone-based firewall (UniFi Network 9+). " +
			"Use the `unifi_firewall_zone` data source to reference the built-in zones.",

		CreateContext: resourceFirewallZoneCreate,
		ReadContext:   resourceFirewallZoneRead,
		UpdateContext: resourceFirewallZoneUpdate,
		DeleteContext: resourceFirewallZoneDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importSiteAndID,
		},

		Schema: map[string]*schema.Schema{
			"id": {
				Description: "The ID of the firewall zone.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"site": {
				Description: "The name of the site to associate the firewall zone with.",
				Type:        schema.TypeString,
				Computed:    true,
				Optional:    true,
				ForceNew:    true,
			},
			"name": {
				Description: "The name of the firewall zone.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"network_ids": {
				Description: "IDs of the networks that belong to the zone. A network belongs to exactly one zone.",
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
		},
	}
}

func resourceFirewallZoneGetResourceData(d *schema.ResourceData) (*unifi.FirewallZone, error) {
	networkIDs, err := setToStringSlice(d.Get("network_ids").(*schema.Set))
	if err != nil {
		return nil, err
	}

	return &unifi.FirewallZone{
		Name:       d.Get("name").(string),
		NetworkIDs: networkIDs,
	}, nil
}

func resourceFirewallZoneSetResourceData(resp *unifi.FirewallZone, d *schema.ResourceData, site string) diag.Diagnostics {
	d.Set("site", site)
	d.Set("name", resp.Name)
	d.Set("network_ids", stringSliceToSet(resp.NetworkIDs))

	return nil
}

func resourceFirewallZoneCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	req, err := resourceFirewallZoneGetResourceData(d)
	if err != nil {
		return diag.FromErr(err)
	}

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.CreateFirewallZone(ctx, site, req)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(resp.ID)

	return resourceFirewallZoneSetResourceData(resp, d, site)
}

func resourceFirewallZoneRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.GetFirewallZone(ctx, site, d.Id())
	if _, ok := err.(*unifi.NotFoundError); ok {
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceFirewallZoneSetResourceData(resp, d, site)
}

func resourceFirewallZoneUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	req, err := resourceFirewallZoneGetResourceData(d)
	if err != nil {
		return diag.FromErr(err)
	}

	req.ID = d.Id()

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.UpdateFirewallZone(ctx, site, req)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceFirewallZoneSetResourceData(resp, d, site)
}

func resourceFirewallZoneDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	err := c.c.DeleteFirewallZone(ctx, site, d.Id())
	if _, ok := err.(*unifi.NotFoundError); ok {
		return nil
	}
	return diag.FromErr(err)
}
