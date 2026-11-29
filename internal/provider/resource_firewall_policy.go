package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/validation"
	"github.com/kristiandrucker/go-unifi/unifi"
)

func resourceFirewallPolicy() *schema.Resource {
	return &schema.Resource{
		Description: "`unifi_firewall_policy` manages a policy of the zone-based firewall (UniFi Network 9+) " +
			"from a source zone to a destination zone.\n\n" +
			"The controller orders the policies of a zone pair by `index`: custom policies are numbered from " +
			"10000 in creation order and always evaluated before the predefined ones (the return-traffic " +
			"allow at 30000 and the final `Block All Traffic`).",

		CreateContext: resourceFirewallPolicyCreate,
		ReadContext:   resourceFirewallPolicyRead,
		UpdateContext: resourceFirewallPolicyUpdate,
		DeleteContext: resourceFirewallPolicyDelete,
		Importer: &schema.ResourceImporter{
			StateContext: importSiteAndID,
		},

		Schema: map[string]*schema.Schema{
			"id": {
				Description: "The ID of the firewall policy.",
				Type:        schema.TypeString,
				Computed:    true,
			},
			"site": {
				Description: "The name of the site to associate the firewall policy with.",
				Type:        schema.TypeString,
				Computed:    true,
				Optional:    true,
				ForceNew:    true,
			},
			"name": {
				Description: "The name of the firewall policy.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"description": {
				Description: "The description of the firewall policy.",
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "",
			},
			"enabled": {
				Description: "Whether the firewall policy is enabled.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     true,
			},
			"action": {
				Description:  "The action of the firewall policy. Must be one of `ALLOW`, `BLOCK`, or `REJECT`.",
				Type:         schema.TypeString,
				Required:     true,
				ValidateFunc: validation.StringInSlice([]string{"ALLOW", "BLOCK", "REJECT"}, false),
			},
			"protocol": {
				Description: "The protocol to match, e.g. `all`, `tcp_udp`, `tcp`, `udp`, `icmp`, or `icmpv6`.",
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "all",
			},
			"match_opposite_protocol": {
				Description: "Whether to match every protocol except `protocol`.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"ip_version": {
				Description:  "The IP version to match. Must be one of `BOTH`, `IPV4`, or `IPV6`.",
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "BOTH",
				ValidateFunc: validation.StringInSlice([]string{"BOTH", "IPV4", "IPV6"}, false),
			},
			"icmp_typename": {
				Description: "The ICMP type to match when `protocol` is `icmp`.",
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "ANY",
			},
			"icmp_v6_typename": {
				Description: "The ICMPv6 type to match when `protocol` is `icmpv6`.",
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "ANY",
			},
			"connection_state_type": {
				Description:  "Which connection states to match. Must be one of `ALL`, `RESPOND_ONLY`, or `CUSTOM`.",
				Type:         schema.TypeString,
				Optional:     true,
				Default:      "ALL",
				ValidateFunc: validation.StringInSlice([]string{"ALL", "RESPOND_ONLY", "CUSTOM"}, false),
			},
			"connection_states": {
				Description: "The connection states to match when `connection_state_type` is `CUSTOM` " +
					"(`NEW`, `ESTABLISHED`, `RELATED`, `INVALID`).",
				Type:     schema.TypeSet,
				Optional: true,
				Elem:     &schema.Schema{Type: schema.TypeString},
			},
			"create_allow_respond": {
				Description: "Whether to also allow the return traffic of an `ALLOW` policy.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"match_ip_sec": {
				Description: "Whether to match IPsec traffic.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"match_ip_sec_type": {
				Description: "The IPsec match type when `match_ip_sec` is set (`MATCH_IP_SEC` or `MATCH_NON_IP_SEC`).",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
			},
			"logging": {
				Description: "Whether to log traffic matching the policy.",
				Type:        schema.TypeBool,
				Optional:    true,
				Default:     false,
			},
			"schedule": {
				Description: "When the policy is active. Defaults to always.",
				Type:        schema.TypeList,
				Optional:    true,
				Computed:    true,
				MaxItems:    1,
				Elem: &schema.Resource{
					Schema: map[string]*schema.Schema{
						"mode": {
							Description: "The schedule mode: `ALWAYS`, `EVERY_DAY`, `EVERY_WEEK`, `ONE_TIME_ONLY`, or `CUSTOM`.",
							Type:        schema.TypeString,
							Optional:    true,
							Default:     "ALWAYS",
						},
						"date_start": {
							Description: "The start date (`YYYY-MM-DD`).",
							Type:        schema.TypeString,
							Optional:    true,
						},
						"date_end": {
							Description: "The end date (`YYYY-MM-DD`).",
							Type:        schema.TypeString,
							Optional:    true,
						},
						"time_all_day": {
							Description: "Whether the policy is active all day on matching days.",
							Type:        schema.TypeBool,
							Optional:    true,
							Default:     false,
						},
						"time_range_start": {
							Description: "The daily start time (`HH:MM`).",
							Type:        schema.TypeString,
							Optional:    true,
						},
						"time_range_end": {
							Description: "The daily end time (`HH:MM`).",
							Type:        schema.TypeString,
							Optional:    true,
						},
						"repeat_on_days": {
							Description: "The weekdays the policy is active on (`mon`, `tue`, ...).",
							Type:        schema.TypeSet,
							Optional:    true,
							Elem:        &schema.Schema{Type: schema.TypeString},
						},
					},
				},
			},
			"source": {
				Description: "The traffic source.",
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Elem:        firewallPolicyEndpointSchema(),
			},
			"destination": {
				Description: "The traffic destination.",
				Type:        schema.TypeList,
				Required:    true,
				MaxItems:    1,
				Elem:        firewallPolicyEndpointSchema(),
			},

			// read-only / computed
			"index": {
				Description: "The position of the policy within its zone pair, assigned by the controller.",
				Type:        schema.TypeInt,
				Computed:    true,
			},
		},
	}
}

