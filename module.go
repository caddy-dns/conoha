package conohav3

import (
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/conoha"
)

// Provider lets Caddy read and manipulate DNS records hosted by this DNS provider.
type Provider struct{ *conohav3.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.conoha",
		New: func() caddy.Module { return &Provider{new(conohav3.Provider)} },
	}
}

// Provision sets up the module. Implements caddy.Provisioner.
func (p *Provider) Provision(ctx caddy.Context) error {
	p.Provider.APITenantID = caddy.NewReplacer().ReplaceAll(p.Provider.APITenantID, "")
	p.Provider.APIUserID = caddy.NewReplacer().ReplaceAll(p.Provider.APIUserID, "")
	p.Provider.APIPassword = caddy.NewReplacer().ReplaceAll(p.Provider.APIPassword, "")

	p.Provider.Region = caddy.NewReplacer().ReplaceAll(p.Provider.Region, "")
	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//	conoha {
//	    api_tenant_id <api_tenant_id>
//	    api_user_id <api_user_id>
//	    api_password <api_password>
//	    region <region> // Optional.
//	}
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			return d.SyntaxErr("{}")
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "api_tenant_id":
				if p.Provider.APITenantID != "" {
					return d.Err("APITenantID already set")
				}
				if d.NextArg() {
					p.Provider.APITenantID = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "api_user_id":
				if p.Provider.APIUserID != "" {
					return d.Err("APIUserID already set")
				}
				if d.NextArg() {
					p.Provider.APIUserID = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "api_password":
				if p.Provider.APIPassword != "" {
					return d.Err("APIPassword already set")
				}
				if d.NextArg() {
					p.Provider.APIPassword = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "region":
				if p.Provider.Region != "" {
					return d.Err("Region already set")
				}
				if d.NextArg() {
					p.Provider.Region = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	if p.Provider.APITenantID == "" || p.Provider.APIUserID == "" || p.Provider.APIPassword == "" {
		return d.Err("missing one or more required API credentials: api_tenant_id, api_user_id, or api_password")
	}
	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
