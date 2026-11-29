package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/kristiandrucker/go-unifi/unifi"
)

func trafficRoutePortsSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"ports": {
			Description: "Ports to match.",
			Type:        schema.TypeSet,
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeInt},
		},
		"port_ranges": {
			Description: "Port ranges to match.",
			Type:        schema.TypeList,
			Optional:    true,
			Elem: &schema.Resource{
				Schema: map[string]*schema.Schema{
					"start": {Description: "The first port of the range.", Type: schema.TypeInt, Required: true},
					"stop":  {Description: "The last port of the range.", Type: schema.TypeInt, Required: true},
				},
			},
		},
	}
}

func ipVersionSchema() *schema.Schema {
	return &schema.Schema{
		Description:  "The IP version: `v4` or `v6`.",
		Type:         schema.TypeString,
		Optional:     true,
		Default:      "v4",
		ValidateFunc: validation.StringInSlice([]string{"v4", "v6"}, false),
	}
}

func resourceTrafficRoute() *schema.Resource {
	domainSchema := trafficRoutePortsSchema()
	domainSchema["domain"] = &schema.Schema{Description: "The domain name.", Type: schema.TypeString, Required: true}

	ipAddressSchema := trafficRoutePortsSchema()
	ipAddressSchema["ip_or_subnet"] = &schema.Schema{Description: "The IP address or CIDR.", Type: schema.TypeString, Required: true}
	ipAddressSchema["ip_version"] = ipVersionSchema()

	return &schema.Resource{
		Description: "`unifi_traffic_route` manages a policy-based route (Traffic Route) that sends matching " +
			"traffic through a specific WAN or VPN client interface.",

		CreateContext: resourceTrafficRouteCreate,
		ReadContext:   resourceTrafficRouteRead,
		UpdateContext: resourceTrafficRouteUpdate,
		DeleteContext: resourceTrafficRouteDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importSiteAndID,
		},

		Schema: map[string]*schema.Schema{
			"id": {
				Description: "The ID of the traffic route.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"site": {
				Description: "The name of the site to associate the traffic route with.",
				Type:        schema.TypeString,
				Computed:    true,
				Optional:    true,
				ForceNew:    true,
			},
			"description": {
				Description: "The name of the traffic route.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"enabled": {
				Description: "Whether the traffic route is enabled.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
			},
			"kill_switch_enabled": {
				Description: "Whether to block matching traffic while the interface is down instead of falling back to the default route.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"network_id": {
				Description: "The ID of the WAN or VPN client network the traffic is routed through.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"next_hop": {
				Description: "An explicit next hop on the interface.",
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "",
			},
			"matching_target": {
				Description:  "What to match: `INTERNET` (all traffic), `DOMAIN`, `IP`, or `REGION`.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"INTERNET", "DOMAIN", "IP", "REGION"}, false),
			},
			"domains": {
				Description: "Domains to match when `matching_target` is `DOMAIN`.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Resource{Schema: domainSchema},
			},
			"ip_addresses": {
				Description: "IP addresses or CIDRs to match when `matching_target` is `IP`.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem:        &schema.Resource{Schema: ipAddressSchema},
			},
			"ip_ranges": {
				Description: "IP ranges to match when `matching_target` is `IP`.",
				Type:        schema.TypeList,
				Optional:    true,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"start":      {Description: "The first address of the range.", Type: schema.TypeString, Required: true},
						"stop":       {Description: "The last address of the range.", Type: schema.TypeString, Required: true},
						"ip_version": ipVersionSchema(),
					},
				},
			},
			"regions": {
				Description: "Country codes to match when `matching_target` is `REGION`.",
				Type:        schema.TypeSet,
				Optional:    true,
				Elem:        &schema.Schema{Type: schema.TypeString},
			},
			"target_devices": {
				Description: "The clients the route applies to.",
				Type:        schema.TypeList,
				Required:    true,
				MinItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"type": {
							Description:  "`ALL_CLIENTS`, `NETWORK`, or `CLIENT`.",
							Type:         schema.TypeString,
							Required:     true,
							ValidateFunc: validation.StringInSlice([]string{"ALL_CLIENTS", "NETWORK", "CLIENT"}, false),
						},
						"network_id": {Description: "The network ID for `NETWORK` targets.", Type: schema.TypeString, Optional: true},
						"client_mac": {Description: "The client MAC address for `CLIENT` targets.", Type: schema.TypeString, Optional: true},
					},
				},
			},
		},
	}
}

func trafficRoutePortsFromMap(m map[string]interface{}) ([]int, []unifi.TrafficRoutePortRange) {
	ranges := []unifi.TrafficRoutePortRange{}
	for _, r := range m["port_ranges"].([]interface{}) {
		rm := r.(map[string]interface{})
		ranges = append(ranges, unifi.TrafficRoutePortRange{PortStart: rm["start"].(int), PortStop: rm["stop"].(int)})
	}
	return setToIntSlice(m["ports"].(*schema.Set)), ranges
}

func trafficRoutePortRangesToList(ranges []unifi.TrafficRoutePortRange) []interface{} {
	out := make([]interface{}, 0, len(ranges))
	for _, r := range ranges {
		out = append(out, map[string]interface{}{"start": r.PortStart, "stop": r.PortStop})
	}
	return out
}