func firewallPolicyEndpointSchema() *schema.Resource {
	stringSet := func(desc string) *schema.Schema {
		return &schema.Schema{
			Description: desc,
			Type:        schema.TypeSet,
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeString},
		}
	}
	intSet := func(desc string) *schema.Schema {
		return &schema.Schema{
			Description: desc,
			Type:        schema.TypeSet,
			Optional:    true,
			Elem:        &schema.Schema{Type: schema.TypeInt},
		}
	}
	optionalBool := func(desc string) *schema.Schema {
		return &schema.Schema{
			Description: desc,
			Type:        schema.TypeBool,
			Optional:    true,
			Default:     false,
		}
	}

	return &schema.Resource{
		Schema: map[string]*schema.Schema{
			"zone_id": {
				Description: "The ID of the firewall zone.",
				Type:        schema.TypeString,
				Required:    true,
			},
			"matching_target": {
				Description: "What to match within the zone: `ANY`, `IP`, `NETWORK`, `CLIENT`, `APP`, " +
					"`APP_CATEGORY`, `REGION`, or `WEB`.",
				Type:     schema.TypeString,
				Optional: true,
				Default:  "ANY",
			},
			"matching_target_type": {
				Description: "For `IP` targets: `SPECIFIC` (`ips`) or `OBJECT` (`ip_group_id`).",
				Type:        schema.TypeString,
				Optional:    true,
				Computed:    true,
			},
			"ips":                     stringSet("IP addresses, CIDRs, or ranges to match."),
			"ip_group_id":             {Description: "The ID of an address firewall group to match.", Type: schema.TypeString, Optional: true},
			"network_ids":             stringSet("IDs of the networks to match."),
			"client_macs":             stringSet("MAC addresses of the clients to match."),
			"app_ids":                 intSet("IDs of the applications to match."),
			"app_category_ids":        intSet("IDs of the application categories to match."),
			"regions":                 stringSet("Country codes to match."),
			"web_domains":             stringSet("Domains to match."),
			"match_mac":               optionalBool("Whether to match the MAC addresses of `ips`."),
			"match_opposite_ips":      optionalBool("Whether to match everything except `ips`."),
			"match_opposite_networks": optionalBool("Whether to match everything except `network_ids`."),
			"port_matching_type": {
				Description: "How to match ports: `ANY`, `SPECIFIC` (`port`), or `OBJECT` (`port_group_id`).",
				Type:        schema.TypeString,
				Optional:    true,
				Default:     "ANY",
			},
			"port":                 {Description: "Comma separated ports and port ranges to match.", Type: schema.TypeString, Optional: true},
			"port_group_id":        {Description: "The ID of a port firewall group to match.", Type: schema.TypeString, Optional: true},
			"match_opposite_ports": optionalBool("Whether to match every port except the selected ones."),
		},
	}
}

func setToIntSlice(s *schema.Set) []int {
	out := make([]int, 0, s.Len())
	for _, v := range s.List() {
		out = append(out, v.(int))
	}
	return out
}

func intSliceToSet(src []int) *schema.Set {
	out := make([]interface{}, len(src))
	for i, v := range src {
		out[i] = v
	}
	return schema.NewSet(schema.HashInt, out)
}

func firewallPolicyEndpointFromMap(m map[string]interface{}) (unifi.FirewallPolicyEndpoint, error) {
	strs := func(key string) ([]string, error) {
		return setToStringSlice(m[key].(*schema.Set))
	}

	e := unifi.FirewallPolicyEndpoint{
		ZoneID:                m["zone_id"].(string),
		MatchingTarget:        m["matching_target"].(string),
		MatchingTargetType:    m["matching_target_type"].(string),
		IPGroupID:             m["ip_group_id"].(string),
		AppIDs:                setToIntSlice(m["app_ids"].(*schema.Set)),
		AppCategoryIDs:        setToIntSlice(m["app_category_ids"].(*schema.Set)),
		MatchMAC:              m["match_mac"].(bool),
		MatchOppositeIPs:      m["match_opposite_ips"].(bool),
		MatchOppositeNetworks: m["match_opposite_networks"].(bool),
		PortMatchingType:      m["port_matching_type"].(string),
		Port:                  m["port"].(string),
		PortGroupID:           m["port_group_id"].(string),
		MatchOppositePorts:    m["match_opposite_ports"].(bool),
	}

	var err error
	if e.IPs, err = strs("ips"); err != nil {
		return e, err
	}
	if e.NetworkIDs, err = strs("network_ids"); err != nil {
		return e, err
	}
	if e.ClientMACs, err = strs("client_macs"); err != nil {
		return e, err
	}
	if e.Regions, err = strs("regions"); err != nil {
		return e, err
	}
	if e.WebDomains, err = strs("web_domains"); err != nil {
		return e, err
	}

	return e, nil
}

func firewallPolicyEndpointToList(e unifi.FirewallPolicyEndpoint) []interface{} {
	return []interface{}{map[string]interface{}{
		"zone_id":                 e.ZoneID,
		"matching_target":         e.MatchingTarget,
		"matching_target_type":    e.MatchingTargetType,
		"ips":                     stringSliceToSet(e.IPs),
		"ip_group_id":             e.IPGroupID,
		"network_ids":             stringSliceToSet(e.NetworkIDs),
		"client_macs":             stringSliceToSet(e.ClientMACs),
		"app_ids":                 intSliceToSet(e.AppIDs),
		"app_category_ids":        intSliceToSet(e.AppCategoryIDs),
		"regions":                 stringSliceToSet(e.Regions),
		"web_domains":             stringSliceToSet(e.WebDomains),
		"match_mac":               e.MatchMAC,
		"match_opposite_ips":      e.MatchOppositeIPs,
		"match_opposite_networks": e.MatchOppositeNetworks,
		"port_matching_type":      e.PortMatchingType,
		"port":                    e.Port,
		"port_group_id":           e.PortGroupID,
		"match_opposite_ports":    e.MatchOppositePorts,
	}}
}