func resourceTrafficRouteGetResourceData(d *schema.ResourceData) (*unifi.TrafficRoute, error) {
	regions, err := setToStringSlice(d.Get("regions").(*schema.Set))
	if err != nil {
		return nil, err
	}

	domains := []unifi.TrafficRouteDomain{}
	for _, v := range d.Get("domains").([]interface{}) {
		m := v.(map[string]interface{})
		ports, ranges := trafficRoutePortsFromMap(m)
		domains = append(domains, unifi.TrafficRouteDomain{Domain: m["domain"].(string), Ports: ports, PortRanges: ranges})
	}

	ipAddresses := []unifi.TrafficRouteIPAddress{}
	for _, v := range d.Get("ip_addresses").([]interface{}) {
		m := v.(map[string]interface{})
		ports, ranges := trafficRoutePortsFromMap(m)
		ipAddresses = append(ipAddresses, unifi.TrafficRouteIPAddress{
			IPOrSubnet: m["ip_or_subnet"].(string),
			IPVersion:  m["ip_version"].(string),
			Ports:      ports,
			PortRanges: ranges,
		})
	}

	ipRanges := []unifi.TrafficRouteIPRange{}
	for _, v := range d.Get("ip_ranges").([]interface{}) {
		m := v.(map[string]interface{})
		ipRanges = append(ipRanges, unifi.TrafficRouteIPRange{
			IPStart:   m["start"].(string),
			IPStop:    m["stop"].(string),
			IPVersion: m["ip_version"].(string),
		})
	}

	targets := []unifi.TrafficRouteTargetDevice{}
	for _, v := range d.Get("target_devices").([]interface{}) {
		m := v.(map[string]interface{})
		targets = append(targets, unifi.TrafficRouteTargetDevice{
			Type:      m["type"].(string),
			NetworkID: m["network_id"].(string),
			ClientMAC: m["client_mac"].(string),
		})
	}

	return &unifi.TrafficRoute{
		Description:       d.Get("description").(string),
		Enabled:           d.Get("enabled").(bool),
		KillSwitchEnabled: d.Get("kill_switch_enabled").(bool),
		MatchingTarget:    d.Get("matching_target").(string),
		Domains:           domains,
		IPAddresses:       ipAddresses,
		IPRanges:          ipRanges,
		Regions:           regions,
		NetworkID:         d.Get("network_id").(string),
		NextHop:           d.Get("next_hop").(string),
		TargetDevices:     targets,
	}, nil
}

func resourceTrafficRouteSetResourceData(resp *unifi.TrafficRoute, d *schema.ResourceData, site string) diag.Diagnostics {
	domains := make([]interface{}, 0, len(resp.Domains))
	for _, v := range resp.Domains {
		domains = append(domains, map[string]interface{}{
			"domain":      v.Domain,
			"ports":       intSliceToSet(v.Ports),
			"port_ranges": trafficRoutePortRangesToList(v.PortRanges),
		})
	}

	ipAddresses := make([]interface{}, 0, len(resp.IPAddresses))
	for _, v := range resp.IPAddresses {
		ipAddresses = append(ipAddresses, map[string]interface{}{
			"ip_or_subnet": v.IPOrSubnet,
			"ip_version":   v.IPVersion,
			"ports":        intSliceToSet(v.Ports),
			"port_ranges":  trafficRoutePortRangesToList(v.PortRanges),
		})
	}

	ipRanges := make([]interface{}, 0, len(resp.IPRanges))
	for _, v := range resp.IPRanges {
		ipRanges = append(ipRanges, map[string]interface{}{
			"start":      v.IPStart,
			"stop":       v.IPStop,
			"ip_version": v.IPVersion,
		})
	}

	targets := make([]interface{}, 0, len(resp.TargetDevices))
	for _, v := range resp.TargetDevices {
		targets = append(targets, map[string]interface{}{
			"type":       v.Type,
			"network_id": v.NetworkID,
			"client_mac": v.ClientMAC,
		})
	}

	d.Set("site", site)
	d.Set("description", resp.Description)
	d.Set("enabled", resp.Enabled)
	d.Set("kill_switch_enabled", resp.KillSwitchEnabled)
	d.Set("matching_target", resp.MatchingTarget)
	d.Set("domains", domains)
	d.Set("ip_addresses", ipAddresses)
	d.Set("ip_ranges", ipRanges)
	d.Set("regions", stringSliceToSet(resp.Regions))
	d.Set("network_id", resp.NetworkID)
	d.Set("next_hop", resp.NextHop)
	d.Set("target_devices", targets)

	return nil
}

func resourceTrafficRouteCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	req, err := resourceTrafficRouteGetResourceData(d)
	if err != nil {
		return diag.FromErr(err)
	}

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.CreateTrafficRoute(ctx, site, req)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(resp.ID)

	return resourceTrafficRouteSetResourceData(resp, d, site)
}

func resourceTrafficRouteRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.GetTrafficRoute(ctx, site, d.Id())
	if _, ok := err.(*unifi.NotFoundError); ok {
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceTrafficRouteSetResourceData(resp, d, site)
}

func resourceTrafficRouteUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	req, err := resourceTrafficRouteGetResourceData(d)
	if err != nil {
		return diag.FromErr(err)
	}

	req.ID = d.Id()

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.UpdateTrafficRoute(ctx, site, req)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceTrafficRouteSetResourceData(resp, d, site)
}

func resourceTrafficRouteDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	err := c.c.DeleteTrafficRoute(ctx, site, d.Id())
	if _, ok := err.(*unifi.NotFoundError); ok {
		return nil
	}
	return diag.FromErr(err)
}