func resourceFirewallPolicyGetResourceData(d *schema.ResourceData) (*unifi.FirewallPolicy, error) {
	connectionStates, err := setToStringSlice(d.Get("connection_states").(*schema.Set))
	if err != nil {
		return nil, err
	}

	source, err := firewallPolicyEndpointFromMap(d.Get("source").([]interface{})[0].(map[string]interface{}))
	if err != nil {
		return nil, err
	}
	destination, err := firewallPolicyEndpointFromMap(d.Get("destination").([]interface{})[0].(map[string]interface{}))
	if err != nil {
		return nil, err
	}

	schedule := unifi.FirewallPolicySchedule{Mode: "ALWAYS", RepeatOnDays: []string{}}
	if l := d.Get("schedule").([]interface{}); len(l) == 1 && l[0] != nil {
		m := l[0].(map[string]interface{})
		days, err := setToStringSlice(m["repeat_on_days"].(*schema.Set))
		if err != nil {
			return nil, err
		}
		schedule = unifi.FirewallPolicySchedule{
			Mode:           m["mode"].(string),
			DateStart:      m["date_start"].(string),
			DateEnd:        m["date_end"].(string),
			TimeAllDay:     m["time_all_day"].(bool),
			TimeRangeStart: m["time_range_start"].(string),
			TimeRangeEnd:   m["time_range_end"].(string),
			RepeatOnDays:   days,
		}
	}

	return &unifi.FirewallPolicy{
		Name:                  d.Get("name").(string),
		Description:           d.Get("description").(string),
		Enabled:               d.Get("enabled").(bool),
		Action:                d.Get("action").(string),
		Protocol:              d.Get("protocol").(string),
		MatchOppositeProtocol: d.Get("match_opposite_protocol").(bool),
		IPVersion:             d.Get("ip_version").(string),
		ICMPTypename:          d.Get("icmp_typename").(string),
		ICMPV6Typename:        d.Get("icmp_v6_typename").(string),
		ConnectionStateType:   d.Get("connection_state_type").(string),
		ConnectionStates:      connectionStates,
		CreateAllowRespond:    d.Get("create_allow_respond").(bool),
		MatchIPSec:            d.Get("match_ip_sec").(bool),
		MatchIPSecType:        d.Get("match_ip_sec_type").(string),
		Logging:               d.Get("logging").(bool),
		Schedule:              schedule,
		Source:                source,
		Destination:           destination,
	}, nil
}

func resourceFirewallPolicySetResourceData(resp *unifi.FirewallPolicy, d *schema.ResourceData, site string) diag.Diagnostics {
	d.Set("site", site)
	d.Set("name", resp.Name)
	d.Set("description", resp.Description)
	d.Set("enabled", resp.Enabled)
	d.Set("action", resp.Action)
	d.Set("protocol", resp.Protocol)
	d.Set("match_opposite_protocol", resp.MatchOppositeProtocol)
	d.Set("ip_version", resp.IPVersion)
	d.Set("icmp_typename", resp.ICMPTypename)
	d.Set("icmp_v6_typename", resp.ICMPV6Typename)
	d.Set("connection_state_type", resp.ConnectionStateType)
	d.Set("connection_states", stringSliceToSet(resp.ConnectionStates))
	d.Set("create_allow_respond", resp.CreateAllowRespond)
	d.Set("match_ip_sec", resp.MatchIPSec)
	d.Set("match_ip_sec_type", resp.MatchIPSecType)
	d.Set("logging", resp.Logging)
	d.Set("index", resp.Index)

	d.Set("schedule", []interface{}{map[string]interface{}{
		"mode":             resp.Schedule.Mode,
		"date_start":       resp.Schedule.DateStart,
		"date_end":         resp.Schedule.DateEnd,
		"time_all_day":     resp.Schedule.TimeAllDay,
		"time_range_start": resp.Schedule.TimeRangeStart,
		"time_range_end":   resp.Schedule.TimeRangeEnd,
		"repeat_on_days":   stringSliceToSet(resp.Schedule.RepeatOnDays),
	}})
	d.Set("source", firewallPolicyEndpointToList(resp.Source))
	d.Set("destination", firewallPolicyEndpointToList(resp.Destination))

	return nil
}

func resourceFirewallPolicyCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	req, err := resourceFirewallPolicyGetResourceData(d)
	if err != nil {
		return diag.FromErr(err)
	}

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.CreateFirewallPolicy(ctx, site, req)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId(resp.ID)

	return resourceFirewallPolicySetResourceData(resp, d, site)
}

func resourceFirewallPolicyRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.GetFirewallPolicy(ctx, site, d.Id())
	if _, ok := err.(*unifi.NotFoundError); ok {
		d.SetId("")
		return nil
	}
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceFirewallPolicySetResourceData(resp, d, site)
}

func resourceFirewallPolicyUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	req, err := resourceFirewallPolicyGetResourceData(d)
	if err != nil {
		return diag.FromErr(err)
	}

	req.ID = d.Id()
	req.Index = d.Get("index").(int)

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	resp, err := c.c.UpdateFirewallPolicy(ctx, site, req)
	if err != nil {
		return diag.FromErr(err)
	}

	return resourceFirewallPolicySetResourceData(resp, d, site)
}

func resourceFirewallPolicyDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c := meta.(*client)

	site := d.Get("site").(string)
	if site == "" {
		site = c.site
	}

	err := c.c.DeleteFirewallPolicy(ctx, site, d.Id())
	if _, ok := err.(*unifi.NotFoundError); ok {
		return nil
	}
	return diag.FromErr(err)
}
